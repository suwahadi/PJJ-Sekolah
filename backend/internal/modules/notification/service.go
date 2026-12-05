package notification

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"pjj/internal/modules/classroom"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/jobs"
	"pjj/internal/platform/push"
)

type Settings interface {
	Bool(ctx context.Context, key string) bool
	String(ctx context.Context, key string) string
	Strings(ctx context.Context, key string) []string
	Int(ctx context.Context, key string) int
	Location(ctx context.Context) *time.Location
	Secret(ctx context.Context, key string) (string, error)
	SetSystem(ctx context.Context, key string, value any) error
}

type Publisher interface {
	Publish(ctx context.Context, channel, message string) error
	SetNX(ctx context.Context, key string, value string, ttl time.Duration) (bool, error)
}

type Sender interface {
	Send(ctx context.Context, keys push.Keys, subject string, sub push.Subscription, msg push.Message, now time.Time) error
}

type Classrooms interface {
	Get(ctx context.Context, id uuid.UUID) (classroom.Assignment, error)
	StudentIDs(ctx context.Context, classroomID uuid.UUID) ([]uuid.UUID, error)
}

type Deps struct {
	Repo       *Repository
	DB         *database.DB
	Classrooms Classrooms
	Settings   Settings
	Jobs       jobs.Enqueuer
	Publisher  Publisher
	Sender     Sender
	Clock      clock.Clock
	Logger     *slog.Logger
	Origin     string
}

type Service struct {
	repo       *Repository
	db         *database.DB
	classrooms Classrooms
	settings   Settings
	jobs       jobs.Enqueuer
	publisher  Publisher
	sender     Sender
	clock      clock.Clock
	logger     *slog.Logger
	origin     string
	resolvers  map[string]Resolver
}

func NewService(d Deps) *Service {
	return &Service{
		repo: d.Repo, db: d.DB, classrooms: d.Classrooms, settings: d.Settings, jobs: d.Jobs, publisher: d.Publisher, sender: d.Sender, clock: d.Clock,
		logger: d.Logger, origin: d.Origin, resolvers: map[string]Resolver{},
	}
}

func (s *Service) Register(topic string, resolver Resolver) {
	s.resolvers[topic] = resolver
}

func (s *Service) Notify(ctx context.Context, e Event) error {
	var opts *river.InsertOpts
	if e.At.After(s.clock.Now()) {
		opts = jobs.At(e.At)
	}
	return s.jobs.Enqueue(ctx, FanoutArgs{Topic: e.Topic, EntityID: e.EntityID}, opts)
}

func (s *Service) Fanout(ctx context.Context, topic string, entityID uuid.UUID) (int, error) {
	resolver, ok := s.resolvers[topic]
	if !ok {
		return 0, nil
	}
	now := s.clock.Now()
	delivery, ready, err := resolver(ctx, entityID, now)
	if err != nil {
		if e, isFault := fault.As(err); isFault && e.Kind == fault.NotFound {
			return 0, nil
		}
		return 0, err
	}
	if !ready || (!delivery.System && !slices.Contains(s.settings.Strings(ctx, setting.KeyNotifyEvents), delivery.Type)) {
		return 0, nil
	}
	if delivery, err = s.complete(ctx, entityID, delivery); err != nil || len(delivery.Recipients) == 0 {
		return 0, err
	}
	created, err := s.store(ctx, entityID, delivery, now)
	if err != nil || len(created) == 0 {
		return 0, err
	}
	if err := s.signal(ctx, delivery.Type, created); err != nil {
		s.logger.WarnContext(ctx, "notification signal failed", "error", err)
	}
	return len(created), nil
}

func (s *Service) store(ctx context.Context, entityID uuid.UUID, d Delivery, now time.Time) ([]query.InsertNotificationsRow, error) {
	pushEnabled := s.settings.Bool(ctx, setting.KeyPushEnabled)
	var created []query.InsertNotificationsRow
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		rows, err := s.repo.Insert(ctx, entityID, d, now)
		if err != nil {
			return err
		}
		created = rows
		if !pushEnabled || len(rows) == 0 {
			return nil
		}
		pushes := make([]river.JobArgs, len(rows))
		for i, row := range rows {
			pushes[i] = PushArgs{NotificationID: row.ID}
		}
		return s.jobs.EnqueueMany(ctx, pushes)
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *Service) complete(ctx context.Context, entityID uuid.UUID, d Delivery) (Delivery, error) {
	if d.Key == "" {
		d.Key = d.Type + ":" + entityID.String()
	}
	if d.Params == nil {
		d.Params = map[string]string{}
	}
	if d.ClassroomID != nil {
		room, err := s.classrooms.Get(ctx, *d.ClassroomID)
		if err != nil {
			return Delivery{}, err
		}
		d.Params["subject"], d.Params["class"] = room.SubjectName, room.ClassName
		if d.ToClassroom {
			students, err := s.classrooms.StudentIDs(ctx, *d.ClassroomID)
			if err != nil {
				return Delivery{}, err
			}
			d.Recipients = append(d.Recipients, students...)
		}
	}
	seen := make(map[uuid.UUID]bool, len(d.Recipients)+len(d.Exclude))
	for _, id := range d.Exclude {
		seen[id] = true
	}
	recipients := make([]uuid.UUID, 0, len(d.Recipients))
	for _, id := range d.Recipients {
		if !seen[id] {
			seen[id] = true
			recipients = append(recipients, id)
		}
	}
	d.Recipients = recipients
	return d, nil
}

func (s *Service) signal(ctx context.Context, typ string, created []query.InsertNotificationsRow) error {
	items := make([]delivered, len(created))
	for i, row := range created {
		items[i] = delivered{UserID: row.UserID, ID: row.ID}
	}
	raw, err := json.Marshal(envelope{Type: typ, Items: items})
	if err != nil {
		return err
	}
	return s.publisher.Publish(ctx, config.NotificationChannel, string(raw))
}

func (s *Service) List(ctx context.Context, actor access.Actor, unreadOnly bool, page database.Page) ([]Notification, error) {
	return s.repo.List(ctx, actor.UserID, unreadOnly, page)
}

func (s *Service) Get(ctx context.Context, actor access.Actor, id uuid.UUID) (Notification, error) {
	n, err := s.repo.Get(ctx, id)
	if err != nil {
		if e, isFault := fault.As(err); isFault && e.Kind == fault.NotFound {
			return Notification{}, errNotificationNotFound
		}
		return Notification{}, err
	}
	if n.UserID != actor.UserID {
		return Notification{}, errNotificationNotFound
	}
	return n, nil
}

func (s *Service) UnreadCount(ctx context.Context, actor access.Actor) (int, error) {
	return s.repo.Unread(ctx, actor.UserID)
}

func (s *Service) MarkRead(ctx context.Context, actor access.Actor, ids []uuid.UUID, all bool) (int, error) {
	now := s.clock.Now()
	switch {
	case all:
		if err := s.repo.MarkAllRead(ctx, actor.UserID, now); err != nil {
			return 0, err
		}
	case len(ids) == 0 || len(ids) > config.MaxMarkReadIDs:
		var fields fault.Fields
		fields.AddWith("ids", fault.CodeOutOfRange, map[string]any{"min": 1, "max": config.MaxMarkReadIDs})
		return 0, fields.Err()
	default:
		if err := s.repo.MarkRead(ctx, actor.UserID, ids, now); err != nil {
			return 0, err
		}
	}
	return s.repo.Unread(ctx, actor.UserID)
}

func allowedEndpoint(endpoint string) bool {
	if len(endpoint) > config.MaxPushEndpointLen {
		return false
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || parsed.Port() != "" {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	for _, allowed := range config.PushServiceHosts {
		if host == allowed || strings.HasSuffix(host, "."+allowed) {
			return true
		}
	}
	return false
}

func (s *Service) Subscribe(ctx context.Context, actor access.Actor, sub push.Subscription) (Subscription, error) {
	if !s.settings.Bool(ctx, setting.KeyPushEnabled) || s.settings.String(ctx, setting.KeyVAPIDPublicKey) == "" {
		return Subscription{}, errPushDisabled
	}
	var fields fault.Fields
	fields.Check(allowedEndpoint(sub.Endpoint), "endpoint", codeEndpoint)
	fields.Check(push.ValidSubscription(sub), "keys", codeKeys)
	if err := fields.Err(); err != nil {
		return Subscription{}, err
	}
	row, err := s.repo.Subscribe(ctx, query.UpsertPushSubscriptionParams{
		UserID: actor.UserID, Endpoint: sub.Endpoint, P256dh: sub.P256dh, Auth: sub.Auth,
		UserAgent: truncate(actor.UserAgent, config.MaxNameLen), CreatedAt: s.clock.Now(),
	})
	if err != nil {
		return Subscription{}, err
	}
	return Subscription{ID: row.ID, Endpoint: row.Endpoint, UserAgent: row.UserAgent, CreatedAt: row.CreatedAt}, nil
}

func truncate(value string, limit int) string {
	runes := []rune(value)
	if len(runes) > limit {
		return string(runes[:limit])
	}
	return value
}

func (s *Service) Unsubscribe(ctx context.Context, actor access.Actor, id uuid.UUID) error {
	return s.repo.Unsubscribe(ctx, id, actor.UserID)
}

func (s *Service) Preferences(ctx context.Context, actor access.Actor) (Preferences, error) {
	muted, err := s.repo.Muted(ctx, actor.UserID)
	if err != nil {
		return Preferences{}, err
	}
	available := s.settings.Strings(ctx, setting.KeyNotifyEvents)
	muted = slices.DeleteFunc(slices.Clone(muted), func(event string) bool { return !slices.Contains(available, event) })
	return Preferences{
		Available: available, Muted: muted, PushEnabled: s.settings.Bool(ctx, setting.KeyPushEnabled),
		PublicKey: s.settings.String(ctx, setting.KeyVAPIDPublicKey),
	}, nil
}

func (s *Service) SetPreferences(ctx context.Context, actor access.Actor, muted []string) (Preferences, error) {
	clean := make([]string, 0, len(muted))
	for _, event := range muted {
		if !slices.Contains(setting.NotifyEvents, event) {
			var fields fault.Fields
			fields.Add("muted", codeEvents)
			return Preferences{}, fields.Err()
		}
		if !slices.Contains(clean, event) {
			clean = append(clean, event)
		}
	}
	if err := s.repo.SetMuted(ctx, actor.UserID, clean, s.clock.Now()); err != nil {
		return Preferences{}, err
	}
	return s.Preferences(ctx, actor)
}

func (s *Service) EnsureKeys(ctx context.Context) error {
	if s.settings.String(ctx, setting.KeyVAPIDPublicKey) != "" {
		if private, err := s.settings.Secret(ctx, setting.KeyVAPIDPrivateKey); err == nil && private != "" {
			return nil
		}
	}
	keys, err := push.GenerateKeys()
	if err != nil {
		return err
	}
	if err := s.settings.SetSystem(ctx, setting.KeyVAPIDPrivateKey, keys.Private); err != nil {
		return err
	}
	return s.settings.SetSystem(ctx, setting.KeyVAPIDPublicKey, keys.Public)
}

func (s *Service) vapid(ctx context.Context) (push.Keys, string, error) {
	public := s.settings.String(ctx, setting.KeyVAPIDPublicKey)
	private, err := s.settings.Secret(ctx, setting.KeyVAPIDPrivateKey)
	if err != nil {
		return push.Keys{}, "", err
	}
	subject := s.origin
	if from := s.settings.String(ctx, setting.KeyMailFrom); from != "" {
		subject = "mailto:" + from
	}
	return push.Keys{Public: public, Private: private}, subject, nil
}

type pushPayload struct {
	ID    uuid.UUID `json:"id"`
	Type  string    `json:"type"`
	Title string    `json:"title"`
	Body  string    `json:"body"`
	URL   string    `json:"url"`
	Icon  string    `json:"icon"`
}

func (s *Service) Push(ctx context.Context, notificationID uuid.UUID) (int, error) {
	if !s.settings.Bool(ctx, setting.KeyPushEnabled) {
		return 0, nil
	}
	n, err := s.repo.Get(ctx, notificationID)
	if err != nil {
		if fault.HasCode(err, fault.ErrNotFound.Code) {
			return 0, nil
		}
		return 0, err
	}
	if n.ReadAt != nil {
		return 0, nil
	}
	muted, err := s.repo.Muted(ctx, n.UserID)
	if err != nil || slices.Contains(muted, n.Type) {
		return 0, err
	}
	subs, err := s.repo.Subscriptions(ctx, n.UserID)
	if err != nil || len(subs) == 0 {
		return 0, err
	}
	keys, subject, err := s.vapid(ctx)
	if err != nil || keys.Public == "" || keys.Private == "" {
		return 0, err
	}
	payload, err := json.Marshal(pushPayload{ID: n.ID, Type: n.Type, Title: n.Title(), Body: n.Body(), URL: n.Link(), Icon: setting.IconPath(config.PWAIconSizes[0])})
	if err != nil {
		return 0, err
	}
	msg := push.Message{Payload: payload, TTL: config.PushTTL, Urgency: urgencyNormal}
	sent := 0
	for _, sub := range subs {
		now := s.clock.Now()
		err := s.sender.Send(ctx, keys, subject, push.Subscription{Endpoint: sub.Endpoint, P256dh: sub.P256dh, Auth: sub.Auth}, msg, now)
		if err == nil {
			sent++
			if err := s.repo.PushSucceeded(ctx, sub.ID, now); err != nil {
				return sent, err
			}
			continue
		}
		if err := s.recordFailure(ctx, sub.ID, err); err != nil {
			return sent, err
		}
	}
	return sent, nil
}

func (s *Service) recordFailure(ctx context.Context, id uuid.UUID, cause error) error {
	if errors.Is(cause, push.ErrGone) || errors.Is(cause, push.ErrInvalidKeys) {
		return s.repo.DropSubscription(ctx, id)
	}
	s.logger.WarnContext(ctx, "web push failed", "subscription_id", id, "error", cause)
	failures, err := s.repo.PushFailed(ctx, id)
	if err != nil {
		return err
	}
	if failures >= config.PushMaxFailures {
		return s.repo.DropSubscription(ctx, id)
	}
	return nil
}

func (s *Service) Purge(ctx context.Context) (int64, error) {
	days := s.settings.Int(ctx, setting.KeyRetentionNotifyDays)
	return s.repo.DeleteBefore(ctx, s.clock.Now().AddDate(0, 0, -days))
}

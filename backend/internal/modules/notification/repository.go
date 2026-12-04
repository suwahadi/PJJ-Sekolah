package notification

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func fromRow(row query.Notification) Notification {
	params := map[string]string{}
	_ = json.Unmarshal(row.Params, &params)
	return Notification{
		ID: row.ID, UserID: row.UserID, Type: row.Type, EntityID: row.EntityID, ClassroomID: row.ClassroomID,
		Params: params, ReadAt: row.ReadAt, CreatedAt: row.CreatedAt,
	}
}

func (r *Repository) Insert(ctx context.Context, entityID uuid.UUID, d Delivery, at time.Time) ([]query.InsertNotificationsRow, error) {
	params, err := json.Marshal(d.Params)
	if err != nil {
		return nil, err
	}
	return r.db.Q(ctx).InsertNotifications(ctx, query.InsertNotificationsParams{
		Type: d.Type, EntityID: entityID, ClassroomID: d.ClassroomID, Params: params, DedupeKey: d.Key, CreatedAt: at, UserIds: d.Recipients,
	})
}

func (r *Repository) List(ctx context.Context, userID uuid.UUID, unreadOnly bool, page database.Page) ([]Notification, error) {
	rows, err := r.db.Q(ctx).ListNotifications(ctx, query.ListNotificationsParams{
		UserID: userID, UnreadOnly: unreadOnly, After: page.After, RowLimit: page.FetchLimit(),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Notification, len(rows))
	for i, row := range rows {
		out[i] = fromRow(row)
	}
	return out, nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (Notification, error) {
	row, err := r.db.Q(ctx).GetNotification(ctx, id)
	if err != nil {
		return Notification{}, database.MapError(err)
	}
	return fromRow(row), nil
}

func (r *Repository) Unread(ctx context.Context, userID uuid.UUID) (int, error) {
	count, err := r.db.Q(ctx).CountUnreadNotifications(ctx, userID)
	return int(count), err
}

func (r *Repository) MarkRead(ctx context.Context, userID uuid.UUID, ids []uuid.UUID, at time.Time) error {
	_, err := r.db.Q(ctx).MarkNotificationsRead(ctx, query.MarkNotificationsReadParams{ReadAt: &at, UserID: userID, Ids: ids})
	return err
}

func (r *Repository) MarkAllRead(ctx context.Context, userID uuid.UUID, at time.Time) error {
	_, err := r.db.Q(ctx).MarkAllNotificationsRead(ctx, query.MarkAllNotificationsReadParams{ReadAt: &at, UserID: userID})
	return err
}

func (r *Repository) DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	return r.db.Q(ctx).DeleteNotificationsBefore(ctx, cutoff)
}

func (r *Repository) Subscribe(ctx context.Context, params query.UpsertPushSubscriptionParams) (query.PushSubscription, error) {
	return r.db.Q(ctx).UpsertPushSubscription(ctx, params)
}

func (r *Repository) Subscriptions(ctx context.Context, userID uuid.UUID) ([]query.PushSubscription, error) {
	return r.db.Q(ctx).ListPushSubscriptions(ctx, userID)
}

func (r *Repository) Unsubscribe(ctx context.Context, id, userID uuid.UUID) error {
	affected, err := r.db.Q(ctx).DeletePushSubscription(ctx, query.DeletePushSubscriptionParams{ID: id, UserID: userID})
	if err != nil {
		return err
	}
	if affected == 0 {
		return fault.ErrNotFound
	}
	return nil
}

func (r *Repository) DropSubscription(ctx context.Context, id uuid.UUID) error {
	return r.db.Q(ctx).DropPushSubscription(ctx, id)
}

func (r *Repository) PushSucceeded(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.db.Q(ctx).MarkPushSuccess(ctx, query.MarkPushSuccessParams{ID: id, LastSuccessAt: &at})
}

func (r *Repository) PushFailed(ctx context.Context, id uuid.UUID) (int, error) {
	count, err := r.db.Q(ctx).MarkPushFailure(ctx, id)
	return int(count), err
}

func (r *Repository) Muted(ctx context.Context, userID uuid.UUID) ([]string, error) {
	muted, err := r.db.Q(ctx).GetMutedEvents(ctx, userID)
	if database.IsNotFound(err) {
		return []string{}, nil
	}
	return muted, err
}

func (r *Repository) SetMuted(ctx context.Context, userID uuid.UUID, muted []string, at time.Time) error {
	return r.db.Q(ctx).SetMutedEvents(ctx, query.SetMutedEventsParams{UserID: userID, MutedEvents: muted, UpdatedAt: at})
}

func (r *Repository) DigestRecipients(ctx context.Context, since time.Time) ([]query.ListDigestRecipientsRow, error) {
	return r.db.Q(ctx).ListDigestRecipients(ctx, since)
}

func (r *Repository) DigestItems(ctx context.Context, userID uuid.UUID, since time.Time, limit int) ([]Notification, error) {
	rows, err := r.db.Q(ctx).ListDigestItems(ctx, query.ListDigestItemsParams{UserID: userID, Since: since, RowLimit: int32(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]Notification, len(rows))
	for i, row := range rows {
		out[i] = fromRow(row)
	}
	return out, nil
}

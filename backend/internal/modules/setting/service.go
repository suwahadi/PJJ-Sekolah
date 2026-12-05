package setting

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/audit"
	"pjj/internal/platform/access"
	"pjj/internal/platform/cache"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/crypto"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

const (
	auditEntity = "setting"
	auditAction = "setting.update"
)

type Auditor interface {
	Record(ctx context.Context, entry audit.Entry) error
}

type FileClaimer func(ctx context.Context, actor access.Actor, ids []uuid.UUID) error

type GroupChange func(ctx context.Context) error

type snapshot struct {
	values   map[string]any
	loadedAt time.Time
}

type Service struct {
	repo    *Repository
	db      *database.DB
	cache   *cache.Cache
	keyring *crypto.Keyring
	clock   clock.Clock
	audit   Auditor
	logger  *slog.Logger

	mu         sync.RWMutex
	snap       *snapshot
	checks     map[string][]GroupCheck
	changes    map[string][]GroupChange
	claimFiles FileClaimer
}

func NewService(repo *Repository, db *database.DB, c *cache.Cache, keyring *crypto.Keyring, clk clock.Clock, auditor Auditor, logger *slog.Logger) *Service {
	return &Service{
		repo: repo, db: db, cache: c, keyring: keyring, clock: clk, audit: auditor, logger: logger,
		checks: map[string][]GroupCheck{}, changes: map[string][]GroupChange{},
	}
}

func (s *Service) RegisterChange(group string, change GroupChange) {
	s.changes[group] = append(s.changes[group], change)
}

func (s *Service) RegisterCheck(group string, check GroupCheck) {
	s.checks[group] = append(s.checks[group], check)
}

func (s *Service) SetFileClaimer(claim FileClaimer) {
	s.claimFiles = claim
}

func changedFileIDs(keys []string, current, proposed map[string]any) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	for _, key := range keys {
		if definitions[key].Kind != KindFile {
			continue
		}
		value, _ := proposed[key].(string)
		if value == "" || value == current[key] {
			continue
		}
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (s *Service) Listen(ctx context.Context) {
	pubsub := s.cache.Subscribe(ctx, config.SettingsChannel)
	defer func() { _ = pubsub.Close() }()
	messages := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-messages:
			if !ok {
				return
			}
			s.invalidateLocal()
		}
	}
}

func (s *Service) invalidateLocal() {
	s.mu.Lock()
	s.snap = nil
	s.mu.Unlock()
}

func (s *Service) current(ctx context.Context) map[string]any {
	s.mu.RLock()
	snap := s.snap
	s.mu.RUnlock()
	if snap != nil && s.clock.Now().Sub(snap.loadedAt) < config.SettingsLocalTTL {
		return snap.values
	}
	values, err := s.load(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "settings load failed, using defaults", "error", err)
		if snap != nil {
			return snap.values
		}
		return defaults()
	}
	s.mu.Lock()
	s.snap = &snapshot{values: values, loadedAt: s.clock.Now()}
	s.mu.Unlock()
	return values
}

func (s *Service) load(ctx context.Context) (map[string]any, error) {
	var stored map[string]json.RawMessage
	err := s.cache.GetJSON(ctx, config.SettingsSnapshotKey, &stored)
	if err != nil {
		if !errors.Is(err, cache.ErrMiss) {
			s.logger.WarnContext(ctx, "settings cache read failed", "error", err)
		}
		stored, err = s.repo.All(ctx)
		if err != nil {
			return nil, err
		}
		if err := s.cache.SetJSON(ctx, config.SettingsSnapshotKey, stored, 0); err != nil {
			s.logger.WarnContext(ctx, "settings cache write failed", "error", err)
		}
	}
	return merge(stored, s.logger), nil
}

func defaults() map[string]any {
	values := make(map[string]any, len(catalog))
	for _, def := range catalog {
		values[def.Key] = def.Default
	}
	return values
}

func merge(stored map[string]json.RawMessage, logger *slog.Logger) map[string]any {
	values := defaults()
	for key, raw := range stored {
		def, ok := definitions[key]
		if !ok {
			continue
		}
		if def.Kind == KindSecret {
			var secret secretValue
			if err := json.Unmarshal(raw, &secret); err == nil {
				values[key] = secret
			}
			continue
		}
		value, err := def.normalize(raw)
		if err != nil {
			logger.Warn("stored setting ignored", "key", key, "error", err)
			continue
		}
		values[key] = value
	}
	return values
}

func mustDefinition(key string, kind Kind) Definition {
	def, ok := definitions[key]
	if !ok || def.Kind != kind {
		panic(fmt.Sprintf("setting: %s is not a registered %s setting", key, kind))
	}
	return def
}

func (s *Service) Int(ctx context.Context, key string) int {
	mustDefinition(key, KindInt)
	return s.current(ctx)[key].(int)
}

func (s *Service) Bool(ctx context.Context, key string) bool {
	mustDefinition(key, KindBool)
	return s.current(ctx)[key].(bool)
}

func (s *Service) String(ctx context.Context, key string) string {
	def, ok := definitions[key]
	if !ok || (def.Kind != KindString && def.Kind != KindEnum && def.Kind != KindFile) {
		panic(fmt.Sprintf("setting: %s is not a registered text setting", key))
	}
	return s.current(ctx)[key].(string)
}

func (s *Service) Strings(ctx context.Context, key string) []string {
	mustDefinition(key, KindList)
	return slices.Clone(s.current(ctx)[key].([]string))
}

func (s *Service) Weights(ctx context.Context, key string) Weights {
	mustDefinition(key, KindWeights)
	return s.current(ctx)[key].(Weights)
}

func (s *Service) Minutes(ctx context.Context, key string) time.Duration {
	return time.Duration(s.Int(ctx, key)) * time.Minute
}

func (s *Service) Location(ctx context.Context) *time.Location {
	location, err := time.LoadLocation(s.String(ctx, KeyTimezone))
	if err != nil {
		return time.UTC
	}
	return location
}

func (s *Service) Secret(ctx context.Context, key string) (string, error) {
	mustDefinition(key, KindSecret)
	value, ok := s.current(ctx)[key].(secretValue)
	if !ok || value.Ciphertext == "" {
		return "", nil
	}
	return s.keyring.OpenSetting(value.Ciphertext)
}

func (s *Service) Public(ctx context.Context) map[string]any {
	values := s.current(ctx)
	out := map[string]any{}
	for _, def := range catalog {
		if def.Public && def.Kind != KindSecret {
			out[def.Key] = values[def.Key]
		}
	}
	return out
}

type View struct {
	Definition Definition
	Value      any
	IsSet      bool
}

func (s *Service) Groups(ctx context.Context) map[string][]View {
	values := s.current(ctx)
	groups := map[string][]View{}
	for _, def := range catalog {
		view := View{Definition: def, Value: values[def.Key]}
		if def.Kind == KindSecret {
			secret, _ := values[def.Key].(secretValue)
			view.Value = nil
			view.IsSet = secret.Ciphertext != ""
		}
		groups[def.Group] = append(groups[def.Group], view)
	}
	return groups
}

func GroupOrder() []string {
	return slices.Clone(groupOrder)
}

type overlay struct {
	base    *Service
	values  map[string]any
	secrets map[string]string
}

func (o overlay) Int(_ context.Context, key string) int       { return o.values[key].(int) }
func (o overlay) Bool(_ context.Context, key string) bool     { return o.values[key].(bool) }
func (o overlay) String(_ context.Context, key string) string { return o.values[key].(string) }
func (o overlay) Strings(_ context.Context, key string) []string {
	return slices.Clone(o.values[key].([]string))
}

func (o overlay) Secret(ctx context.Context, key string) (string, error) {
	if plain, ok := o.secrets[key]; ok {
		return plain, nil
	}
	return o.base.Secret(ctx, key)
}

func (s *Service) UpdateGroup(ctx context.Context, actor access.Actor, group string, patch map[string]json.RawMessage) error {
	if !slices.Contains(groupOrder, group) {
		return errUnknownGroup
	}
	current := s.current(ctx)
	proposed := maps.Clone(current)
	secrets := map[string]string{}
	var fields fault.Fields
	changedKeys := make([]string, 0, len(patch))
	for key, raw := range patch {
		def, ok := definitions[key]
		if !ok || def.Group != group {
			return errUnknownKey.WithParam("key", key)
		}
		if def.ReadOnly {
			return errReadOnly.WithParam("key", key)
		}
		value, err := def.normalize(raw)
		if err != nil {
			if appErr, ok := fault.As(err); ok {
				for field, code := range appErr.Fields {
					fields.Add(field, code)
				}
				continue
			}
			return err
		}
		if def.Kind == KindSecret {
			secrets[key] = value.(string)
		} else {
			proposed[key] = value
		}
		changedKeys = append(changedKeys, key)
	}
	if err := fields.Err(); err != nil {
		return err
	}
	view := overlay{base: s, values: proposed, secrets: secrets}
	for _, check := range s.checks[group] {
		if err := check(ctx, view); err != nil {
			return err
		}
	}
	slices.Sort(changedKeys)
	fileIDs, err := changedFileIDs(changedKeys, current, proposed)
	if err != nil {
		return err
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if len(fileIDs) > 0 && s.claimFiles != nil {
			if err := s.claimFiles(ctx, actor, fileIDs); err != nil {
				return err
			}
		}
		for _, key := range changedKeys {
			if err := s.persist(ctx, actor, key, current[key], proposed[key], secrets); err != nil {
				return err
			}
		}
		if len(changedKeys) == 0 {
			return nil
		}
		for _, change := range s.changes[group] {
			if err := change(ctx); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.broadcast(ctx)
}

func (s *Service) persist(ctx context.Context, actor access.Actor, key string, before, after any, secrets map[string]string) error {
	def := definitions[key]
	var raw json.RawMessage
	var err error
	auditBefore, auditAfter := before, after
	if def.Kind == KindSecret {
		raw, err = s.sealSecret(secrets[key])
		auditBefore, auditAfter = maskedSecret(before), maskedSecret(secretValue{Ciphertext: secrets[key]})
	} else {
		raw, err = json.Marshal(after)
	}
	if err != nil {
		return err
	}
	var actorID *uuid.UUID
	if actor.UserID != uuid.Nil {
		id := actor.UserID
		actorID = &id
	}
	if err := s.repo.Upsert(ctx, key, raw, def.Kind == KindSecret, actorID, s.clock.Now()); err != nil {
		return err
	}
	return s.audit.Record(ctx, audit.Entry{
		Actor: actor, Action: auditAction, Entity: auditEntity, EntityID: key,
		Before: map[string]any{"value": auditBefore}, After: map[string]any{"value": auditAfter},
	})
}

func (s *Service) sealSecret(plain string) (json.RawMessage, error) {
	if plain == "" {
		return json.Marshal(secretValue{})
	}
	sealed, err := s.keyring.SealSetting(plain)
	if err != nil {
		return nil, err
	}
	return json.Marshal(secretValue{Ciphertext: sealed})
}

func maskedSecret(value any) map[string]bool {
	secret, _ := value.(secretValue)
	return map[string]bool{"is_set": secret.Ciphertext != ""}
}

func (s *Service) SetSystem(ctx context.Context, key string, value any) error {
	def, ok := definitions[key]
	if !ok {
		return errUnknownKey.WithParam("key", key)
	}
	var raw json.RawMessage
	var err error
	if def.Kind == KindSecret {
		plain, _ := value.(string)
		raw, err = s.sealSecret(plain)
	} else {
		raw, err = json.Marshal(value)
	}
	if err != nil {
		return err
	}
	if _, err := def.normalizeStored(raw); err != nil {
		return err
	}
	if err := s.repo.Upsert(ctx, key, raw, def.Kind == KindSecret, nil, s.clock.Now()); err != nil {
		return err
	}
	return s.broadcast(ctx)
}

func (d Definition) normalizeStored(raw json.RawMessage) (any, error) {
	if d.Kind == KindSecret {
		return raw, nil
	}
	return d.normalize(raw)
}

func (s *Service) Reload(ctx context.Context) error {
	return s.broadcast(ctx)
}

func (s *Service) broadcast(ctx context.Context) error {
	s.invalidateLocal()
	if err := s.cache.Delete(ctx, config.SettingsSnapshotKey); err != nil {
		return err
	}
	return s.cache.Publish(ctx, config.SettingsChannel, s.clock.Now().Format(time.RFC3339Nano))
}

package audit

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/clock"
	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
)

const partitionsAhead = 2

type Service struct {
	repo  *Repository
	clock clock.Clock
}

func NewService(repo *Repository, clk clock.Clock) *Service {
	return &Service{repo: repo, clock: clk}
}

func (s *Service) Record(ctx context.Context, entry Entry) error {
	before, err := marshalOptional(entry.Before)
	if err != nil {
		return err
	}
	after, err := marshalOptional(entry.After)
	if err != nil {
		return err
	}
	var actorID *uuid.UUID
	if entry.Actor.UserID != uuid.Nil {
		id := entry.Actor.UserID
		actorID = &id
	}
	var reason *string
	if entry.Reason != "" {
		reason = &entry.Reason
	}
	return s.repo.Insert(ctx, query.InsertAuditLogParams{
		CreatedAt: s.clock.Now(),
		ActorID:   actorID,
		ActorRole: string(entry.Actor.Role),
		Action:    entry.Action,
		Entity:    entry.Entity,
		EntityID:  entry.EntityID,
		Before:    before,
		After:     after,
		Reason:    reason,
		Ip:        entry.Actor.IP,
		UserAgent: entry.Actor.UserAgent,
	})
}

func (s *Service) List(ctx context.Context, filter Filter, page database.Page) ([]Log, error) {
	return s.repo.List(ctx, filter, page)
}

func (s *Service) Maintain(ctx context.Context, retentionDays int) (int64, error) {
	now := s.clock.Now()
	removed, purgeErr := s.purge(ctx, now.AddDate(0, 0, -retentionDays))
	return removed, errors.Join(purgeErr, s.ensurePartitions(ctx, now))
}

func (s *Service) purge(ctx context.Context, cutoff time.Time) (int64, error) {
	dropped, dropErr := s.repo.DropPartitionsBefore(ctx, cutoff)
	if dropErr != nil {
		dropped = 0
	}
	deleted, deleteErr := s.repo.DeleteBefore(ctx, cutoff)
	return dropped + deleted, errors.Join(dropErr, deleteErr)
}

func (s *Service) ensurePartitions(ctx context.Context, now time.Time) error {
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	var errs []error
	for offset := range partitionsAhead + 1 {
		errs = append(errs, s.repo.EnsurePartition(ctx, monthStart.AddDate(0, offset, 0)))
	}
	return errors.Join(errs...)
}

func marshalOptional(value any) (json.RawMessage, error) {
	if value == nil {
		return nil, nil
	}
	if raw, ok := value.(json.RawMessage); ok {
		return raw, nil
	}
	return json.Marshal(value)
}

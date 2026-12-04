package announcement

import (
	"context"
	"time"

	"github.com/google/uuid"

	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func fromRow(row query.GetAnnouncementRow) Announcement {
	return Announcement{
		ID: row.ID, Title: row.Title, Body: row.Body, Audience: row.Audience, Pinned: row.Pinned,
		VisibleFrom: row.VisibleFrom, VisibleUntil: row.VisibleUntil, AuthorID: row.CreatedBy, AuthorName: row.AuthorName,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

type FeedQuery struct {
	Viewer Viewer
	Pinned *bool
	Page   database.Page
	Now    time.Time
}

func (r *Repository) Feed(ctx context.Context, in FeedQuery) ([]Announcement, error) {
	rows, err := r.db.Q(ctx).ListAnnouncementFeed(ctx, query.ListAnnouncementFeedParams{
		Now: in.Now, Pinned: in.Pinned, After: in.Page.After, Everything: in.Viewer.Actor.IsAdmin(),
		ViewerID: in.Viewer.Actor.UserID, RoleAudience: in.Viewer.roleAudience(),
		ClassIds: nonNil(in.Viewer.ClassIDs), ClassroomIds: nonNil(in.Viewer.ClassroomIDs), RowLimit: in.Page.FetchLimit(),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Announcement, len(rows))
	for i, row := range rows {
		out[i] = fromRow(query.GetAnnouncementRow(row))
	}
	return r.withTargets(ctx, out)
}

func (r *Repository) Managed(ctx context.Context, author *uuid.UUID, pinned *bool, page database.Page) ([]Announcement, error) {
	rows, err := r.db.Q(ctx).ListManagedAnnouncements(ctx, query.ListManagedAnnouncementsParams{
		AuthorID: author, Pinned: pinned, After: page.After, RowLimit: page.FetchLimit(),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Announcement, len(rows))
	for i, row := range rows {
		out[i] = fromRow(query.GetAnnouncementRow(row))
	}
	return r.withTargets(ctx, out)
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (Announcement, error) {
	row, err := r.db.Q(ctx).GetAnnouncement(ctx, id)
	if err != nil {
		return Announcement{}, database.MapError(err)
	}
	out, err := r.withTargets(ctx, []Announcement{fromRow(row)})
	if err != nil {
		return Announcement{}, err
	}
	return out[0], nil
}

func (r *Repository) withTargets(ctx context.Context, items []Announcement) ([]Announcement, error) {
	if len(items) == 0 {
		return items, nil
	}
	ids := make([]uuid.UUID, len(items))
	index := make(map[uuid.UUID]int, len(items))
	for i, item := range items {
		ids[i] = item.ID
		index[item.ID] = i
	}
	rows, err := r.db.Q(ctx).ListAnnouncementTargets(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		i := index[row.AnnouncementID]
		items[i].Targets = append(items[i].Targets, Target{
			ClassID: row.ClassID, ClassroomID: row.ClassroomID, ClassName: row.ClassName, SubjectName: row.SubjectName,
		})
	}
	return items, nil
}

func (r *Repository) Create(ctx context.Context, actorID uuid.UUID, in Input) (uuid.UUID, error) {
	return r.db.Q(ctx).CreateAnnouncement(ctx, query.CreateAnnouncementParams{
		Title: in.Title, Body: in.Body, Audience: in.Audience, Pinned: in.Pinned,
		VisibleFrom: *in.VisibleFrom, VisibleUntil: in.VisibleUntil, CreatedBy: actorID,
	})
}

func (r *Repository) Update(ctx context.Context, id uuid.UUID, in Input) error {
	_, err := r.db.Q(ctx).UpdateAnnouncement(ctx, query.UpdateAnnouncementParams{
		ID: id, Title: in.Title, Body: in.Body, Audience: in.Audience, Pinned: in.Pinned,
		VisibleFrom: *in.VisibleFrom, VisibleUntil: in.VisibleUntil,
	})
	return database.MapError(err)
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Q(ctx).DeleteAnnouncement(ctx, id)
	return database.MapError(err)
}

func (r *Repository) ReplaceTargets(ctx context.Context, id uuid.UUID, audience string, targetIDs []uuid.UUID) error {
	q := r.db.Q(ctx)
	if err := q.ClearAnnouncementTargets(ctx, id); err != nil {
		return err
	}
	for _, targetID := range targetIDs {
		params := query.AddAnnouncementTargetParams{AnnouncementID: id}
		if audience == AudienceClasses {
			params.ClassID = &targetID
		} else {
			params.ClassroomID = &targetID
		}
		if err := q.AddAnnouncementTarget(ctx, params); err != nil {
			return err
		}
	}
	return nil
}

func nonNil(ids []uuid.UUID) []uuid.UUID {
	if ids == nil {
		return []uuid.UUID{}
	}
	return ids
}

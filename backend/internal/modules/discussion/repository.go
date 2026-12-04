package discussion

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

func threadFromRow(row query.GetThreadRow) Thread {
	return Thread{
		ID: row.ID, ClassroomID: row.ClassroomID, Title: row.Title, Body: row.Body, Pinned: row.Pinned,
		Author:    Author{ID: row.AuthorID, FullName: row.AuthorName, Role: string(row.AuthorRole)},
		PostCount: int(row.PostCount), LastActivityAt: row.LastActivityAt, CreatedAt: row.CreatedAt,
	}
}

func postFromRow(row query.GetPostRow) Post {
	return Post{
		ID: row.ID, ThreadID: row.ThreadID, Body: row.Body, Pinned: row.Pinned,
		Author: Author{ID: row.AuthorID, FullName: row.AuthorName, Role: string(row.AuthorRole)}, CreatedAt: row.CreatedAt,
	}
}

func (r *Repository) Threads(ctx context.Context, classroomID uuid.UUID, pinned *bool, page database.Page) ([]Thread, error) {
	rows, err := r.db.Q(ctx).ListThreads(ctx, query.ListThreadsParams{
		ClassroomID: classroomID, Pinned: pinned, After: page.After, RowLimit: page.FetchLimit(),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Thread, len(rows))
	for i, row := range rows {
		out[i] = threadFromRow(query.GetThreadRow(row))
	}
	return out, nil
}

func (r *Repository) Thread(ctx context.Context, id uuid.UUID) (Thread, error) {
	row, err := r.db.Q(ctx).GetThread(ctx, id)
	if err != nil {
		return Thread{}, database.MapError(err)
	}
	return threadFromRow(row), nil
}

func (r *Repository) CreateThread(ctx context.Context, classroomID, authorID uuid.UUID, in ThreadInput, at time.Time) (uuid.UUID, error) {
	return r.db.Q(ctx).CreateThread(ctx, query.CreateThreadParams{
		ClassroomID: classroomID, AuthorID: authorID, Title: in.Title, Body: in.Body, CreatedAt: at,
	})
}

func (r *Repository) PinThread(ctx context.Context, id uuid.UUID, pinned bool) error {
	_, err := r.db.Q(ctx).SetThreadPinned(ctx, query.SetThreadPinnedParams{ID: id, Pinned: pinned})
	return database.MapError(err)
}

func (r *Repository) DeleteThread(ctx context.Context, id, actorID uuid.UUID, at time.Time) error {
	_, err := r.db.Q(ctx).DeleteThread(ctx, query.DeleteThreadParams{ID: id, DeletedAt: &at, DeletedBy: &actorID})
	return database.MapError(err)
}

func (r *Repository) Posts(ctx context.Context, threadID uuid.UUID, pinned *bool, page database.Page) ([]Post, error) {
	rows, err := r.db.Q(ctx).ListPosts(ctx, query.ListPostsParams{
		ThreadID: threadID, Pinned: pinned, After: page.After, RowLimit: page.FetchLimit(),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Post, len(rows))
	for i, row := range rows {
		out[i] = postFromRow(query.GetPostRow(row))
	}
	return out, nil
}

func (r *Repository) Post(ctx context.Context, id uuid.UUID) (Post, error) {
	row, err := r.db.Q(ctx).GetPost(ctx, id)
	if err != nil {
		return Post{}, database.MapError(err)
	}
	return postFromRow(row), nil
}

func (r *Repository) CreatePost(ctx context.Context, threadID, authorID uuid.UUID, body string, at time.Time) (uuid.UUID, error) {
	return r.db.Q(ctx).CreatePost(ctx, query.CreatePostParams{ThreadID: threadID, AuthorID: authorID, Body: body, CreatedAt: at})
}

func (r *Repository) PinPost(ctx context.Context, id uuid.UUID, pinned bool) error {
	_, err := r.db.Q(ctx).SetPostPinned(ctx, query.SetPostPinnedParams{ID: id, Pinned: pinned})
	return database.MapError(err)
}

func (r *Repository) DeletePost(ctx context.Context, id, actorID uuid.UUID, at time.Time) error {
	_, err := r.db.Q(ctx).DeletePost(ctx, query.DeletePostParams{ID: id, DeletedAt: &at, DeletedBy: &actorID})
	return database.MapError(err)
}

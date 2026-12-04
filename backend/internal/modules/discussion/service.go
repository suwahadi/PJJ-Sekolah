package discussion

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"pjj/internal/modules/classroom"
	"pjj/internal/platform/access"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

type Classrooms interface {
	Access(ctx context.Context, actor access.Actor, classroomID uuid.UUID) (classroom.Membership, error)
}

type Deps struct {
	Repo       *Repository
	Classrooms Classrooms
	Clock      clock.Clock
}

type Service struct {
	repo       *Repository
	classrooms Classrooms
	clock      clock.Clock
}

func NewService(d Deps) *Service {
	return &Service{repo: d.Repo, classrooms: d.Classrooms, clock: d.Clock}
}

func (s *Service) Threads(ctx context.Context, actor access.Actor, classroomID uuid.UUID, pinned *bool, page database.Page) ([]Thread, error) {
	membership, err := s.classrooms.Access(ctx, actor, classroomID)
	if err != nil {
		return nil, err
	}
	threads, err := s.repo.Threads(ctx, classroomID, pinned, page)
	if err != nil {
		return nil, err
	}
	for i := range threads {
		threads[i].Permissions = permissionsFor(actor, membership, threads[i].Author.ID)
	}
	return threads, nil
}

func (s *Service) thread(ctx context.Context, actor access.Actor, id uuid.UUID) (Thread, classroom.Membership, error) {
	thread, err := s.repo.Thread(ctx, id)
	if err != nil {
		return Thread{}, classroom.Membership{}, err
	}
	membership, err := s.classrooms.Access(ctx, actor, thread.ClassroomID)
	if err != nil {
		return Thread{}, classroom.Membership{}, err
	}
	thread.Permissions = permissionsFor(actor, membership, thread.Author.ID)
	return thread, membership, nil
}

func (s *Service) Thread(ctx context.Context, actor access.Actor, id uuid.UUID) (Thread, error) {
	thread, _, err := s.thread(ctx, actor, id)
	return thread, err
}

func (s *Service) CreateThread(ctx context.Context, actor access.Actor, classroomID uuid.UUID, in ThreadInput) (Thread, error) {
	if _, err := s.classrooms.Access(ctx, actor, classroomID); err != nil {
		return Thread{}, err
	}
	in.Title, in.Body = strings.TrimSpace(in.Title), strings.TrimSpace(in.Body)
	var fields fault.Fields
	fields.Text("title", in.Title, true, config.MaxNameLen)
	fields.Text("body", in.Body, true, config.MaxMessageLen)
	if err := fields.Err(); err != nil {
		return Thread{}, err
	}
	id, err := s.repo.CreateThread(ctx, classroomID, actor.UserID, in, s.clock.Now())
	if err != nil {
		return Thread{}, err
	}
	return s.Thread(ctx, actor, id)
}

func (s *Service) PinThread(ctx context.Context, actor access.Actor, id uuid.UUID, pinned bool) (Thread, error) {
	thread, _, err := s.thread(ctx, actor, id)
	if err != nil {
		return Thread{}, err
	}
	if !thread.CanPin {
		return Thread{}, fault.ErrForbidden
	}
	if err := s.repo.PinThread(ctx, id, pinned); err != nil {
		return Thread{}, err
	}
	thread.Pinned = pinned
	return thread, nil
}

func (s *Service) DeleteThread(ctx context.Context, actor access.Actor, id uuid.UUID) error {
	thread, _, err := s.thread(ctx, actor, id)
	if err != nil {
		return err
	}
	if !thread.CanDelete {
		return fault.ErrForbidden
	}
	return s.repo.DeleteThread(ctx, id, actor.UserID, s.clock.Now())
}

func (s *Service) Posts(ctx context.Context, actor access.Actor, threadID uuid.UUID, pinned *bool, page database.Page) ([]Post, error) {
	_, membership, err := s.thread(ctx, actor, threadID)
	if err != nil {
		return nil, err
	}
	posts, err := s.repo.Posts(ctx, threadID, pinned, page)
	if err != nil {
		return nil, err
	}
	for i := range posts {
		posts[i].Permissions = permissionsFor(actor, membership, posts[i].Author.ID)
	}
	return posts, nil
}

func (s *Service) CreatePost(ctx context.Context, actor access.Actor, threadID uuid.UUID, body string) (Post, error) {
	_, membership, err := s.thread(ctx, actor, threadID)
	if err != nil {
		return Post{}, err
	}
	body = strings.TrimSpace(body)
	var fields fault.Fields
	fields.Text("body", body, true, config.MaxMessageLen)
	if err := fields.Err(); err != nil {
		return Post{}, err
	}
	id, err := s.repo.CreatePost(ctx, threadID, actor.UserID, body, s.clock.Now())
	if err != nil {
		return Post{}, err
	}
	post, err := s.repo.Post(ctx, id)
	if err != nil {
		return Post{}, err
	}
	post.Permissions = permissionsFor(actor, membership, post.Author.ID)
	return post, nil
}

func (s *Service) post(ctx context.Context, actor access.Actor, id uuid.UUID) (Post, error) {
	post, err := s.repo.Post(ctx, id)
	if err != nil {
		return Post{}, err
	}
	_, membership, err := s.thread(ctx, actor, post.ThreadID)
	if err != nil {
		return Post{}, err
	}
	post.Permissions = permissionsFor(actor, membership, post.Author.ID)
	return post, nil
}

func (s *Service) PinPost(ctx context.Context, actor access.Actor, id uuid.UUID, pinned bool) (Post, error) {
	post, err := s.post(ctx, actor, id)
	if err != nil {
		return Post{}, err
	}
	if !post.CanPin {
		return Post{}, fault.ErrForbidden
	}
	if err := s.repo.PinPost(ctx, id, pinned); err != nil {
		return Post{}, err
	}
	post.Pinned = pinned
	return post, nil
}

func (s *Service) DeletePost(ctx context.Context, actor access.Actor, id uuid.UUID) error {
	post, err := s.post(ctx, actor, id)
	if err != nil {
		return err
	}
	if !post.CanDelete {
		return fault.ErrForbidden
	}
	return s.repo.DeletePost(ctx, id, actor.UserID, s.clock.Now())
}

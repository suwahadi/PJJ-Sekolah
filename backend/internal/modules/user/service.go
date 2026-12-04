package user

import (
	"context"
	"strings"

	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/crypto"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

type PasswordHasher interface {
	HashPassword(ctx context.Context, plain string) (string, error)
}

type Service struct {
	repo   *Repository
	db     *database.DB
	hasher PasswordHasher
}

func NewService(repo *Repository, db *database.DB, hasher PasswordHasher) *Service {
	return &Service{repo: repo, db: db, hasher: hasher}
}

func (s *Service) CreateAdmin(ctx context.Context, username, fullName string) (User, string, error) {
	username, fullName = strings.TrimSpace(username), strings.TrimSpace(fullName)
	var fields fault.Fields
	fields.Check(username != "", "username", fault.CodeRequired)
	fields.Check(fullName != "", "full_name", fault.CodeRequired)
	if err := fields.Err(); err != nil {
		return User{}, "", err
	}
	password, err := crypto.ReadablePassword(config.TemporaryPasswordLen)
	if err != nil {
		return User{}, "", err
	}
	hash, err := s.hasher.HashPassword(ctx, password)
	if err != nil {
		return User{}, "", err
	}
	created, err := s.repo.Create(ctx, NewAccount{Role: access.RoleAdmin, Username: &username, FullName: fullName}, hash, true)
	if err != nil {
		return User{}, "", err
	}
	return created, password, nil
}

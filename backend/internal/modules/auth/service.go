package auth

import (
	"context"
	"encoding/hex"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"pjj/internal/modules/audit"
	"pjj/internal/modules/setting"
	"pjj/internal/platform/access"
	"pjj/internal/platform/cache"
	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
	"pjj/internal/platform/crypto"
	"pjj/internal/platform/database"
	"pjj/internal/platform/database/query"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/i18n"
	"pjj/internal/platform/mailer"
)

type Settings interface {
	Int(ctx context.Context, key string) int
	String(ctx context.Context, key string) string
	Minutes(ctx context.Context, key string) time.Duration
}

type Auditor interface {
	Record(ctx context.Context, entry audit.Entry) error
}

type Sealer interface {
	SealCredential(plaintext string) (string, error)
}

type Enqueuer interface {
	Enqueue(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error
}

type Service struct {
	repo         *Repository
	db           *database.DB
	cache        *cache.Cache
	settings     Settings
	hasher       *crypto.Hasher
	clock        clock.Clock
	audit        Auditor
	jobs         Enqueuer
	sealer       Sealer
	logger       *slog.Logger
	publicOrigin string

	dummyOnce sync.Once
	dummyHash string
}

type Deps struct {
	Repo         *Repository
	DB           *database.DB
	Cache        *cache.Cache
	Settings     Settings
	Hasher       *crypto.Hasher
	Clock        clock.Clock
	Audit        Auditor
	Jobs         Enqueuer
	Sealer       Sealer
	Logger       *slog.Logger
	PublicOrigin string
}

func NewService(d Deps) *Service {
	return &Service{
		repo: d.Repo, db: d.DB, cache: d.Cache, settings: d.Settings, hasher: d.Hasher, clock: d.Clock,
		audit: d.Audit, jobs: d.Jobs, sealer: d.Sealer, logger: d.Logger, publicOrigin: d.PublicOrigin,
	}
}

func (s *Service) argonParams(ctx context.Context) crypto.ArgonParams {
	return crypto.ArgonParams{
		MemoryKiB:   uint32(s.settings.Int(ctx, setting.KeyArgonMemoryKiB)),
		Iterations:  uint32(s.settings.Int(ctx, setting.KeyArgonIterations)),
		Parallelism: uint8(s.settings.Int(ctx, setting.KeyArgonParallelism)),
	}
}

func (s *Service) HashPassword(ctx context.Context, plain string) (string, error) {
	return s.hasher.Hash(ctx, plain, s.argonParams(ctx))
}

func (s *Service) burnHash(ctx context.Context, password string) {
	s.dummyOnce.Do(func() {
		hash, err := s.HashPassword(ctx, "pjj-dummy-password")
		if err == nil {
			s.dummyHash = hash
		}
	})
	if s.dummyHash != "" {
		_, _, _ = s.hasher.Verify(ctx, password, s.dummyHash)
	}
}

func loginKey(identifier string) string {
	return "login:acct:" + hex.EncodeToString(crypto.HashToken(strings.ToLower(identifier)))
}

func (s *Service) Login(ctx context.Context, in LoginInput) (Issued, error) {
	identifier := strings.TrimSpace(in.Identifier)
	var fields fault.Fields
	fields.Check(identifier != "", "identifier", fault.CodeRequired)
	fields.Check(in.Password != "", "password", fault.CodeRequired)
	if err := fields.Err(); err != nil {
		return Issued{}, err
	}
	ipDecision, err := s.cache.Hit(ctx, "login:ip:"+in.IP, int64(s.settings.Int(ctx, setting.KeyRateLoginPerIP)), time.Minute)
	if err != nil {
		return Issued{}, err
	}
	if !ipDecision.Allowed {
		return Issued{}, errTooManyAttempts.WithParam("retry_after_seconds", int(ipDecision.RetryAfter.Seconds()))
	}
	attempts := int64(s.settings.Int(ctx, setting.KeyLockoutAttempts))
	failures, ttl, err := s.cache.Count(ctx, loginKey(identifier))
	if err != nil {
		return Issued{}, err
	}
	if failures >= attempts {
		return Issued{}, lockedError(ttl)
	}
	user, err := s.repo.FindByLogin(ctx, identifier)
	if err != nil && !errors.Is(err, fault.ErrNotFound) {
		return Issued{}, err
	}
	if errors.Is(err, fault.ErrNotFound) {
		s.burnHash(ctx, in.Password)
		return Issued{}, s.registerFailure(ctx, identifier, attempts)
	}
	valid, params, err := s.hasher.Verify(ctx, in.Password, user.PasswordHash)
	if err != nil {
		return Issued{}, err
	}
	if !valid {
		return Issued{}, s.registerFailure(ctx, identifier, attempts)
	}
	if !user.IsActive {
		return Issued{}, errAccountInactive
	}
	if err := s.cache.Reset(ctx, loginKey(identifier)); err != nil {
		s.logger.WarnContext(ctx, "login counter reset failed", "error", err)
	}
	if params != s.argonParams(ctx) {
		if rehashed, err := s.HashPassword(ctx, in.Password); err == nil {
			if err := s.repo.Rehash(ctx, user.ID, rehashed); err != nil {
				s.logger.WarnContext(ctx, "password rehash failed", "error", err)
			}
		}
	}
	var issued Issued
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.TouchLogin(ctx, user.ID, s.clock.Now()); err != nil {
			return err
		}
		issued, err = s.issueSession(ctx, user, in.IP, in.UserAgent)
		return err
	})
	if err != nil {
		return Issued{}, err
	}
	return issued, nil
}

func lockedError(ttl time.Duration) error {
	minutes := max(1, int((ttl+time.Minute-1)/time.Minute))
	return errAccountLocked.WithParam("minutes", minutes).WithParam("retry_after_seconds", int(ttl.Seconds()))
}

func (s *Service) registerFailure(ctx context.Context, identifier string, attempts int64) error {
	window := s.settings.Minutes(ctx, setting.KeyLockoutMinutes)
	decision, err := s.cache.Hit(ctx, loginKey(identifier), attempts, window)
	if err != nil {
		return err
	}
	if decision.Count >= attempts {
		return lockedError(window)
	}
	return errInvalidCredentials.WithParam("remaining", attempts-decision.Count)
}

func (s *Service) maxDevices(ctx context.Context, role access.Role) int {
	switch role {
	case access.RoleStudent:
		return s.settings.Int(ctx, setting.KeyMaxDevicesStudent)
	case access.RoleTeacher:
		return s.settings.Int(ctx, setting.KeyMaxDevicesTeacher)
	default:
		return s.settings.Int(ctx, setting.KeyMaxDevicesAdmin)
	}
}

func (s *Service) issueSession(ctx context.Context, user User, ip, userAgent string) (Issued, error) {
	now := s.clock.Now()
	if limit := s.maxDevices(ctx, user.Role); limit > 0 {
		active, err := s.repo.ActiveSessions(ctx, user.ID, now)
		if err != nil {
			return Issued{}, err
		}
		for i := 0; i <= len(active)-limit; i++ {
			if err := s.revoke(ctx, active[i].ID); err != nil {
				return Issued{}, err
			}
		}
	}
	token, err := crypto.RandomToken(config.SessionTokenBytes)
	if err != nil {
		return Issued{}, err
	}
	csrf, err := crypto.RandomToken(config.CSRFTokenBytes)
	if err != nil {
		return Issued{}, err
	}
	expires := now.AddDate(0, 0, s.settings.Int(ctx, setting.KeySessionAbsoluteDays))
	row, err := s.repo.CreateSession(ctx, query.CreateSessionParams{
		UserID: user.ID, TokenHash: crypto.HashToken(token), CsrfToken: csrf,
		DeviceLabel: DeviceLabel(userAgent), Ip: ip, UserAgent: truncate(userAgent, 512),
		LastSeenAt: now, ExpiresAt: expires,
	})
	if err != nil {
		return Issued{}, err
	}
	cached := cachedSession{
		SessionID: row.ID, UserID: user.ID, Role: user.Role, FullName: user.FullName,
		MustChangePassword: user.MustChangePassword, CSRFToken: csrf, LastSeenAt: now, ExpiresAt: expires,
	}
	s.storeCache(ctx, row.TokenHash, cached)
	return Issued{Token: token, CSRFToken: csrf, ExpiresAt: expires, User: user}, nil
}

func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	for limit > 0 && !utf8.RuneStart(value[limit]) {
		limit--
	}
	return value[:limit]
}

func sessionCacheKey(hash []byte) string {
	return "sess:" + hex.EncodeToString(hash)
}

func (s *Service) storeCache(ctx context.Context, hash []byte, cached cachedSession) {
	ttl := min(s.settings.Minutes(ctx, setting.KeySessionIdleMinutes), cached.ExpiresAt.Sub(s.clock.Now()))
	if ttl <= 0 {
		return
	}
	if err := s.cache.SetJSON(ctx, sessionCacheKey(hash), cached, ttl); err != nil {
		s.logger.WarnContext(ctx, "session cache write failed", "error", err)
	}
}

func (s *Service) Authenticate(ctx context.Context, token, ip, userAgent string) (access.Actor, string, error) {
	hash := crypto.HashToken(token)
	var cached cachedSession
	err := s.cache.GetJSON(ctx, sessionCacheKey(hash), &cached)
	if err != nil {
		if !errors.Is(err, cache.ErrMiss) {
			s.logger.WarnContext(ctx, "session cache read failed", "error", err)
		}
		cached, err = s.loadSession(ctx, hash)
		if err != nil {
			return access.Actor{}, "", err
		}
	}
	now := s.clock.Now()
	idle := s.settings.Minutes(ctx, setting.KeySessionIdleMinutes)
	if !now.Before(cached.ExpiresAt) || now.Sub(cached.LastSeenAt) > idle {
		if err := s.revoke(ctx, cached.SessionID); err != nil {
			return access.Actor{}, "", err
		}
		return access.Actor{}, "", errSessionExpired
	}
	if now.Sub(cached.LastSeenAt) > config.SessionTouchInterval {
		cached.LastSeenAt = now
		if err := s.repo.TouchSession(ctx, cached.SessionID, now); err != nil {
			return access.Actor{}, "", err
		}
		s.storeCache(ctx, hash, cached)
	}
	actor := access.Actor{
		UserID: cached.UserID, Role: cached.Role, SessionID: cached.SessionID, FullName: cached.FullName,
		MustChangePassword: cached.MustChangePassword, IP: ip, UserAgent: truncate(userAgent, 512),
	}
	return actor, cached.CSRFToken, nil
}

func (s *Service) loadSession(ctx context.Context, hash []byte) (cachedSession, error) {
	row, err := s.repo.SessionByHash(ctx, hash)
	if errors.Is(err, fault.ErrNotFound) {
		return cachedSession{}, fault.ErrUnauthorized
	}
	if err != nil {
		return cachedSession{}, err
	}
	user, err := s.repo.UserByID(ctx, row.UserID)
	if errors.Is(err, fault.ErrNotFound) {
		return cachedSession{}, fault.ErrUnauthorized
	}
	if err != nil {
		return cachedSession{}, err
	}
	if !user.IsActive {
		return cachedSession{}, errAccountInactive
	}
	return cachedSession{
		SessionID: row.ID, UserID: user.ID, Role: user.Role, FullName: user.FullName,
		MustChangePassword: user.MustChangePassword, CSRFToken: row.CsrfToken,
		LastSeenAt: row.LastSeenAt, ExpiresAt: row.ExpiresAt,
	}, nil
}

func (s *Service) revoke(ctx context.Context, sessionID uuid.UUID) error {
	hash, err := s.repo.RevokeSession(ctx, sessionID, s.clock.Now())
	if err != nil {
		return err
	}
	if hash != nil {
		return s.cache.Delete(ctx, sessionCacheKey(hash))
	}
	return nil
}

func (s *Service) RevokeAllForUser(ctx context.Context, userID uuid.UUID, keep *uuid.UUID) error {
	hashes, err := s.repo.RevokeUserSessions(ctx, userID, keep, s.clock.Now())
	if err != nil {
		return err
	}
	keys := make([]string, len(hashes))
	for i, hash := range hashes {
		keys[i] = sessionCacheKey(hash)
	}
	return s.cache.Delete(ctx, keys...)
}

func (s *Service) Logout(ctx context.Context, actor access.Actor) error {
	return s.revoke(ctx, actor.SessionID)
}

func (s *Service) Me(ctx context.Context, actor access.Actor) (User, error) {
	return s.repo.UserByID(ctx, actor.UserID)
}

func (s *Service) CSRFToken(ctx context.Context, actor access.Actor) (string, error) {
	row, err := s.repo.SessionByID(ctx, actor.SessionID)
	if err != nil {
		return "", err
	}
	return row.CsrfToken, nil
}

func (s *Service) validatePassword(ctx context.Context, field, password, identifier string) error {
	minLength := s.settings.Int(ctx, setting.KeyPasswordMinLength)
	length := utf8.RuneCountInString(password)
	switch {
	case length < minLength:
		return fault.New(fault.Invalid, fault.CodeValidation).WithField(field, fault.CodeTooShort).WithParam("min", minLength)
	case length > maxPasswordLength:
		return fault.New(fault.Invalid, fault.CodeValidation).WithField(field, fault.CodeTooLong).WithParam("max", maxPasswordLength)
	case identifier != "" && strings.EqualFold(password, identifier):
		return fault.New(fault.Invalid, fault.CodeValidation).WithField(field, "auth.password_equals_identifier")
	}
	return nil
}

func (s *Service) ConfirmPassword(ctx context.Context, actor access.Actor, password string) error {
	user, err := s.repo.UserByID(ctx, actor.UserID)
	if err != nil {
		return err
	}
	valid, _, err := s.hasher.Verify(ctx, password, user.PasswordHash)
	if err != nil {
		return err
	}
	if !valid {
		return errConfirmPassword
	}
	return nil
}

func (s *Service) ChangePassword(ctx context.Context, actor access.Actor, current, next string) (Issued, error) {
	user, err := s.repo.UserByID(ctx, actor.UserID)
	if err != nil {
		return Issued{}, err
	}
	valid, _, err := s.hasher.Verify(ctx, current, user.PasswordHash)
	if err != nil {
		return Issued{}, err
	}
	if !valid {
		return Issued{}, errCurrentPassword
	}
	if err := s.validatePassword(ctx, "new_password", next, user.Identifier()); err != nil {
		return Issued{}, err
	}
	if current == next {
		return Issued{}, fault.New(fault.Invalid, fault.CodeValidation).WithField("new_password", "auth.password_reused")
	}
	hash, err := s.HashPassword(ctx, next)
	if err != nil {
		return Issued{}, err
	}
	var issued Issued
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		now := s.clock.Now()
		if err := s.repo.UpdatePassword(ctx, user.ID, hash, false, nil, now); err != nil {
			return err
		}
		if err := s.RevokeAllForUser(ctx, user.ID, nil); err != nil {
			return err
		}
		user.MustChangePassword = false
		issued, err = s.issueSession(ctx, user, actor.IP, actor.UserAgent)
		if err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditActionPassword, Entity: auditEntityUser, EntityID: user.ID.String(),
		})
	})
	return issued, err
}

func (s *Service) Sessions(ctx context.Context, actor access.Actor) ([]SessionInfo, error) {
	rows, err := s.repo.ActiveSessions(ctx, actor.UserID, s.clock.Now())
	if err != nil {
		return nil, err
	}
	sessions := make([]SessionInfo, len(rows))
	for i, row := range rows {
		sessions[i] = SessionInfo{
			ID: row.ID, DeviceLabel: row.DeviceLabel, IP: row.Ip, CreatedAt: row.CreatedAt,
			LastSeenAt: row.LastSeenAt, ExpiresAt: row.ExpiresAt, Current: row.ID == actor.SessionID,
		}
	}
	return sessions, nil
}

func (s *Service) EndSession(ctx context.Context, actor access.Actor, sessionID uuid.UUID) error {
	row, err := s.repo.SessionByID(ctx, sessionID)
	if err != nil {
		return err
	}
	if row.UserID != actor.UserID {
		return fault.ErrNotFound
	}
	return s.revoke(ctx, sessionID)
}

func (s *Service) ForceLogout(ctx context.Context, actor access.Actor, userID uuid.UUID) error {
	if _, err := s.repo.UserByID(ctx, userID); err != nil {
		return err
	}
	return s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.RevokeAllForUser(ctx, userID, nil); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditActionForceLogout, Entity: auditEntityUser, EntityID: userID.String(),
		})
	})
}

func (s *Service) ResetToTemporary(ctx context.Context, actor access.Actor, userID uuid.UUID) (string, error) {
	if _, err := s.repo.UserByID(ctx, userID); err != nil {
		return "", err
	}
	password, err := crypto.ReadablePassword(max(config.TemporaryPasswordLen, s.settings.Int(ctx, setting.KeyPasswordMinLength)))
	if err != nil {
		return "", err
	}
	hash, err := s.HashPassword(ctx, password)
	if err != nil {
		return "", err
	}
	sealed, err := s.sealer.SealCredential(password)
	if err != nil {
		return "", err
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.UpdatePassword(ctx, userID, hash, true, &sealed, s.clock.Now()); err != nil {
			return err
		}
		if err := s.RevokeAllForUser(ctx, userID, nil); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditActionTempReset, Entity: auditEntityUser, EntityID: userID.String(),
		})
	})
	if err != nil {
		return "", err
	}
	return password, nil
}

func resetKey(token string) string {
	return "reset:" + hex.EncodeToString(crypto.HashToken(token))
}

func (s *Service) RequestReset(ctx context.Context, identifier, ip string) error {
	decision, err := s.cache.Hit(ctx, "reset:ip:"+ip, int64(s.settings.Int(ctx, setting.KeyRateLoginPerIP)), time.Minute)
	if err != nil {
		return err
	}
	if !decision.Allowed {
		return errTooManyAttempts.WithParam("retry_after_seconds", int(decision.RetryAfter.Seconds()))
	}
	user, err := s.repo.FindByLogin(ctx, strings.TrimSpace(identifier))
	if errors.Is(err, fault.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if !user.IsActive || user.Email == nil || *user.Email == "" {
		return nil
	}
	token, err := crypto.RandomToken(config.ResetTokenBytes)
	if err != nil {
		return err
	}
	ttl := s.settings.Minutes(ctx, setting.KeyResetTokenMinutes)
	if err := s.cache.SetJSON(ctx, resetKey(token), user.ID, ttl); err != nil {
		return err
	}
	appName := s.settings.String(ctx, setting.KeyAppName)
	params := map[string]any{
		"app_name": appName,
		"name":     user.FullName,
		"link":     s.publicOrigin + "/reset-password?token=" + token,
		"minutes":  int(ttl.Minutes()),
	}
	return s.jobs.Enqueue(ctx, mailer.SendArgs{
		To:      *user.Email,
		Subject: i18n.T("mail.reset_subject", params),
		Text:    i18n.T("mail.reset_body", params),
	}, nil)
}

func (s *Service) ConfirmReset(ctx context.Context, token, password, ip, userAgent string) error {
	raw, err := s.cache.GetDel(ctx, resetKey(token))
	if errors.Is(err, cache.ErrMiss) {
		return errResetTokenInvalid
	}
	if err != nil {
		return err
	}
	userID, err := uuid.Parse(strings.Trim(raw, `"`))
	if err != nil {
		return errResetTokenInvalid
	}
	user, err := s.repo.UserByID(ctx, userID)
	if err != nil {
		return errResetTokenInvalid
	}
	if err := s.validatePassword(ctx, "password", password, user.Identifier()); err != nil {
		return err
	}
	hash, err := s.HashPassword(ctx, password)
	if err != nil {
		return err
	}
	return s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.UpdatePassword(ctx, user.ID, hash, false, nil, s.clock.Now()); err != nil {
			return err
		}
		if err := s.RevokeAllForUser(ctx, user.ID, nil); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor:  access.Actor{UserID: user.ID, Role: user.Role, IP: ip, UserAgent: truncate(userAgent, 512)},
			Action: auditActionReset, Entity: auditEntityUser, EntityID: user.ID.String(),
		})
	})
}

func (s *Service) PurgeSessions(ctx context.Context) (int64, error) {
	return s.repo.DeleteExpiredSessions(ctx, s.clock.Now())
}

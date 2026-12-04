package app

import (
	"context"

	"github.com/google/uuid"

	"pjj/internal/modules/setting"
	"pjj/internal/modules/upload"
	"pjj/internal/modules/user"
	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/mailer"
	"pjj/internal/platform/storage"
)

type mailSource struct {
	settings *setting.Service
}

func (m mailSource) MailConfig(ctx context.Context) (mailer.Config, error) {
	s := m.settings
	password, err := s.Secret(ctx, setting.KeyMailSMTPPassword)
	if err != nil {
		return mailer.Config{}, err
	}
	apiKey, err := s.Secret(ctx, setting.KeyMailBrevoAPIKey)
	if err != nil {
		return mailer.Config{}, err
	}
	return mailer.Config{
		Provider: s.String(ctx, setting.KeyMailProvider),
		From:     s.String(ctx, setting.KeyMailFrom),
		FromName: s.String(ctx, setting.KeyAppName),
		SMTP: mailer.SMTPConfig{
			Host:     s.String(ctx, setting.KeyMailSMTPHost),
			Port:     s.Int(ctx, setting.KeyMailSMTPPort),
			Username: s.String(ctx, setting.KeyMailSMTPUsername),
			Password: password,
			Security: s.String(ctx, setting.KeyMailSMTPSecurity),
		},
		BrevoAPIKey: apiKey,
	}, nil
}

type storageSource struct {
	settings setting.Reader
}

func (s storageSource) ExternalTarget(ctx context.Context) (*storage.Target, error) {
	return externalTarget(ctx, s.settings)
}

func externalTarget(ctx context.Context, r setting.Reader) (*storage.Target, error) {
	if r.String(ctx, setting.KeyStorageDriver) != setting.StorageExternal {
		return nil, nil
	}
	accessKey, err := r.Secret(ctx, setting.KeyStorageAccessKey)
	if err != nil {
		return nil, err
	}
	secretKey, err := r.Secret(ctx, setting.KeyStorageSecretKey)
	if err != nil {
		return nil, err
	}
	region := r.String(ctx, setting.KeyStorageRegion)
	if region == "" {
		region = config.S3ExternalDefaultRegion
	}
	return &storage.Target{
		Endpoint: r.String(ctx, setting.KeyStorageEndpoint), Region: region, Bucket: r.String(ctx, setting.KeyStorageBucket),
		AccessKey: accessKey, SecretKey: secretKey,
	}, nil
}

var errStorageProbe = fault.New(fault.Invalid, "setting.storage_unreachable")

func checkStorage(ctx context.Context, proposed setting.Reader) error {
	target, err := externalTarget(ctx, proposed)
	if err != nil {
		return err
	}
	if target == nil {
		return nil
	}
	if target.Endpoint == "" || target.Bucket == "" || target.AccessKey == "" || target.SecretKey == "" {
		return errStorageProbe
	}
	if err := storage.Probe(ctx, *target); err != nil {
		return fault.Wrap(fault.Invalid, errStorageProbe.Code, err)
	}
	return nil
}

type teacherDirectory struct {
	users *user.Service
}

func (t *teacherDirectory) IsActiveTeacher(ctx context.Context, id uuid.UUID) (bool, error) {
	return t.users.IsActiveTeacher(ctx, id)
}

func anyAccess(checks ...upload.AccessCheck) upload.AccessCheck {
	return func(ctx context.Context, actor access.Actor, file upload.File) (bool, error) {
		for _, check := range checks {
			allowed, err := check(ctx, actor, file)
			if err != nil || allowed {
				return allowed, err
			}
		}
		return false, nil
	}
}

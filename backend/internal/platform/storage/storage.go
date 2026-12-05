package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/uuid"

	"pjj/internal/platform/config"
)

var (
	ErrObjectMissing      = errors.New("storage: object not found")
	ErrBackendUnavailable = errors.New("storage: backend not configured")
)

const (
	BackendLocal    = "local"
	BackendExternal = "external"
)

type Target struct {
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
}

func (t Target) fingerprint() string {
	return strings.Join([]string{t.Endpoint, t.Region, t.Bucket, t.AccessKey, t.SecretKey}, "|")
}

type Source interface {
	ExternalTarget(ctx context.Context) (*Target, error)
	ConfiguredExternal(ctx context.Context) (*Target, error)
}

type bucket struct {
	target  Target
	ops     *s3.Client
	presign *s3.PresignClient
}

type Manager struct {
	local        Target
	publicOrigin string
	source       Source

	mu       sync.Mutex
	current  *bucket
	localBkt *bucket
}

func NewManager(cfg config.Config, source Source) *Manager {
	local := Target{
		Endpoint: cfg.S3.Endpoint, Region: config.S3DefaultRegion, Bucket: cfg.S3.Bucket,
		AccessKey: cfg.S3.AccessKey, SecretKey: cfg.S3.SecretKey,
	}
	return &Manager{local: local, publicOrigin: cfg.PublicOrigin(), source: source}
}

func newClient(target Target) *s3.Client {
	return s3.New(s3.Options{
		Region:       target.Region,
		BaseEndpoint: aws.String(target.Endpoint),
		UsePathStyle: true,
		Credentials:  credentials.NewStaticCredentialsProvider(target.AccessKey, target.SecretKey, ""),
	})
}

func newExternalClient(target Target) *s3.Client {
	return s3.New(s3.Options{
		Region:       target.Region,
		BaseEndpoint: aws.String(target.Endpoint),
		UsePathStyle: true,
		Credentials:  credentials.NewStaticCredentialsProvider(target.AccessKey, target.SecretKey, ""),
		HTTPClient:   publicOnlyClient(),
	})
}

func (m *Manager) localBucket() *bucket {
	if m.localBkt == nil {
		publicTarget := m.local
		publicTarget.Endpoint = m.publicOrigin
		m.localBkt = &bucket{target: m.local, ops: newClient(m.local), presign: s3.NewPresignClient(newClient(publicTarget))}
	}
	return m.localBkt
}

func (m *Manager) externalBucket(target Target) *bucket {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.current == nil || m.current.target.fingerprint() != target.fingerprint() {
		client := newExternalClient(target)
		m.current = &bucket{target: target, ops: client, presign: s3.NewPresignClient(client)}
	}
	return m.current
}

func (m *Manager) Local() *Bucket {
	m.mu.Lock()
	defer m.mu.Unlock()
	return &Bucket{inner: m.localBucket()}
}

func (m *Manager) ActiveBackend(ctx context.Context) (string, error) {
	external, err := m.source.ExternalTarget(ctx)
	if err != nil {
		return "", err
	}
	if external == nil {
		return BackendLocal, nil
	}
	return BackendExternal, nil
}

func (m *Manager) Backends(ctx context.Context) ([]string, error) {
	external, err := m.source.ConfiguredExternal(ctx)
	if err != nil {
		return nil, err
	}
	if external == nil {
		return []string{BackendLocal}, nil
	}
	return []string{BackendLocal, BackendExternal}, nil
}

func (m *Manager) In(ctx context.Context, backend string) (*Bucket, error) {
	switch backend {
	case BackendLocal:
		return m.Local(), nil
	case BackendExternal:
		target, err := m.source.ConfiguredExternal(ctx)
		if err != nil {
			return nil, err
		}
		if target == nil {
			return nil, ErrBackendUnavailable
		}
		return &Bucket{inner: m.externalBucket(*target)}, nil
	}
	return nil, ErrBackendUnavailable
}

func (m *Manager) PutIn(ctx context.Context, backend, key string, body io.Reader, size int64, contentType string) error {
	b, err := m.In(ctx, backend)
	if err != nil {
		return err
	}
	return b.Put(ctx, key, body, size, contentType)
}

func (m *Manager) GetFrom(ctx context.Context, backend, key string) (io.ReadCloser, error) {
	b, err := m.In(ctx, backend)
	if err != nil {
		return nil, err
	}
	return b.Get(ctx, key)
}

func (m *Manager) DeleteFrom(ctx context.Context, backend, key string) error {
	b, err := m.In(ctx, backend)
	if err != nil {
		return err
	}
	return b.Delete(ctx, key)
}

func (m *Manager) PresignFrom(ctx context.Context, backend, key, filename, contentType string, inline bool) (string, error) {
	b, err := m.In(ctx, backend)
	if err != nil {
		return "", err
	}
	return b.PresignDownload(ctx, key, filename, contentType, inline)
}

func (m *Manager) WalkIn(ctx context.Context, backend string, fn func(Object) error) error {
	b, err := m.In(ctx, backend)
	if err != nil {
		return err
	}
	return b.Walk(ctx, fn)
}

type Bucket struct {
	inner *bucket
}

func (b *Bucket) Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error {
	_, err := b.inner.ops.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(b.inner.target.Bucket),
		Key:           aws.String(key),
		Body:          body,
		ContentLength: aws.Int64(size),
		ContentType:   aws.String(contentType),
	}, streamingOptions(body)...)
	return err
}

func streamingOptions(body io.Reader) []func(*s3.Options) {
	if _, seekable := body.(io.ReadSeeker); seekable {
		return nil
	}
	return []func(*s3.Options){
		s3.WithAPIOptions(v4.SwapComputePayloadSHA256ForUnsignedPayloadMiddleware),
		func(o *s3.Options) { o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired },
	}
}

func (b *Bucket) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	out, err := b.inner.ops.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(b.inner.target.Bucket), Key: aws.String(key)})
	if err != nil {
		var missing *types.NoSuchKey
		if errors.As(err, &missing) {
			return nil, ErrObjectMissing
		}
		return nil, err
	}
	return out.Body, nil
}

func (b *Bucket) Delete(ctx context.Context, key string) error {
	_, err := b.inner.ops.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(b.inner.target.Bucket), Key: aws.String(key)})
	return err
}

func (b *Bucket) PresignDownload(ctx context.Context, key, filename, contentType string, inline bool) (string, error) {
	disposition := "attachment"
	if inline {
		disposition = "inline"
	}
	disposition = mime.FormatMediaType(disposition, map[string]string{"filename": filename})
	req, err := b.inner.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket:                     aws.String(b.inner.target.Bucket),
		Key:                        aws.String(key),
		ResponseContentDisposition: aws.String(disposition),
		ResponseContentType:        aws.String(contentType),
		ResponseCacheControl:       aws.String("private, max-age=300"),
	}, s3.WithPresignExpires(config.PresignTTL))
	if err != nil {
		return "", err
	}
	return req.URL, nil
}

type Migration struct {
	Backend string
	Pending int64
}

type FileRef struct {
	Key     string
	Backend string
	Size    int64
}

type Object struct {
	Key          string
	Size         int64
	LastModified time.Time
}

func (b *Bucket) Walk(ctx context.Context, fn func(Object) error) error {
	paginator := s3.NewListObjectsV2Paginator(b.inner.ops, &s3.ListObjectsV2Input{Bucket: aws.String(b.inner.target.Bucket)})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return err
		}
		for _, item := range page.Contents {
			if err := fn(Object{Key: aws.ToString(item.Key), Size: aws.ToInt64(item.Size), LastModified: aws.ToTime(item.LastModified)}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (b *Bucket) Ping(ctx context.Context) error {
	_, err := b.inner.ops.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(b.inner.target.Bucket)})
	return err
}

func Probe(ctx context.Context, target Target) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := ValidateExternalEndpoint(ctx, target.Endpoint); err != nil {
		return err
	}
	b := &Bucket{inner: &bucket{target: target, ops: newExternalClient(target)}}
	key := fmt.Sprintf("probe/%s", uuid.Must(uuid.NewV7()))
	payload := "ok"
	if err := b.Put(ctx, key, strings.NewReader(payload), int64(len(payload)), "text/plain"); err != nil {
		return err
	}
	return b.Delete(ctx, key)
}

func NewObjectKey(purpose string) string {
	return purpose + "/" + uuid.Must(uuid.NewV7()).String()
}

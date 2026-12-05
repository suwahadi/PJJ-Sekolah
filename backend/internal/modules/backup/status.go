package backup

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"syscall"
	"time"

	"pjj/internal/modules/setting"
	"pjj/internal/platform/config"
	"pjj/internal/platform/database"
)

var errNoCertificate = errors.New("no peer certificate")

func ProbeCertificate(addr, serverName string) func(ctx context.Context) (*time.Time, error) {
	return func(ctx context.Context) (*time.Time, error) {
		if net.ParseIP(serverName) != nil {
			serverName = ""
		}
		dialer := &tls.Dialer{
			NetDialer: &net.Dialer{Timeout: config.CertificateProbeTimeout},
			Config:    &tls.Config{ServerName: serverName, InsecureSkipVerify: true, MinVersion: tls.VersionTLS12},
		}
		ctx, cancel := context.WithTimeout(ctx, config.CertificateProbeTimeout)
		defer cancel()
		conn, err := dialer.DialContext(ctx, "tcp", addr)
		if err != nil {
			return nil, err
		}
		defer func() { _ = conn.Close() }()
		tlsConn, ok := conn.(*tls.Conn)
		if !ok {
			return nil, errNoCertificate
		}
		certs := tlsConn.ConnectionState().PeerCertificates
		if len(certs) == 0 {
			return nil, errNoCertificate
		}
		expiry := certs[0].NotAfter
		return &expiry, nil
	}
}

func diskUsage(dir string) *Disk {
	var stat syscall.Statfs_t
	if dir == "" || syscall.Statfs(dir, &stat) != nil {
		return nil
	}
	block := uint64(stat.Bsize)
	return &Disk{TotalBytes: stat.Blocks * block, FreeBytes: stat.Bavail * block}
}

func (s *Service) Status(ctx context.Context) (Status, error) {
	status := Status{
		Version: config.Version, Disk: diskUsage(s.dir), BackupDirectory: s.directoryReady(),
		Maintenance: s.settings.Bool(ctx, setting.KeyMaintenanceMode), BackupEnabled: s.settings.Bool(ctx, setting.KeyBackupEnabled),
	}
	var err error
	if status.SchemaVersion, err = s.db.SchemaVersion(ctx); err != nil {
		return Status{}, err
	}
	if status.LatestMigration, err = database.LatestMigration(); err != nil {
		return Status{}, err
	}
	if status.DatabaseBytes, err = s.repo.DatabaseSize(ctx); err != nil {
		return Status{}, err
	}
	if status.LastBackup, err = s.repo.Latest(ctx); err != nil {
		return Status{}, err
	}
	if status.LastSuccess, err = s.repo.LatestSucceeded(ctx); err != nil {
		return Status{}, err
	}
	if status.LastDownloadAt, err = s.repo.LastDownload(ctx); err != nil {
		return Status{}, err
	}
	if migration, err := s.objects.MigrationStatus(ctx); err == nil {
		status.Storage = &migration
	} else {
		s.logger.WarnContext(ctx, "storage status unavailable", "error", err)
	}
	if s.certificates != nil {
		if expiry, err := s.certificates(ctx); err == nil {
			status.CertificateExpiry = expiry
			status.CertificateExpiring = expiry != nil && expiry.Sub(s.clock.Now()) < config.CertificateWarning
		} else {
			s.logger.WarnContext(ctx, "certificate probe failed", "error", err)
		}
	}
	return status, nil
}

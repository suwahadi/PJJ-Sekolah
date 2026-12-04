package mailer

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/riverqueue/river"
)

const (
	ProviderSMTP  = "smtp"
	ProviderBrevo = "brevo"

	SecurityStartTLS = "starttls"
	SecurityTLS      = "tls"

	brevoEndpoint = "https://api.brevo.com/v3/smtp/email"
	sendTimeout   = 30 * time.Second
)

var ErrNotConfigured = errors.New("mailer: provider is not configured")

type Message struct {
	To      string
	Subject string
	Text    string
}

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	Security string
}

type Config struct {
	Provider    string
	From        string
	FromName    string
	SMTP        SMTPConfig
	BrevoAPIKey string
}

type Source interface {
	MailConfig(ctx context.Context) (Config, error)
}

type Mailer struct {
	source Source
	client *http.Client
}

func New(source Source) *Mailer {
	return &Mailer{source: source, client: &http.Client{Timeout: sendTimeout}}
}

func (m *Mailer) Send(ctx context.Context, msg Message) error {
	cfg, err := m.source.MailConfig(ctx)
	if err != nil {
		return err
	}
	if cfg.From == "" {
		return ErrNotConfigured
	}
	switch cfg.Provider {
	case ProviderBrevo:
		return m.sendBrevo(ctx, cfg, msg)
	default:
		return sendSMTP(ctx, cfg, msg)
	}
}

func (m *Mailer) sendBrevo(ctx context.Context, cfg Config, msg Message) error {
	if cfg.BrevoAPIKey == "" {
		return ErrNotConfigured
	}
	payload := map[string]any{
		"sender":      map[string]string{"name": cfg.FromName, "email": cfg.From},
		"to":          []map[string]string{{"email": msg.To}},
		"subject":     msg.Subject,
		"textContent": msg.Text,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, brevoEndpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("api-key", cfg.BrevoAPIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= http.StatusMultipleChoices {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("mailer: brevo responded %d: %s", resp.StatusCode, detail)
	}
	return nil
}

func sendSMTP(ctx context.Context, cfg Config, msg Message) error {
	if cfg.SMTP.Host == "" {
		return ErrNotConfigured
	}
	address := net.JoinHostPort(cfg.SMTP.Host, strconv.Itoa(cfg.SMTP.Port))
	tlsConfig := &tls.Config{ServerName: cfg.SMTP.Host, MinVersion: tls.VersionTLS12}
	var conn net.Conn
	var err error
	dialer := &net.Dialer{Timeout: sendTimeout}
	if cfg.SMTP.Security == SecurityTLS {
		conn, err = (&tls.Dialer{NetDialer: dialer, Config: tlsConfig}).DialContext(ctx, "tcp", address)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", address)
	}
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(sendTimeout))
	client, err := smtp.NewClient(conn, cfg.SMTP.Host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer func() { _ = client.Close() }()
	if cfg.SMTP.Security == SecurityStartTLS {
		if err := client.StartTLS(tlsConfig); err != nil {
			return err
		}
	}
	if cfg.SMTP.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", cfg.SMTP.Username, cfg.SMTP.Password, cfg.SMTP.Host)); err != nil {
			return err
		}
	}
	if err := client.Mail(cfg.From); err != nil {
		return err
	}
	if err := client.Rcpt(msg.To); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(buildMIME(cfg, msg)); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func buildMIME(cfg Config, msg Message) []byte {
	var b strings.Builder
	from := cfg.From
	if cfg.FromName != "" {
		from = fmt.Sprintf("%s <%s>", mime.QEncoding.Encode("utf-8", cfg.FromName), cfg.From)
	}
	fmt.Fprintf(&b, "From: %s\r\n", from)
	fmt.Fprintf(&b, "To: %s\r\n", msg.To)
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", msg.Subject))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().UTC().Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(strings.ReplaceAll(msg.Text, "\n", "\r\n"))
	return []byte(b.String())
}

type SendArgs struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Text    string `json:"text"`
}

func (SendArgs) Kind() string { return "mail.send" }

type SendWorker struct {
	river.WorkerDefaults[SendArgs]
	Mailer *Mailer
}

func (w *SendWorker) Work(ctx context.Context, job *river.Job[SendArgs]) error {
	err := w.Mailer.Send(ctx, Message{To: job.Args.To, Subject: job.Args.Subject, Text: job.Args.Text})
	if errors.Is(err, ErrNotConfigured) {
		return river.JobCancel(err)
	}
	return err
}

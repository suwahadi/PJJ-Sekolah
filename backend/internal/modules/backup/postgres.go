package backup

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"strings"

	"pjj/internal/platform/config"
)

const (
	maxToolOutput = 4096
	resetSchema   = "BEGIN;\nDROP SCHEMA IF EXISTS public CASCADE;\nCREATE SCHEMA public;\n"
	commitRestore = "\nCOMMIT;\n"
)

type Database interface {
	Dump(ctx context.Context, w io.Writer) error
	Restore(ctx context.Context, r io.Reader) error
}

type Postgres struct {
	URL        string
	DumpBin    string
	RestoreBin string
	PsqlBin    string
}

func NewPostgres(databaseURL string) Postgres {
	return Postgres{URL: databaseURL, DumpBin: config.PGDumpBinary, RestoreBin: config.PGRestoreBinary, PsqlBin: config.PSQLBinary}
}

type limitedBuffer struct {
	bytes.Buffer
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := maxToolOutput - b.Len(); room > 0 {
		b.Buffer.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}

func (p Postgres) connection() (string, []string) {
	env := os.Environ()
	parsed, err := url.Parse(p.URL)
	if err != nil || parsed.User == nil {
		return p.URL, env
	}
	if password, ok := parsed.User.Password(); ok {
		env = append(env, "PGPASSWORD="+password)
		parsed.User = url.User(parsed.User.Username())
	}
	return parsed.String(), env
}

func (p Postgres) run(ctx context.Context, bin string, args []string, stdin io.Reader, stdout io.Writer) error {
	dsn, env := p.connection()
	cmd := exec.CommandContext(ctx, bin, append(args, "--dbname="+dsn)...)
	cmd.Env = env
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	var stderr limitedBuffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w: %s", bin, err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func (p Postgres) Dump(ctx context.Context, w io.Writer) error {
	return p.run(ctx, p.DumpBin, []string{
		"--format=custom", "--compress=0", "--no-owner", "--no-privileges", "--exclude-schema=" + config.JobSchema,
	}, nil, w)
}

func (p Postgres) Restore(ctx context.Context, r io.Reader) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	dsn, env := p.connection()
	script := exec.CommandContext(ctx, p.RestoreBin, "--no-owner", "--no-privileges", "--file=-")
	script.Env = env
	script.Stdin = r
	var scriptErr limitedBuffer
	script.Stderr = &scriptErr
	statements, err := script.StdoutPipe()
	if err != nil {
		return err
	}
	feed, sink := io.Pipe()
	apply := exec.CommandContext(ctx, p.PsqlBin, "--no-psqlrc", "--quiet", "--set=ON_ERROR_STOP=1", "--dbname="+dsn)
	apply.Env = env
	apply.Stdin = feed
	apply.Stdout = io.Discard
	var applyErr limitedBuffer
	apply.Stderr = &applyErr
	if err := script.Start(); err != nil {
		return fmt.Errorf("%s: %w", p.RestoreBin, err)
	}
	scriptDone := make(chan error, 1)
	go func() {
		err := writeRestore(sink, statements, script)
		_ = sink.CloseWithError(err)
		scriptDone <- err
	}()
	runErr := apply.Run()
	_ = feed.Close()
	if err := <-scriptDone; err != nil {
		cancel()
		return fmt.Errorf("%s: %w: %s", p.RestoreBin, err, strings.TrimSpace(scriptErr.String()))
	}
	if runErr != nil {
		return fmt.Errorf("%s: %w: %s", p.PsqlBin, runErr, strings.TrimSpace(applyErr.String()))
	}
	return nil
}

func writeRestore(sink io.Writer, statements io.Reader, script *exec.Cmd) error {
	if _, err := io.WriteString(sink, resetSchema); err != nil {
		_ = script.Wait()
		return err
	}
	if _, err := io.Copy(sink, statements); err != nil {
		_ = script.Wait()
		return err
	}
	if err := script.Wait(); err != nil {
		return err
	}
	_, err := io.WriteString(sink, commitRestore)
	return err
}

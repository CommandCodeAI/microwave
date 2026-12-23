package image

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/CommandCodeAI/microwave/internal/config"
)

const progressInterval = 500 * time.Millisecond

// ErrHashMismatch is returned (wrapped) when a file is not the pinned one.
var ErrHashMismatch = errors.New("sha256 mismatch")

// ErrNoISO is returned (wrapped) when no Windows ISO source was given.
var ErrNoISO = errors.New("windows iso not found")

// VerifyDownloads makes sure the Windows ISO and every pinned download are
// in Downloads with the expected sha256, fetching what is missing. The ISO
// comes from src.File (cloned when the filesystem allows) or src.URL; the
// download link is per-session (24 h) from Microsoft, fetched by setup or
// brought by the user. It returns the ISO path.
func VerifyDownloads(ctx context.Context, src ISOSource, p Progress) (string, error) {
	paths := config.Paths()
	// Before anything below creates Home as a side effect with 0755.
	if err := config.EnsureHome(); err != nil {
		return "", err
	}
	if err := os.MkdirAll(paths.Downloads, 0o755); err != nil {
		return "", fmt.Errorf("create downloads dir: %w", err)
	}
	isoPath := config.ISOPath()
	if err := ensureISO(ctx, isoPath, src.URL, src.File, p); err != nil {
		return "", err
	}
	items := append([]config.Download{config.WindowsISO}, config.Downloads...)
	for _, item := range items {
		path := filepath.Join(paths.Downloads, item.Name)
		if item.Name == config.WindowsISO.Name {
			path = isoPath
		} else {
			if err := ensureFile(ctx, item, path, p); err != nil {
				return "", err
			}
		}
		accepted := []string{item.SHA256}
		isISO := item.Name == config.WindowsISO.Name
		if isISO {
			accepted = append(accepted, src.SHA256, recordedHash(path))
		}
		actual, err := checkFile(ctx, item, path, p, accepted...)
		if err != nil {
			return "", err
		}
		if isISO && !strings.EqualFold(actual, item.SHA256) {
			recordHash(path, actual)
		}
	}
	return isoPath, nil
}

// ISOSource says where the Windows ISO comes from. URL and File are
// alternatives (both empty means it is already in Downloads). SHA256 is an
// extra hash to accept for the ISO, the one Microsoft publishes for the
// build it just linked; the pinned hash is always accepted too.
type ISOSource struct {
	URL, File, SHA256 string
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func ensureISO(ctx context.Context, isoPath, isoURL, isoFile string, p Progress) error {
	name := config.WindowsISO.Name
	if exists(isoPath) {
		return nil
	}
	if isoFile != "" {
		return cloneOrCopy(ctx, isoFile, isoPath, name, p)
	}
	if seed, ok := seedFile(name); ok {
		return cloneOrCopy(ctx, seed, isoPath, name, p)
	}
	if isoURL == "" {
		return fmt.Errorf("%w: missing %s. Get a link from %s (%s) and pass it with --iso-url, pass the file with --iso-file, or save the ISO there",
			ErrNoISO, isoPath, config.WindowsISO.URL, config.WindowsISO.Note)
	}
	return fetch(ctx, isoURL, isoPath, name, p)
}

func ensureFile(ctx context.Context, item config.Download, path string, p Progress) error {
	if exists(path) {
		return nil
	}
	if seed, ok := seedFile(item.Name); ok {
		return cloneOrCopy(ctx, seed, path, item.Name, p)
	}
	return fetch(ctx, item.URL, path, item.Name, p)
}

// hashSuffix names the sidecar that remembers a Microsoft-published hash the
// ISO was verified against, so a re-run of setup accepts the same file again
// instead of deleting it for not matching the pinned hash.
const hashSuffix = ".sha256"

// recordedHash returns the hash recorded next to the ISO, or "" if none.
func recordedHash(path string) string {
	raw, err := os.ReadFile(path + hashSuffix)
	if err != nil {
		return ""
	}
	hash := strings.TrimSpace(string(raw))
	if _, err := hex.DecodeString(hash); err != nil || len(hash) != 64 {
		return ""
	}
	return hash
}

// recordHash is best effort: without it a re-run just fails verification.
func recordHash(path, hash string) {
	_ = os.WriteFile(path+hashSuffix, []byte(hash+"\n"), 0o600)
}

// HasSeedISO reports whether a local mirror already has the Windows ISO, so
// no link is needed.
func HasSeedISO() bool {
	_, ok := seedFile(config.WindowsISO.Name)
	return ok
}

// seedFile finds a same-named file in <PREFIX>SEED_DOWNLOADS (a local mirror
// that saves a re-download). It is still sha256-verified like any other.
func seedFile(name string) (string, bool) {
	dir := config.Env("SEED_DOWNLOADS")
	if dir == "" {
		return "", false
	}
	path := filepath.Join(dir, name)
	return path, exists(path)
}

// fetchPolicy is how long fetch puts up with a bad connection. Only tests use
// anything but defaultFetchPolicy.
type fetchPolicy struct {
	proto      string        // curl --proto and --proto-redir
	minSpeed   int64         // bytes/s; a connection that stays below it is dropped
	speedTime  time.Duration // how long it may stay below (whole seconds)
	retryDelay time.Duration
	maxStalls  int // attempts in a row that may add nothing
}

// Seen from Microsoft and GitHub: connections stuck at 2 and 150 KB/s while a
// new one to the same file did 8 MB/s or more. Trying again costs a slow line
// little, because the bytes are kept and the limit comes down.
var defaultFetchPolicy = fetchPolicy{
	proto:      "=https",
	minSpeed:   500 << 10,
	speedTime:  30 * time.Second,
	retryDelay: 3 * time.Second,
	maxStalls:  8,
}

// curl exit codes that fetch treats differently from a dropped connection.
const (
	curlBadProtocol = 1
	curlBadURL      = 3
	curlHTTPError   = 22
	curlWriteError  = 23
	curlTooSlow     = 28 // --speed-limit, or a connect timeout
)

// fetch downloads url to target through a .part file, polling its size for
// progress events. A dropped or crawling connection is replaced by a new one
// that resumes from the .part.
func fetch(ctx context.Context, url, target, name string, p Progress) error {
	return fetchWith(ctx, url, target, name, p, defaultFetchPolicy)
}

// fetchWith retries here and not with curl --retry: curl cuts the output back
// to the size it had when the process started, losing what the failed attempt
// downloaded. A new process resumes from the current size.
func fetchWith(ctx context.Context, url, target, name string, p Progress, policy fetchPolicy) error {
	part := target + ".part"
	limit := policy.minSpeed
	stalls, slowDrops := 0, 0
	for {
		before, started := fileSize(part), time.Now()
		status, err := curlResume(ctx, url, part, name, limit, p, policy)
		if err == nil {
			break
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		failure := fmt.Errorf("download %s: %w", name, err)
		exit := exitCode(err)
		if permanentFailure(exit, status) {
			return failure
		}
		gained := fileSize(part) - before
		stalls++
		if gained > 0 {
			stalls = 0
		}
		if stalls >= policy.maxStalls {
			return fmt.Errorf("gave up after %d attempts with no new data: %w", stalls, failure)
		}
		reason := "connection lost"
		if exit == curlTooSlow {
			reason = "connection too slow"
		}
		if exit == curlTooSlow && gained > 0 {
			// An attempt that was fast overall went bad, so keep the limit. If
			// new connections are slow too, it is the line: after the second in
			// a row, halve the limit each time until the download gets through.
			slowDrops++
			if float64(gained)/time.Since(started).Seconds() >= float64(policy.minSpeed) {
				slowDrops = 0
			}
			limit = max(policy.minSpeed>>min(max(slowDrops-1, 0), 9), 1)
		}
		p.emit(Event{Step: "download", Detail: name + ": " + reason + ", reconnecting", Done: fileSize(part)})
		if err := sleep(ctx, policy.retryDelay); err != nil {
			return err
		}
	}
	if err := os.Rename(part, target); err != nil {
		return fmt.Errorf("finish download %s: %w", name, err)
	}
	return nil
}

// curlResume makes one connection that appends to part, and returns the HTTP
// status with any failure. A complete part (416) counts as success to curl.
func curlResume(ctx context.Context, url, part, name string, limit int64, p Progress, policy fetchPolicy) (string, error) {
	cmd := exec.CommandContext(ctx, "curl",
		"-fsSL", "-C", "-", "-w", "%{http_code}",
		"--speed-limit", strconv.FormatInt(limit, 10),
		"--speed-time", strconv.Itoa(int(policy.speedTime.Seconds())),
		"--proto", policy.proto, "--proto-redir", policy.proto, "-o", part, url)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("start curl: %w", err)
	}
	finished := make(chan struct{})
	go pollSize(part, name, "download", p, finished)
	err := cmd.Wait()
	close(finished)
	if err != nil {
		return stdout.String(), fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// permanentFailure reports a failure that a new connection will not fix, such
// as an expired link (403) or a full disk.
func permanentFailure(exit int, status string) bool {
	switch exit {
	case curlHTTPError:
		return strings.HasPrefix(status, "4") && status != "408" && status != "429"
	case curlBadProtocol, curlBadURL, curlWriteError, -1:
		return true
	}
	return false
}

// exitCode is the process's exit status, or -1 if it did not exit by itself.
func exitCode(err error) int {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}

// fileSize is the size of path, 0 if it is not there.
func fileSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}

func pollSize(path, name, step string, p Progress, finished <-chan struct{}) {
	ticker := time.NewTicker(progressInterval)
	defer ticker.Stop()
	for {
		select {
		case <-finished:
			return
		case <-ticker.C:
			if info, err := os.Stat(path); err == nil {
				p.emit(Event{Step: step, Detail: name, Done: info.Size()})
			}
		}
	}
}

// cloneOrCopy places src at dst through a .part file: an APFS clone
// (`cp -c`, instant and no extra space) when possible, else a streamed copy.
func cloneOrCopy(ctx context.Context, src, dst, name string, p Progress) error {
	info, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("read %s: %w", src, err)
	}
	part := dst + ".part"
	_ = os.Remove(part)
	if err := exec.CommandContext(ctx, "cp", "-c", src, part).Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		_ = os.Remove(part)
		if err := copyStream(ctx, src, part, name, info.Size(), p); err != nil {
			_ = os.Remove(part)
			return err
		}
	}
	if err := os.Rename(part, dst); err != nil {
		return fmt.Errorf("finish copy of %s: %w", name, err)
	}
	return nil
}

func copyStream(ctx context.Context, src, dst, name string, total int64, p Progress) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open %s: %w", src, err)
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("create %s: %w", dst, err)
	}
	reporter := &progressWriter{ctx: ctx, w: out, step: "copy", name: name, total: total, p: p}
	if _, err := io.Copy(reporter, in); err != nil {
		out.Close()
		return fmt.Errorf("copy %s: %w", name, err)
	}
	return out.Close()
}

// progressWriter counts bytes and emits at most one event per interval. It
// also stops a long copy or hash when ctx is cancelled.
type progressWriter struct {
	ctx   context.Context
	w     io.Writer
	step  string
	name  string
	total int64
	done  int64
	last  time.Time
	p     Progress
}

func (w *progressWriter) Write(b []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := w.w.Write(b)
	w.done += int64(n)
	if time.Since(w.last) >= progressInterval {
		w.last = time.Now()
		w.p.emit(Event{Step: w.step, Detail: w.name, Done: w.done, Total: w.total})
	}
	return n, err
}

// sha256File streams the file through the hash, reporting progress.
func sha256File(ctx context.Context, path, name string, p Progress) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("stat %s: %w", path, err)
	}
	hash := sha256.New()
	reporter := &progressWriter{ctx: ctx, w: hash, step: "verify", name: name, total: info.Size(), p: p}
	if _, err := io.Copy(reporter, file); err != nil {
		return "", fmt.Errorf("hash %s: %w", name, err)
	}
	p.emit(Event{Step: "verify", Detail: name, Done: info.Size(), Total: info.Size()})
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// verifyFile checks one file against its pinned hash, or any of the extra
// accepted hashes. A mismatching file is deleted so the next run fetches it
// again instead of failing forever.
func verifyFile(ctx context.Context, item config.Download, path string, p Progress, accepted ...string) error {
	_, err := checkFile(ctx, item, path, p, accepted...)
	return err
}

// checkFile is verifyFile that also returns the file's sha256.
func checkFile(ctx context.Context, item config.Download, path string, p Progress, accepted ...string) (string, error) {
	actual, err := sha256File(ctx, path, item.Name, p)
	if err != nil {
		return "", err
	}
	if len(accepted) == 0 {
		accepted = []string{item.SHA256}
	}
	for _, want := range accepted {
		if want != "" && strings.EqualFold(actual, want) {
			return actual, nil
		}
	}
	_ = os.Remove(path)
	_ = os.Remove(path + hashSuffix)
	return "", fmt.Errorf("%w for %s: got %s, want %s (removed; expected: %s)", ErrHashMismatch, item.Name, actual, item.SHA256, item.Note)
}

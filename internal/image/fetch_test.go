package image

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

var testFetchPolicy = fetchPolicy{
	proto:      "=http",
	minSpeed:   200_000,
	speedTime:  time.Second,
	retryDelay: 10 * time.Millisecond,
	maxStalls:  3,
}

// rangeServer serves body with Range support and records where each request
// started. serve decides how the bytes of request n (from 1) go out.
type rangeServer struct {
	*httptest.Server
	mu     sync.Mutex
	starts []int
}

func newRangeServer(t *testing.T, body []byte, serve func(n int, w http.ResponseWriter, r *http.Request, rest []byte)) *rangeServer {
	s := &rangeServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		from, _ := strings.CutPrefix(r.Header.Get("Range"), "bytes=")
		start, _ := strconv.Atoi(strings.TrimSuffix(from, "-"))
		s.mu.Lock()
		s.starts = append(s.starts, start)
		n := len(s.starts)
		s.mu.Unlock()
		if start >= len(body) {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", len(body)))
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(body)-start))
		if start > 0 {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, len(body)-1, len(body)))
			w.WriteHeader(http.StatusPartialContent)
		}
		serve(n, w, r, body[start:])
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *rangeServer) requests() []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]int(nil), s.starts...)
}

// trickle sends data in chunks with a pause between them, until the client
// goes away.
func trickle(w http.ResponseWriter, r *http.Request, data []byte, chunk int, pause time.Duration) {
	for len(data) > 0 {
		n := min(chunk, len(data))
		if _, err := w.Write(data[:n]); err != nil {
			return
		}
		w.(http.Flusher).Flush()
		data = data[n:]
		select {
		case <-r.Context().Done():
			return
		case <-time.After(pause):
		}
	}
}

func testBody(size int) []byte {
	body := make([]byte, size)
	for i := range body {
		body[i] = byte(i % 251)
	}
	return body
}

func fetchTest(t *testing.T, url string, target string, p Progress) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return fetchWith(ctx, url, target, "file", p, testFetchPolicy)
}

func wantFile(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("got %d bytes that differ from the %d served", len(got), len(want))
	}
}

func TestFetchReplacesSlowConnection(t *testing.T) {
	body := testBody(2_000_000)
	server := newRangeServer(t, body, func(n int, w http.ResponseWriter, r *http.Request, rest []byte) {
		if n > 1 {
			_, _ = w.Write(rest)
			return
		}
		_, _ = w.Write(rest[:1_000_000])
		trickle(w, r, rest[1_000_000:], 100, 100*time.Millisecond)
	})
	var mu sync.Mutex
	var reconnected bool
	target := filepath.Join(t.TempDir(), "file")
	err := fetchTest(t, server.URL, target, func(e Event) {
		mu.Lock()
		defer mu.Unlock()
		reconnected = reconnected || strings.Contains(e.Detail, "reconnecting")
	})
	if err != nil {
		t.Fatal(err)
	}
	wantFile(t, target, body)
	if starts := server.requests(); len(starts) != 2 || starts[1] < 1_000_000 {
		t.Errorf("requests started at %v, want a second one resuming past 1000000", starts)
	}
	if !reconnected {
		t.Error("no progress event about reconnecting")
	}
}

// A line that is always below the limit must still get the whole file.
func TestFetchFinishesOnSlowLine(t *testing.T) {
	body := testBody(300_000)
	server := newRangeServer(t, body, func(_ int, w http.ResponseWriter, r *http.Request, rest []byte) {
		trickle(w, r, rest, 4_000, 100*time.Millisecond) // 40 KB/s
	})
	target := filepath.Join(t.TempDir(), "file")
	if err := fetchTest(t, server.URL, target, nil); err != nil {
		t.Fatal(err)
	}
	wantFile(t, target, body)
	if starts := server.requests(); len(starts) < 2 {
		t.Errorf("requests started at %v, want the limit to have dropped at least one", starts)
	}
}

func TestFetchResumesCutConnection(t *testing.T) {
	body := testBody(100_000)
	server := newRangeServer(t, body, func(n int, w http.ResponseWriter, _ *http.Request, rest []byte) {
		if n < 6 {
			rest = rest[:10_000] // short of Content-Length, so the server hangs up
		}
		_, _ = w.Write(rest)
	})
	target := filepath.Join(t.TempDir(), "file")
	if err := fetchTest(t, server.URL, target, nil); err != nil {
		t.Fatal(err)
	}
	wantFile(t, target, body)
	if got, want := fmt.Sprint(server.requests()), "[0 10000 20000 30000 40000 50000]"; got != want {
		t.Errorf("requests started at %s, want %s", got, want)
	}
}

func TestFetchAcceptsCompletePart(t *testing.T) {
	body := testBody(1_000)
	server := newRangeServer(t, body, nil)
	target := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(target+".part", body, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := fetchTest(t, server.URL, target, nil); err != nil {
		t.Fatal(err)
	}
	wantFile(t, target, body)
}

func TestFetchStatusErrors(t *testing.T) {
	for _, tc := range []struct{ status, requests int }{
		{http.StatusForbidden, 1},
		{http.StatusNotFound, 1},
		{http.StatusServiceUnavailable, testFetchPolicy.maxStalls},
	} {
		t.Run(strconv.Itoa(tc.status), func(t *testing.T) {
			var mu sync.Mutex
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				requests++
				w.WriteHeader(tc.status)
			}))
			defer server.Close()
			target := filepath.Join(t.TempDir(), "file")
			if err := os.WriteFile(target+".part", []byte("kept"), 0o600); err != nil {
				t.Fatal(err)
			}
			err := fetchTest(t, server.URL, target, nil)
			if err == nil || !strings.Contains(err.Error(), strconv.Itoa(tc.status)) {
				t.Fatalf("error %v, want one naming %d", err, tc.status)
			}
			mu.Lock()
			defer mu.Unlock()
			if requests != tc.requests {
				t.Errorf("%d requests, want %d", requests, tc.requests)
			}
			wantFile(t, target+".part", []byte("kept"))
		})
	}
}

func TestFetchCancelKeepsPart(t *testing.T) {
	body := testBody(100_000)
	server := newRangeServer(t, body, func(_ int, w http.ResponseWriter, r *http.Request, rest []byte) {
		_, _ = w.Write(rest[:50_000])
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	target := filepath.Join(t.TempDir(), "file")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		for fileSize(target+".part") == 0 && ctx.Err() == nil {
			time.Sleep(10 * time.Millisecond)
		}
		cancel()
	}()
	policy := testFetchPolicy
	policy.speedTime = 30 * time.Second
	err := fetchWith(ctx, server.URL, target, "file", nil, policy)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v, want context.Canceled", err)
	}
	// curl buffers its writes, so the end of what was sent may not be there.
	kept, err := os.ReadFile(target + ".part")
	if err != nil || len(kept) == 0 || !bytes.HasPrefix(body, kept) {
		t.Fatalf("part has %d bytes (%v), want the start of the body", len(kept), err)
	}
}

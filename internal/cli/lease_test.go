package cli

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func TestParseLeaseMode(t *testing.T) {
	for _, mode := range []string{"text", "desktop", "admin"} {
		if got, err := parseLeaseMode(mode); err != nil || string(got) != mode {
			t.Errorf("parseLeaseMode(%q) = %q, %v", mode, got, err)
		}
	}
	if _, err := parseLeaseMode("gpu"); err == nil {
		t.Error("an unknown mode must be a usage error")
	}
}

func TestHoldUntilClosedReleasesOnEOF(t *testing.T) {
	if err := holdUntilClosed(context.Background(), strings.NewReader("")); err != nil {
		t.Fatalf("EOF is a normal release: %v", err)
	}
}

func TestHoldUntilClosedWaitsForTheHolder(t *testing.T) {
	r, w := io.Pipe()
	defer w.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := holdUntilClosed(ctx, r); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("an open stdin must hold until the deadline, got %v", err)
	}
	ctx, cancel = context.WithCancel(context.Background())
	cancel()
	if err := holdUntilClosed(ctx, r); err != nil {
		t.Fatalf("a signal is a normal release: %v", err)
	}
}

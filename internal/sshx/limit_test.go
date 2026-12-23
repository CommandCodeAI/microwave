package sshx

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeSSH puts a script named ssh first on PATH.
func fakeSSH(t *testing.T, script string) {
	t.Helper()
	t.Setenv("WINDOWS_HOME", t.TempDir())
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
}

func TestRunStopsAnEndlessReply(t *testing.T) {
	for _, stream := range []string{"", " >&2"} {
		fakeSSH(t, "exec yes 0123456789012345678901234567890123456789"+stream+"\n")
		start := time.Now()
		res := Run(context.Background(), "x", Opts{Timeout: 30 * time.Second, NoScale: true})
		if len(res.Stdout) > maxCapture || len(res.Stderr) > maxCapture {
			t.Errorf("kept %d + %d bytes, limit %d", len(res.Stdout), len(res.Stderr), maxCapture)
		}
		if res.Code == 0 || !res.Transport || res.TimedOut || !strings.Contains(res.StderrTail, "more than") {
			t.Errorf("code %d transport %v timedOut %v tail %q", res.Code, res.Transport, res.TimedOut, res.StderrTail)
		}
		if time.Since(start) > 20*time.Second {
			t.Error("the call ran until its timeout instead of stopping at the limit")
		}
	}
}

func TestRunKeepsANormalReply(t *testing.T) {
	fakeSSH(t, "echo out; echo err >&2; exit 3\n")
	res := Run(context.Background(), "x", Opts{})
	if res.Code != 3 || res.Stdout != "out\n" || res.Stderr != "err\n" || res.Transport {
		t.Errorf("%+v", res)
	}
}

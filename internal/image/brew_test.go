package image

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOnlyQEMUFailed(t *testing.T) {
	qemu, firmware, disk := Check{Name: checkNameQEMU}, Check{Name: checkNameFirmware}, Check{Name: "Free disk"}
	for name, tc := range map[string]struct {
		failed []Check
		want   bool
	}{
		"nothing failed":       {nil, false},
		"qemu missing":         {[]Check{qemu, firmware}, true},
		"qemu too old":         {[]Check{qemu}, true},
		"another check failed": {[]Check{qemu, firmware, disk}, false},
	} {
		if got := OnlyQEMUFailed(tc.failed); got != tc.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

// fakeBrew puts a brew on PATH that logs its calls. installed says whether it
// already has qemu; code is what install and upgrade exit with.
func fakeBrew(t *testing.T, installed bool, code string) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	has := "1"
	if installed {
		has = "0"
	}
	script := "#!/bin/sh\necho \"$* ask=$HOMEBREW_NO_ASK\" >> " + log + "\n[ \"$1\" = list ] && exit " + has + "\necho pouring\nexit " + code + "\n"
	if err := os.WriteFile(filepath.Join(dir, "brew"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	return log
}

func TestInstallQEMU(t *testing.T) {
	for name, tc := range map[string]struct {
		installed bool
		want      string
	}{"missing": {false, "install qemu ask=1"}, "too old": {true, "upgrade qemu ask=1"}} {
		t.Run(name, func(t *testing.T) {
			log := fakeBrew(t, tc.installed, "0")
			var out bytes.Buffer
			if err := InstallQEMU(context.Background(), &out); err != nil {
				t.Fatal(err)
			}
			calls, _ := os.ReadFile(log)
			if !strings.Contains(string(calls), tc.want) || !strings.Contains(out.String(), "pouring") {
				t.Errorf("calls %q, output %q", calls, out.String())
			}
		})
	}
}

func TestInstallQEMUFails(t *testing.T) {
	fakeBrew(t, false, "3")
	if err := InstallQEMU(context.Background(), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "brew install qemu") {
		t.Errorf("a failed brew must be reported: %v", err)
	}
	t.Setenv("PATH", t.TempDir())
	if err := InstallQEMU(context.Background(), &bytes.Buffer{}); !errors.Is(err, ErrNoHomebrew) {
		t.Errorf("no brew: %v", err)
	}
}

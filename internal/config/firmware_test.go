package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFirmwareVarsTemplate(t *testing.T) {
	const legacy, current = "edk2-arm-vars.fd", "edk2-aarch64-vars.fd"
	for name, tc := range map[string]struct {
		files []string
		want  string
	}{
		"QEMU 11.1": {[]string{legacy}, legacy},
		"QEMU 11.2": {[]string{current}, current},
		"both":      {[]string{legacy, current}, current},
		"neither":   {nil, current},
	} {
		prefix := t.TempDir()
		dir := filepath.Join(prefix, "share", "qemu")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, file := range tc.files {
			if err := os.WriteFile(filepath.Join(dir, file), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("HOMEBREW_PREFIX", prefix)
		if got := FirmwareVarsTemplate(); got != filepath.Join(dir, tc.want) {
			t.Errorf("%s: got %s", name, got)
		}
	}
}

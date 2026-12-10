package config

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestEnsureHomeTightensAnExistingHome(t *testing.T) {
	t.Setenv("WINDOWS_HOME", t.TempDir())
	home := Home()
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := EnsureHome(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(home)
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("home mode %v err %v, want 0700", info.Mode().Perm(), err)
	}
}

func TestEnsureHomeCreatesIt(t *testing.T) {
	t.Setenv("WINDOWS_HOME", t.TempDir()+"/nested/root")
	home := Home()
	if err := EnsureHome(); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(home); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("home mode %v err %v, want 0700", info.Mode().Perm(), err)
	}
}

func TestCheckHostMemoryRefusesUnderPressure(t *testing.T) {
	cases := []struct {
		name    string
		reading HostMemory
		refuse  bool
		mention string
	}{
		{"normal with headroom", HostMemory{FreePercent: 40, Pressure: PressureNormal}, false, ""},
		{"warning though free looks fine", HostMemory{FreePercent: 33, Pressure: PressureWarn, SwapUsedMB: 6847}, true, "memory pressure warning (6.7 GB in swap)"},
		{"critical", HostMemory{FreePercent: 20, Pressure: PressureCritical, SwapUsedMB: 512}, true, "memory pressure critical (512 MB in swap)"},
		{"low free percent", HostMemory{FreePercent: 9, Pressure: PressureNormal}, true, "9% free, need 15%"},
		{"unreadable never blocks", HostMemory{}, false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := checkHostMemory(c.reading, 3072, 15)
			if (err != nil) != c.refuse {
				t.Fatalf("refuse = %v, want %v (err %v)", err != nil, c.refuse, err)
			}
			if err == nil {
				return
			}
			if !errors.Is(err, ErrLowMemory) {
				t.Errorf("error does not wrap ErrLowMemory: %v", err)
			}
			if !strings.Contains(err.Error(), c.mention) {
				t.Errorf("error %q does not mention %q", err, c.mention)
			}
		})
	}
}

func TestParseSwapUsedMB(t *testing.T) {
	used, err := parseSwapUsedMB("total = 8192.00M  used = 6847.25M  free = 1344.75M  (encrypted)\n")
	if err != nil || used != 6847 {
		t.Fatalf("parseSwapUsedMB = %d, %v; want 6847", used, err)
	}
	if _, err := parseSwapUsedMB("nonsense"); err == nil {
		t.Fatal("parseSwapUsedMB accepted nonsense")
	}
}

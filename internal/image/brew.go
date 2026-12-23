package image

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

// The names of the checks that a missing or old QEMU fails.
const (
	checkNameQEMU     = "QEMU >= 11.1"
	checkNameFirmware = "UEFI firmware"
)

// ErrNoHomebrew means QEMU cannot be installed for the user: there is no
// `brew` on PATH, and installing a package manager is the user's decision.
var ErrNoHomebrew = errors.New("Homebrew is not installed")

// OnlyQEMUFailed reports whether installing QEMU would fix every failed check.
// The firmware files ship with QEMU, so they are missing when it is.
func OnlyQEMUFailed(failed []Check) bool {
	needsQEMU := false
	for _, check := range failed {
		if check.Name != checkNameQEMU && check.Name != checkNameFirmware {
			return false
		}
		needsQEMU = true
	}
	return needsQEMU
}

// InstallQEMU installs QEMU with Homebrew, or upgrades the copy Homebrew
// already has. Homebrew's own output goes to out.
func InstallQEMU(ctx context.Context, out io.Writer) error {
	brew, err := exec.LookPath("brew")
	if err != nil {
		return ErrNoHomebrew
	}
	action := "install"
	if exec.CommandContext(ctx, brew, "list", "--versions", "qemu").Run() == nil {
		action = "upgrade"
	}
	cmd := exec.CommandContext(ctx, brew, action, "qemu")
	// The user already said yes, so brew must not ask again.
	cmd.Env = append(os.Environ(), "HOMEBREW_NO_ASK=1")
	cmd.Stdout, cmd.Stderr = out, out
	// Let brew clean up its lock and partial files on Ctrl-C.
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 10 * time.Second
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("brew %s qemu: %w", action, err)
	}
	return nil
}

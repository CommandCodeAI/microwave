package cli

import (
	"context"
	"errors"
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/vipulgupta2048/microwave/internal/brand"
	"github.com/vipulgupta2048/microwave/internal/lock"
	"github.com/vipulgupta2048/microwave/internal/ops"
	"github.com/vipulgupta2048/microwave/internal/vm"
)

// leasePayload is the JSON shape of `lease`, printed once the lease is held.
type leasePayload struct {
	Lease   string        `json:"lease"`
	Env     string        `json:"env"`
	Mode    lock.Mode     `json:"mode"`
	Started bool          `json:"started"`
	Ready   *readyPayload `json:"ready,omitempty"`
}

// parseLeaseMode accepts the modes a caller may hold.
func parseLeaseMode(mode string) (lock.Mode, error) {
	switch lock.Mode(mode) {
	case lock.ModeText, lock.ModeDesktop, lock.ModeAdmin:
		return lock.Mode(mode), nil
	}
	return "", usagef("--mode %q must be text, desktop or admin", mode)
}

func (a *app) leaseCmd() *cobra.Command {
	var (
		mode, purpose string
		opts          vm.UpOptions
	)
	cmd := &cobra.Command{
		Use:   "lease",
		Short: "Hold the VM for a whole job (starting it if needed) until stdin closes",
		Long: "Hold one lease on the VM for as long as stdin stays open, for a job that calls\n" +
			brand.Name + " many times (a test run, a script). It starts Windows when it is not\n" +
			"running, prints the lease once held, then waits. Calls made with " + lock.LeaseEnv + "\n" +
			"set to the lease are covered by it: they don't queue behind their own job, and\n" +
			"`down` without --force refuses while the lease is held. Closing stdin, Ctrl+C or\n" +
			"the holder dying releases it. The VM stays up afterwards, like after `exec`.",
		Example: "  " + brand.Name + " lease --json --mode desktop --purpose 'ui test'   # from a parent that keeps stdin open\n" +
			"  " + lock.LeaseEnv + "=<lease> " + brand.Name + " term type 'hi'",
		Args: cobra.NoArgs,
	}
	flags := cmd.Flags()
	flags.StringVar(&mode, "mode", string(lock.ModeText), "text (shared), desktop (one at a time) or admin (alone)")
	flags.StringVar(&purpose, "purpose", "lease", "what the lease is for, shown by status")
	flags.BoolVar(&opts.VNC, "vnc", false, "when this starts Windows, also listen for VNC on 127.0.0.1")
	flags.BoolVar(&opts.Offline, "offline", false, "when this starts Windows, no guest internet")
	cmd.RunE = a.run(shellDeadline, func(ctx context.Context, _ *cobra.Command, _ []string) error {
		m, err := parseLeaseMode(mode)
		if err != nil {
			return err
		}
		l := a.lease(purpose, m)
		l.Up.VNC, l.Up.Offline = opts.VNC, opts.Offline
		var started *vm.Ready
		onStarted := l.Started
		l.Started = func(ready *vm.Ready, err error) {
			started = ready
			onStarted(ready, err)
		}
		return ops.WithVM(ctx, l, func(ctx context.Context) error {
			a.leaseHeld(m, started)
			return holdUntilClosed(ctx, os.Stdin)
		})
	})
	return cmd
}

// leaseHeld reports the held lease: one JSON object, or the line to export.
func (a *app) leaseHeld(m lock.Mode, started *vm.Ready) {
	id := heldLeaseID(m)
	payload := leasePayload{Lease: id, Env: lock.LeaseEnv, Mode: m, Started: started != nil}
	if started != nil {
		ready := newReadyPayload(*started, false)
		payload.Ready = &ready
	}
	a.out.Emit("lease", payload)
	a.out.Line("export %s=%s", lock.LeaseEnv, id)
	a.out.Hint("holding the VM (%s); close stdin (Ctrl+D) or Ctrl+C to release", m)
}

// heldLeaseID finds this process's active lease of mode m. One command
// holds one lease, so the newest match is it.
func heldLeaseID(m lock.Mode) string {
	pid := os.Getpid()
	var newest lock.Holder
	for _, holder := range lock.List() {
		if holder.PID == pid && holder.Mode == m && !holder.Waiting && holder.Seq >= newest.Seq {
			newest = holder
		}
	}
	if newest.PID == 0 {
		return ""
	}
	return newest.ID()
}

// holdUntilClosed blocks until r reaches EOF (or fails) or ctx ends. A
// closed stdin is the normal release; a deadline or signal ends it too.
func holdUntilClosed(ctx context.Context, r io.Reader) error {
	closed := make(chan struct{})
	go func() {
		_, _ = io.Copy(io.Discard, r)
		close(closed)
	}()
	select {
	case <-closed:
		return nil
	case <-ctx.Done():
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return ctx.Err()
		}
		return nil
	}
}

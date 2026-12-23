package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/CommandCodeAI/microwave/internal/brand"
	"github.com/CommandCodeAI/microwave/internal/config"
	"github.com/CommandCodeAI/microwave/internal/image"
	"github.com/CommandCodeAI/microwave/internal/lock"
	"github.com/CommandCodeAI/microwave/internal/ui"
	"github.com/CommandCodeAI/microwave/internal/vm"
	"github.com/CommandCodeAI/microwave/internal/winiso"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
)

// Setup phases, in order.
const (
	phaseDoctor    = "check host"
	phaseDownloads = "verify downloads"
	phaseInstall   = "install Windows"
	phaseWarm      = "save warm state"
)

// autoISOTimeout bounds the whole link and hash lookup.
const (
	autoISOTimeout       = 90 * time.Second
	publishedHashTimeout = 15 * time.Second
)

// checkPayload is the JSON shape of one doctor check.
type checkPayload struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
	Fix    string `json:"fix,omitempty"`
}

func checkPayloads(checks []image.Check) []checkPayload {
	payloads := make([]checkPayload, len(checks))
	for i, check := range checks {
		payloads[i] = checkPayload{check.Name, check.OK, check.Detail, check.Fix}
	}
	return payloads
}

// failedChecks returns the checks that did not pass.
func failedChecks(checks []image.Check) []image.Check {
	var failed []image.Check
	for _, check := range checks {
		if !check.OK {
			failed = append(failed, check)
		}
	}
	return failed
}

func (a *app) doctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check this Mac can run Windows VMs",
		Args:  cobra.NoArgs,
		RunE: a.run(quickDeadline, func(_ context.Context, _ *cobra.Command, _ []string) error {
			return a.doctor()
		}),
	}
}

// doctor prints the checks; any failure is a setup problem (exit 2).
func (a *app) doctor() error {
	checks := image.Doctor()
	failed := failedChecks(checks)
	a.out.EmitResult("doctor", len(failed) == 0, map[string]any{"checks": checkPayloads(checks)})
	if !a.out.JSON {
		a.printChecks(checks)
	}
	if len(failed) == 0 {
		return nil
	}
	return &exitError{code: exitUsage, silent: a.out.JSON, err: ui.Explain(
		fmt.Sprintf("%d host check(s) failed", len(failed)), failed[0].Name+": "+failed[0].Detail, failed[0].Fix)}
}

func (a *app) printChecks(checks []image.Check) {
	for _, check := range checks {
		mark := a.out.Tick()
		if !check.OK {
			mark = a.out.Cross()
		}
		a.out.Line("%s %-14s %s", mark, check.Name, a.out.Dim(check.Detail))
		if !check.OK && check.Fix != "" {
			a.out.Line("  %s %s", a.out.Dim("fix:"), check.Fix)
		}
	}
}

type setupFlags struct {
	isoURL, isoFile      string
	rebuild, rebuildWarm bool
	yes                  bool
}

func (a *app) setupCmd() *cobra.Command {
	var f setupFlags
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Build the Windows image once (about half an hour, mostly unattended)",
		Long: "Checks this Mac, offers to install QEMU with Homebrew if it is missing, fetches the Windows ISO link from Microsoft (or use --iso-url / --iso-file), verifies the downloads, installs Windows unattended and saves\n" +
			"the warm state that `up` restores in seconds. Safe to re-run: finished stages are skipped.",
		Args: cobra.NoArgs,
	}
	flags := cmd.Flags()
	flags.StringVar(&f.isoURL, "iso-url", "", "Windows 11 ARM64 ISO download URL (skips the automatic lookup)")
	flags.StringVar(&f.isoFile, "iso-file", "", "path to a Windows 11 ARM64 ISO you already downloaded")
	flags.BoolVar(&f.rebuildWarm, "rebuild-warm", false, "redo only the warm state")
	flags.BoolVar(&f.rebuild, "rebuild", false, "redo everything, including the Windows install")
	flags.BoolVarP(&f.yes, "yes", "y", false, "install or upgrade QEMU without asking")
	cmd.RunE = a.run(setupDeadline, func(ctx context.Context, _ *cobra.Command, _ []string) error {
		return a.setup(ctx, f)
	})
	return cmd
}

// removeImageFiles deletes the files a rebuild regenerates (they are 0444).
func removeImageFiles(f setupFlags) {
	p := config.Paths()
	files := []string{p.WarmDisk, p.WarmVars, p.WarmState, p.ImageMeta}
	if f.rebuild {
		files = append(files, p.BaseDisk, p.BaseVars)
	}
	for _, file := range files {
		os.Remove(file)
	}
}

// fileExists reports whether path exists.
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// setup runs the whole build, skipping finished stages.
func (a *app) setup(ctx context.Context, f setupFlags) error {
	if f.isoURL != "" && f.isoFile != "" {
		return usagef("pass --iso-url or --iso-file, not both")
	}
	if vm.Running() {
		return usage(ui.Explain("Windows is running", "setup needs the VM and its ports to itself", brand.Name+" down"))
	}
	if image.Built() && !f.rebuild && !f.rebuildWarm {
		return a.setupDone(0, true)
	}
	release, err := lock.Acquire(ctx, lock.AcquireOpts{Purpose: "setup", Mode: lock.ModeAdmin})
	if err != nil {
		return err
	}
	defer release(nil)

	checks, err := a.ensureQEMU(ctx, image.Doctor(), f.yes)
	if err != nil {
		return err
	}
	if failed := blockingChecks(checks); len(failed) > 0 {
		a.printChecks(checks)
		return usage(ui.Explain("this Mac is not ready", failed[0].Name+": "+failed[0].Detail, failed[0].Fix))
	}
	src, err := a.resolveISO(ctx, f)
	if err != nil {
		return err
	}
	removeImageFiles(f)
	started := time.Now()
	err = ui.RunSetup(ctx, a.out, []string{phaseDoctor, phaseDownloads, phaseInstall, phaseWarm},
		func(ctx context.Context, report func(ui.Progress)) error {
			return a.build(ctx, src, report)
		})
	if err != nil {
		return err
	}
	return a.setupDone(time.Since(started), false)
}

// ensureQEMU installs QEMU when it is the only thing this Mac lacks, and
// returns the checks as they stand afterwards. Any other problem comes first:
// there is no point installing QEMU on a Mac that cannot run the build.
func (a *app) ensureQEMU(ctx context.Context, checks []image.Check, yes bool) ([]image.Check, error) {
	if !image.OnlyQEMUFailed(blockingChecks(checks)) {
		return checks, nil
	}
	if !yes {
		if !interactive() {
			return nil, usage(ui.Explain("QEMU 11.1 or later is needed", "it runs the Windows VM", brand.Name+" setup --yes   (installs it with Homebrew)"))
		}
		fmt.Fprintf(a.out.Err, "%s Windows runs on QEMU 11.1 or later. Install it with Homebrew now? [Y/n] ", a.out.Mark())
		if !confirm(os.Stdin) {
			return nil, usage(ui.Explain("QEMU 11.1 or later is needed", "it runs the Windows VM", "brew install qemu"))
		}
	}
	err := image.InstallQEMU(ctx, a.out.Err)
	if errors.Is(err, image.ErrNoHomebrew) {
		return nil, usage(ui.Explain("QEMU 11.1 or later is needed", "setup installs it with Homebrew, which is not on this Mac's PATH",
			"install Homebrew from https://brew.sh, then run "+brand.Name+" setup again"))
	}
	if err != nil {
		return nil, err
	}
	return image.Doctor(), nil
}

// confirm reads a yes/no answer; Enter means yes, no input means no.
func confirm(in io.Reader) bool {
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "", "y", "yes":
		return true
	}
	return false
}

// build runs the three engine stages, skipping any already on disk. Engine
// events are re-labelled with the phase that is running.
func (a *app) build(ctx context.Context, src image.ISOSource, report func(ui.Progress)) error {
	phaseOf := func(name string) image.Progress {
		return func(e image.Event) {
			detail := e.Detail
			if detail == "" {
				detail = e.Step
			}
			report(ui.Progress{Step: name, Detail: detail, Done: e.Done, Total: e.Total, Frame: e.Frame})
		}
	}
	report(ui.Progress{Step: phaseDoctor, Detail: "host checks passed"})
	report(ui.Progress{Step: phaseDownloads, Detail: "verifying pinned downloads"})
	iso, err := image.VerifyDownloads(ctx, src, phaseOf(phaseDownloads))
	if err != nil {
		return err
	}
	paths := config.Paths()
	report(ui.Progress{Step: phaseInstall, Detail: "installing Windows unattended"})
	if !fileExists(paths.BaseDisk) {
		if err := image.InstallBase(ctx, iso, phaseOf(phaseInstall)); err != nil {
			return err
		}
	}
	report(ui.Progress{Step: phaseWarm, Detail: "booting once and saving the running state"})
	_, err = image.BuildWarm(ctx, phaseOf(phaseWarm))
	return err
}

// setupDone prints the receipt for a built image.
func (a *app) setupDone(took time.Duration, already bool) error {
	meta, _ := vm.ReadImageMeta()
	rows := [][2]string{{"image", config.Paths().Image}}
	payload := map[string]any{"image": config.Paths().Image, "alreadyBuilt": already, "ms": took.Milliseconds()}
	if meta != nil {
		rows = append(rows, [2]string{"guest", fmt.Sprintf("%d cpu · %.1f GB RAM", meta.CPUs, float64(meta.MemMB)/1024)})
		payload["meta"] = meta
	}
	title := "Windows image ready in " + ui.Duration(took)
	if already {
		title = "Windows image is already built"
		rows = append(rows, [2]string{"redo", brand.Name + " setup --rebuild-warm   (or --rebuild)"})
	}
	a.out.Emit("setup", payload)
	a.out.Receipt(title, rows, brand.Name+" up")
	return nil
}

// resolveISO decides where the Windows ISO comes from: the flags, a file
// already in the downloads folder, a fresh link from Microsoft, or a prompt.
// The Microsoft lookup is best effort: on any failure it says why and falls
// back to asking for a link or a file.
func (a *app) resolveISO(ctx context.Context, f setupFlags) (image.ISOSource, error) {
	client := winiso.NewClient()
	if f.isoURL != "" || f.isoFile != "" {
		return image.ISOSource{URL: f.isoURL, File: expandHome(f.isoFile), SHA256: publishedHash(ctx, client)}, nil
	}
	if fileExists(config.ISOPath()) || image.HasSeedISO() {
		return image.ISOSource{}, nil
	}
	src, err := a.autoISO(ctx, client)
	if ctx.Err() != nil {
		return image.ISOSource{}, ctx.Err()
	}
	if err == nil {
		return src, nil
	}
	fmt.Fprintf(a.out.Err, "%s could not get the Windows ISO link from Microsoft automatically: %v\n", a.out.Cross(), err)
	if !interactive() {
		return image.ISOSource{}, usage(isoMissing())
	}
	url, file, err := a.promptISO(os.Stdin)
	return image.ISOSource{URL: url, File: file, SHA256: publishedHash(ctx, client)}, err
}

// publishedHash is the SHA256 Microsoft lists for the current ISO, or "" when
// it cannot be read: a manually supplied ISO of a newer build can then still
// be verified, and the pinned hash alone applies otherwise.
func publishedHash(ctx context.Context, client *winiso.Client) string {
	ctx, cancel := context.WithTimeout(ctx, publishedHashTimeout)
	defer cancel()
	hash, err := client.PublishedHash(ctx)
	if err != nil {
		return ""
	}
	return hash
}

// autoISO asks Microsoft for the current English (United States) ARM64 link
// and for the SHA256 it publishes for that ISO. The hash is optional: without
// it only the pinned hash is accepted, so a refreshed ISO fails verification
// instead of being trusted unchecked.
func (a *app) autoISO(ctx context.Context, client *winiso.Client) (image.ISOSource, error) {
	parent := ctx
	ctx, cancel := context.WithTimeout(ctx, autoISOTimeout)
	defer cancel()
	link, err := client.Link(ctx)
	if err != nil {
		return image.ISOSource{}, err
	}
	src := image.ISOSource{URL: link.URL}
	hash, err := client.PublishedHash(ctx)
	if err != nil {
		if parent.Err() != nil {
			return image.ISOSource{}, parent.Err()
		}
		a.out.Hint("Microsoft's published hash is unavailable (%v); accepting only the pinned hash", err)
		return src, nil
	}
	src.SHA256 = hash
	a.out.Hint("got a fresh link from Microsoft for %q", link.FileName)
	return src, nil
}

// isoMissing explains how to supply the ISO non-interactively.
func isoMissing() error {
	return ui.Explain("no Windows ISO yet",
		"Microsoft only hands out per-session download links: "+config.WindowsISO.URL,
		brand.Name+" setup --iso-url <link>   (or --iso-file <path>)")
}

// promptISO shows the Microsoft link and reads a URL or a local path.
func (a *app) promptISO(in *os.File) (string, string, error) {
	fmt.Fprintf(a.out.Err, "%s Windows 11 ARM64 ISO needed\n", a.out.Mark())
	fmt.Fprintf(a.out.Err, "  1. Open %s\n", config.WindowsISO.URL)
	fmt.Fprintln(a.out.Err, "  2. Choose English (United States), then copy the download link (valid 24 h)")
	fmt.Fprint(a.out.Err, "  3. Paste the link, or the path of an ISO you already have: ")
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && line == "" {
		return "", "", usage(isoMissing())
	}
	url, file := classifyISOInput(line)
	if url == "" && file == "" {
		return "", "", usage(isoMissing())
	}
	return url, file, nil
}

// classifyISOInput tells a download URL from a file path.
func classifyISOInput(input string) (url, file string) {
	input = strings.Trim(strings.TrimSpace(input), `"'`)
	switch {
	case input == "":
		return "", ""
	case strings.HasPrefix(input, "http://"), strings.HasPrefix(input, "https://"):
		return input, ""
	}
	return "", expandHome(input)
}

// expandHome turns a leading ~/ into the home directory.
func expandHome(path string) string {
	if !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[2:])
}

// interactive reports whether stdin is a terminal. /dev/null is a character
// device but not a terminal, and agents often run commands with it.
func interactive() bool {
	return term.IsTerminal(os.Stdin.Fd())
}

// blockingChecks are the failed checks setup refuses on. With
// <PREFIX>FORCE=1 a short disk is let through: the build has its own
// guard that stops before the volume fills (image.ErrDiskLow).
func blockingChecks(checks []image.Check) []image.Check {
	failed := failedChecks(checks)
	if config.Env("FORCE") != "1" {
		return failed
	}
	kept := failed[:0]
	for _, check := range failed {
		if check.Name != "Free disk" {
			kept = append(kept, check)
		}
	}
	return kept
}

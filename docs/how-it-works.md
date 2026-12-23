# How it works

## Where the time goes

1. **Restore, don't boot.** `setup` cold-boots Windows once, waits until it
   goes idle, and saves the *running* machine (RAM + devices) with QEMU's
   `migrate` to a file. Every `up` starts QEMU with `-incoming` from that
   file on a thin copy-on-write overlay. The guest is already logged in,
   sshd is listening, the desktop agent is running. This works under HVF on
   QEMU 11.1+, which added HVF vGIC support.
2. **cmd as sshd's DefaultShell.** Every SSH command runs through it.
   PowerShell costs ~1.7 s to start in the guest and cmd ~0.1 s: per `exec`,
   cmd went 6.9 s → 0.2 s, Git Bash 9.4 s → 0.2 s and WSL 20.9 s → 0.3 s.
3. **One SSH connection, one call per exec.** A multiplexed master skips
   Windows sshd's 2-4 s handshake. The command travels base64 on the cmd line,
   `certutil` decodes it into a script file, and the shell runs that file.
   It's never re-quoted by any layer.
4. **Clock sync in cmd.** The restored clock is frozen at snapshot time;
   `date`/`time` set it from the host in ~0.1 s.

Measured with the machine already running, `exec` takes 0.3 to 0.5 s in cmd, Git Bash, and WSL, and 1.5 to 2.2 s in PowerShell. `status` takes 29 ms. A cold boot to SSH takes 17.6 s, which happens only during `setup`.

## How it cleans up

A detached supervisor owns QEMU and kills it if the supervisor dies. Every command has a hard deadline. An idle watchdog stops the VM after 10 minutes with no SSH session or activity, and no VM runs longer than 4 hours. `down` prints any leftover QEMU process and exits with code 1. While the VM is in use, microwave keeps the Mac awake with `caffeinate -i`, because a sleeping Mac freezes the guest.

## How shared folders work

The VM is restored from a saved running state, so `up` can't add new virtual hardware such as virtio-fs or virtio-9p, and Windows has no built-in driver for either. Instead, the supervisor serves the folder over WebDAV on `127.0.0.1` behind a random path for each run. `up` maps it in Windows with `net use`, through Windows' own WebDAV client. This adds nothing to the image and doesn't slow the restore.

[Share folders](commands.md#share-folders) covers the commands and limits.

## Why Go

We weighed Go, Rust and TypeScript-on-Bun ([research](FINDINGS.md#language-go)).
Bun would have reused the original Node engine verbatim. We picked Go
anyway, for four reasons:

- A ~19 MB static binary with ~10 ms startup, against 55-110 MB and
  80-500 ms for compiled JS. The supervisor stays resident for the VM's
  whole life.
- Charm v2 (Bubble Tea, Lip Gloss) is the best terminal UI stack there is.
- Processes, signals, sockets and atomic file operations are first-class.
- `go install` is the whole install story.

The engine's value was in its lessons, not its syntax. We ported every one,
with its comment, and re-verified on a real VM.

## Source layout

```
cmd/microwave         entry point
internal/config    paths, sizes, ports, pinned downloads, host checks
internal/qemu      the QEMU command line
internal/qmp       QMP client: keys, clicks, screendumps, migration
internal/sshx      dedicated-key SSH transport
internal/vm        up/down/status, the supervisor, leases
internal/lock      shared-VM leases and the mutex
internal/shell     one-call exec in five shells
internal/desktop   real terminal windows, clipboard, screenshots
internal/image     doctor, downloads, unattended build, warm state
internal/guest     autounattend.xml and the guest PowerShell scripts
internal/ui        styles, steps, receipts, the setup TUI, JSON
internal/mcp       the MCP server
docs/              findings, pitch, architecture
```

[ARCHITECTURE.md](ARCHITECTURE.md) describes the contract between the packages, and [FINDINGS.md](FINDINGS.md) records the research behind them.

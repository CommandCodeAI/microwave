<div align="center">

<a href="https://cdn.jsdelivr.net/gh/CommandCodeAI/microwave@main/docs/media/launch.mp4"><img src="docs/media/poster.webp" width="100%" alt="microwave: real Windows for your agents. Reheated in seconds, gone when they're done. npm install -g microwave-cli"></a>

[![npm](https://img.shields.io/npm/v/microwave-cli?style=flat-square&color=4CC2FF&labelColor=111111)](https://www.npmjs.com/package/microwave-cli)
[![Apple Silicon, macOS 15+](https://img.shields.io/badge/Apple_Silicon-macOS_15%2B-4CC2FF?style=flat-square&labelColor=111111)](#install)
[![MCP server included](https://img.shields.io/badge/MCP-included-4CC2FF?style=flat-square&labelColor=111111)](#for-agents)
[![MIT license](https://img.shields.io/badge/license-MIT-4CC2FF?style=flat-square&labelColor=111111)](LICENSE)

A real Windows 11 machine on your Mac, ready in about 2 seconds, because it doesn't boot: it *reheats*. Your agent runs commands in five shells, drives a real desktop, and throws the whole machine away when it's done. Local, free, and it works offline.

**[▶ Watch the launch video](https://cdn.jsdelivr.net/gh/CommandCodeAI/microwave@main/docs/media/launch.mp4)** (46 s) · [Install](#install) · [For agents](#for-agents) · [How fast](#how-fast) · [Questions](#questions)

<table>
<tr>
<td align="center" valign="top" width="200"><h3>1.7 s</h3>to&nbsp;a&nbsp;live&nbsp;Windows&nbsp;11</td>
<td align="center" valign="top" width="200"><h3>5 shells</h3>cmd&nbsp;to&nbsp;WSL</td>
<td align="center" valign="top" width="200"><h3>8 agents</h3>one&nbsp;VM,&nbsp;2.75&nbsp;s</td>
<td align="center" valign="top" width="200"><h3>0.14 s</h3>to&nbsp;throw&nbsp;it&nbsp;away</td>
</tr>
</table>

</div>

<img src="docs/media/up.webp" width="100%" alt="Running microwave up: Windows 11 comes out of a pixel microwave in 2 seconds, then an agent opens a terminal, types, reads the clipboard and clicks the Start menu">

```console
$ microwave up
  ✓ prepare              122ms   throwaway overlay
  ✓ restore              1.3s    warm state loaded
  ✓ ssh                  334ms   ssh ready, shared connection
  ✓ clock                278ms   synced
⊞ Windows ready in 2.0s
  ssh  127.0.0.1:42122  user agent
  mcp  microwave mcp

  next: microwave exec -- ver

$ microwave exec --shell gitbash -- 'uname -s; echo "it works"'
MINGW64_NT-10.0-26300-ARM64
it works
```

## Catch the bugs your Mac can't show you

<img src="docs/media/bug.webp" width="100%" alt="An app saves the photo Trip 10:30.png on a Mac. On Windows it says saved, but the file is empty. An agent finds the colon in the name, swaps it for a dash, and the photo saves">

An app saves a photo as `Trip 10:30.png`. On your Mac it works. On Windows the save reports success and exits 0, but what's on disk is an empty file named `Trip 10`, because Windows doesn't allow `:` in file names. No error, no crash. An agent with a real Windows machine finds it, fixes it and checks the fix. (The animation is illustrated; we ran the bug and the fix on the VM.)

## Install

You need an Apple Silicon Mac on macOS 15+ and QEMU 11.1 or newer (`brew install qemu`). The first build takes about 40 GB of free disk; 16 GB of RAM is recommended.

```bash
npm install -g microwave-cli
```

Or with [Go](https://go.dev/dl/): `go install github.com/vipulgupta2048/microwave/cmd/microwave@latest`.

```bash
microwave doctor
```

```bash
microwave setup
```

`setup` runs once. It downloads Windows 11 from Microsoft and builds the image unattended, with live progress: 30 to 35 minutes plus the 8.5 GB download.

<details>
<summary><b>What setup does, and where files go</b></summary>

- **Windows ISO:** `setup` fetches a fresh Windows 11 ARM64 (English, United States) link from Microsoft's own download service and verifies the ISO against the pinned sha256 or the one Microsoft publishes on [its download page](https://www.microsoft.com/software-download/windows11arm64). If the lookup fails, it says why and asks for a link from that page. You can also pass `--iso-url` or `--iso-file` yourself; `--iso-file` is APFS-cloned in.
- **One folder:** everything Windows on this Mac lives in `~/.cache/windows/` (`$WINDOWS_HOME` moves it): the VM in `microwave/`, and the ISO and every installer in `downloads/`, shared with any other Windows tool. Nothing outside it is read or written.

</details>

## What your agent gets

<table>
<tr>
<td align="center" valign="top" width="33%"><h3>Every Windows shell</h3>cmd, PowerShell, pwsh, Git Bash and WSL, each one call away, with the guest's real exit code. Node 22 is in the image, on Windows and in WSL.<br><br><code>microwave exec --shell wsl</code></td>
<td align="center" valign="top" width="33%"><h3>A real desktop</h3>Open Windows Terminal, type, click, read the clipboard, take screenshots, or find a button by its name.<br><br><code>microwave term open</code></td>
<td align="center" valign="top" width="33%"><h3>A clean slate, every time</h3>Every <code>up</code> is a fresh copy of the same machine. <code>down</code> deletes it in about 0.14 s.<br><br><code>microwave down</code></td>
</tr>
</table>

## Commands

| Command | What it does |
| --- | --- |
| `microwave up` · `down` · `status` | Start, throw away, or inspect the VM. Other commands start it on demand. |
| `microwave exec -- ver` | Run a command in cmd, the default shell |
| `microwave exec --shell pwsh -- '$PSVersionTable'` | Pick the shell: `cmd`, `powershell`, `pwsh`, `gitbash`, `wsl` |
| `microwave exec --shell wsl --cwd C:/box/work -- 'ls -la'` | Run in a working directory |
| `microwave cp ./app.zip win:C:/box/work/` | Copy from the Mac into Windows |
| `microwave cp -r win:C:/box/work/out ./out` | Copy from Windows back to the Mac |
| `microwave up --share ./project` | Opt-in shared folder, appears as `Z:` in Windows (`--share-ro` for read-only) |
| `microwave shell --shell gitbash` | An interactive shell |
| `microwave lease --mode desktop --purpose 'ui test'` | Hold the VM for a whole job, until stdin closes |
| `microwave vnc` | Watch the desktop in Screen Sharing |
| `microwave agents` · `agents add` · `agents remove` | Connect microwave to the coding agents on this Mac |

<details>
<summary><b>Drive the desktop</b>: terminal windows, mouse, clipboard, screenshots, reading the screen</summary>

| Command | What it does |
| --- | --- |
| `microwave term open --host wt --shell powershell -- 'Get-Date'` | Open a real Windows Terminal window |
| `microwave term type 'echo hi'` · `term key enter` | Type into it, press keys |
| `microwave term click 400 300` · `term move` · `term scroll` · `term drag` | The mouse, in pixels of the 800x600 screenshot; `--button right`, `--double` |
| `microwave term clipboard` | Read the desktop clipboard as text (`clipboard set 'text'` writes it) |
| `microwave term ui tree` · `ui find Settings --role button` | The screen as elements: roles, names, states, boxes |
| `microwave term ui click Settings` · `ui wait 'Save as'` | Click by name, or wait for something to appear (`--gone`: disappear) |
| `microwave term ui ocr` · `ui click --ocr Yes` | Read or click on-screen text with Windows' own OCR |
| `microwave term shot -o term.png` · `screenshot -o screen.png` | Screenshot the terminal, or the whole screen |

</details>

`exec` streams output and exits with the guest command's exit code. Every command takes `--json` and then prints exactly one JSON object on stdout.

Exit codes: `0` ok · `1` failed (or the guest's own code for `exec`) · `2` setup or usage problem, with the fix in the message · `124` hard deadline hit (VM torn down if this command started it) · `130` interrupted.

## For agents

**One command.** `microwave agents add` adds the MCP server to every coding
agent it finds on this Mac, and installs the skill where the agent has a skills
folder. `microwave agents` shows what it found and what is connected;
`--dry-run` prints the exact change first; `microwave agents remove` undoes it.
Existing config is kept, and a `.bak` copy is made before the first edit. A file
that changes while microwave edits it is left alone (run the command again), so
quit an agent that rewrites its own config while running, such as Claude Code,
before `agents add`.

Works with Claude Code, Codex, Cursor, VS Code Copilot, Gemini CLI, Antigravity, Zed, Kiro, Command Code and Devin CLI.

<details>
<summary><b>Which files it edits for each agent</b></summary>

| Agent | MCP config | Skill folder |
| --- | --- | --- |
| Claude Code (`claude`) | `~/.claude.json` | `~/.claude/skills` |
| Codex (`codex`) | `~/.codex/config.toml` | `~/.agents/skills` |
| Cursor (`cursor`) | `~/.cursor/mcp.json` | `~/.cursor/skills` |
| VS Code, Copilot (`vscode`) | `~/.copilot/mcp-config.json` | `~/.copilot/skills` |
| Gemini CLI (`gemini`) | `~/.gemini/settings.json` | `~/.gemini/skills` |
| Antigravity (`antigravity`) | `~/.gemini/config/mcp_config.json` | `~/.gemini/config/skills` |
| Zed (`zed`) | `~/.config/zed/settings.json` | `~/.agents/skills` |
| Kiro (`kiro`) | `~/.kiro/settings/mcp.json` | `~/.kiro/skills` |
| Command Code (`commandcode`) | `~/.commandcode/mcp.json` | `~/.commandcode/skills` |
| Devin CLI (`devin`) | `~/.config/devin/mcp_config.json` | `~/.config/devin/skills` |

</details>

**MCP, by hand.** Any other agent: add a stdio server named `microwave` that
runs `microwave mcp`, e.g. `{ "mcpServers": { "microwave": { "command": "/path/to/microwave", "args": ["mcp"] } } }`.

Tools: `windows_up`, `windows_down`, `windows_status`, `windows_exec`, `windows_copy_in`, `windows_copy_out`, `windows_screenshot` (returns the image), `windows_terminal_open`, `windows_type`, `windows_key`, `windows_click`, `windows_move`, `windows_scroll`, `windows_drag`, `windows_clipboard`, `windows_clipboard_set`, `windows_terminal_close`, `windows_ui_tree`, `windows_ui_find`, `windows_ui_click`, `windows_ui_wait`, `windows_ocr`.

**Read the screen as elements, not pixels.** `term ui` (and the
`windows_ui_*` tools) walk the UI Automation tree in the logged-in session:
every element has a role, name, automation id, value, state, the actions a
click can use and its box in screenshot pixels, so it can be clicked
directly. `ui click` uses the element's own pattern (invoke, toggle, select,
expand) when it has one, which works even when the element is covered, and
the real mouse otherwise. A `ref` from `tree` or `find` clicks exactly that
element without searching again. For apps with no accessibility tree, `--ocr`
reads the screenshot itself (the QMP screendump) with Windows' own OCR and
clicks the text with the real mouse. UAC prompts run on the secure desktop,
which UI Automation in the user session cannot reach; OCR plus a QMP click
does not depend on that session.

**Skill, by hand.** `microwave skill` prints a standard `SKILL.md` that teaches any agent when and how to use it. Save it as `microwave/SKILL.md` in your agent's skills folder, or append it to your project's `AGENTS.md`.

**Many agents, one VM.** Agents share the VM through file leases in the VM's folder (`~/.cache/windows/microwave`). Text work (`exec`, `cp`) runs in parallel. Desktop work (`term`) is one agent at a time, and the rest wait their turn. Admin work (`setup`, `bench`, `reset`) runs alone. `down` refuses while someone is mid-call (`--force` overrides). A job that makes many calls (a test run) holds one `microwave lease` for its whole life; its own calls, made with `MICROWAVE_LEASE` set to that lease, are covered by it instead of queueing behind it.

## How fast

Measured on a 16 GB M-series Mac in Low Power Mode (macOS 26, QEMU 11.1.3).

| | |
|---|---|
| `microwave up` (restore → SSH → clock) | **median 1.7 s**, p95 1.9 s (bench, 10 rounds) |
| full round: `up` → `exec` → `down` | **median 2.1 s**, p95 2.3 s, 10/10 passed, 0 QEMU left |
| `exec`, VM up | ~0.3-0.5 s (cmd, Git Bash, WSL); ~1.5-2.2 s (PowerShell, its own startup) |
| `down` | ~0.14 s |
| 8 agents in parallel, 5 shells, one VM | 2.75 s for all |
| `microwave setup`, from the ISO | 30 min (install 24 m 51 s, warm state 5 m 05 s); cold boot to SSH 17.6 s |
| image on disk | ~12 GB base + ~6 GB warm overlay + 2.6 GB saved state |
| `status` | 29 ms · binary 19 MB, no runtime |

The bench re-reads the 2.6 GB saved state from the macOS file cache. The
first `up` after a Mac reboot reads it from disk, so it's slower.

## Questions

**How is it ready in 2 seconds?**
It never boots. `setup` boots Windows once, waits until it goes idle, and saves the running machine to a file. Every `up` restores that file onto a throwaway copy-on-write disk, so Windows is already logged in with SSH listening. The details are under "How it's fast" below.

**Is it safe to let an agent loose in it?**
The guest has no bridge to your network, no clipboard bridge and none of your credentials, and it sees none of your folders unless you pass `--share`. The only way in is SSH on 127.0.0.1 with a key made for this install, and `up --offline` cuts the guest's outbound traffic entirely. Nothing from the guest runs on your Mac.

**What if an agent crashes and leaves it running?**
A supervisor owns QEMU and kills it if the supervisor dies. Every command has a hard deadline, and an idle watchdog stops the VM after 10 minutes with no SSH session or activity, with a 4 hour lifetime cap. `down` prints any leftover QEMU and exits 1.

**Can several agents use it at once?**
Yes. Eight agents across five shells finish on one VM in 2.75 s. Shell and file work runs in parallel; desktop work takes turns.

**Which Windows is it?**
Windows 11 ARM64, built from Microsoft's ISO. WSL is WSL1, because guests under Apple's hypervisor get no nested virtualization. Windows Update, toasts, widgets and Edge's background processes are off so nothing steals focus or CPU. Defender stays on, excluding only `C:\box`.

**Does it work on Intel Macs, Linux or Windows hosts?**
No. It is early and Apple Silicon only. The speed trick is specific to Apple's hypervisor (HVF); a Linux/KVM host is a plausible later target, but it isn't built.

<details>
<summary><b>Shared folders</b></summary>

Off by default. Opt in at start with `--share <folder>[:<drive or folder>]`
(`--share-ro` for a folder Windows can only read). Both repeat.

```bash
microwave up --share ./project                  # Z: in Windows (next free letter, Z down)
microwave up --share ./src:Y: --share-ro ~/docs # Y: read-write, Z: read-only
microwave up --share './project:C:\work\project'  # a folder in the guest that links to it
```

Files are live both ways: create one on the Mac and open it from `cmd`
or PowerShell; write one in Windows and it is on the Mac.
Shares only exist for the VM that `up --share` started, `status` lists
them, and `down` (or the idle stop) removes them. They apply to a fresh
start: an already-running VM is left as it is. `--offline` cannot be
combined with `--share`. The MCP `windows_up` tool takes the same thing as
`share` and `shareReadOnly` (Mac folders there must be absolute paths).

How: the VM is restored from a saved running state, so new virtual hardware
(virtio-fs, virtio-9p) cannot be added at `up`, and Windows has no inbox
driver for them anyway. Instead the detached supervisor serves the folder
over WebDAV on `127.0.0.1` behind a random per-run path, and `up` maps it
in the guest with `net use` through Windows' own WebDAV client. Nothing is
added to the image and the restore is untouched. Limits: Windows'
WebDAV client caches directory listings for a short while, so a file made
on the Mac can take a moment to show up in an already-open folder; it is
slower than a local disk, and symlinks are not followed outside the shared
folder. The shared folder is not a place for secrets you would not hand to
the guest: the guest can read and (unless read-only) change everything in it.

**Drag and drop.** Not supported: microwave has no desktop window of its
own, the guest is shown through Screen Sharing (VNC), which carries no file
drag. Put the files in a shared folder, or use `microwave cp`.

</details>

<details>
<summary><b>How it's fast</b> (for the curious)</summary>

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

</details>

<details>
<summary><b>Security model</b></summary>

- **Network:** QEMU user-mode networking only, no bridge. The only inbound
  path is SSH forwarded on **127.0.0.1**. `up --offline` cuts guest
  outbound traffic entirely.
- **SSH:** a dedicated ed25519 key per install, generated into the cache
  dir (0700). The guest's sshd is key-only. Your `~/.ssh` keys, agent and
  config are never used: every call passes `-F /dev/null`,
  `IdentitiesOnly`, `IdentityAgent=none`, `ForwardAgent=no`, and pins the
  guest host key in its own known_hosts.
- **VNC:** off by default. With `--vnc` it listens on 127.0.0.1 only, with a
  random password set over QMP (never in argv), stored 0600.
- **No host credentials in the guest,** no clipboard bridge. Nothing from
  the guest is executed on the host.
- **Shared folders:** off unless you pass `--share` / `--share-ro`. Then
  one folder per flag, served on 127.0.0.1 only (the guest reaches it
  through user-mode networking), behind a random path per run, and nothing
  outside the folder is reachable (symlinks and `..` cannot escape).
  `--share-ro` refuses every write at the server. The secret path is kept
  in a 0600 file and handed to the guest over stdin, never on a command
  line, and the guest copy is deleted after mapping. The server dies with
  the VM; nothing is left running or mapped after `down`. An agent using
  the MCP `windows_up` tool can choose which Mac folders to share, so only
  give it to agents you would trust with those folders.
- **Downloads:** official publishers only (Microsoft, GitHub releases of
  Git for Windows/PowerShell/WSL, Node.js, Canonical, Fedora virtio-win), each with
  a pinned sha256 checked before use. See `internal/config/config.go`.
- **Disposable:** base images are chmod 444 after the build; every `up`
  writes only to a throwaway overlay that `down` deletes.
- **No strays, ever:** a detached supervisor owns QEMU and kills it if it
  dies. Every command has a hard deadline. An idle watchdog stops the VM
  after 10 min with no SSH session or activity, with a 4 h lifetime cap.
  `down` prints any leftover QEMU and exits 1. While in use, the Mac is
  kept awake (`caffeinate -i`), since a sleeping Mac freezes the guest.

</details>

<details>
<summary><b>Edge cases it handles</b></summary>

- **Low Power Mode:** timeouts scale ×3 automatically (restores took 80 s
  instead of ~10 s there).
- **Low host memory:** refuses to start while macOS reports memory pressure
  (Activity Monitor's graph is yellow or red) or below 15% free, instead of
  swapping the guest to disk and grinding the Mac to a halt.
  `MICROWAVE_FORCE=1` starts anyway.
- **Stale SSH mux master after a guest reboot:** dropped before reconnecting.
- **Windows' inbox `wsl.exe` stub:** the WSL MSI is installed. It's WSL1,
  because HVF guests get no nested virtualization.
- **Desktop agent task restart race:** the scheduled task is stopped, not
  just its process.
- **`wt.exe` and `cmd /k` quote mangling:** windows launch from a `.cmd`
  file.
- **Windows sshd that never sends EOF:** uploads end with a marker.
- **Long paths:** `LongPathsEnabled=1` in the image.
- **sftp drive paths:** `/C:/` is used, so directory copies don't merge.
- **The restored guest clock:** synced on every `up`.
- **Windows Update, toasts, Edge background, widgets:** off, so nothing
  steals focus or CPU during a run. Defender stays on, excluding only
  `C:\box`.

</details>

<details>
<summary><b>Why Go</b></summary>

We weighed Go, Rust and TypeScript-on-Bun ([research](docs/FINDINGS.md#language-go)).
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

</details>

<details>
<summary><b>Layout</b></summary>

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

</details>

## Roadmap

- GPU acceleration in the guest (Direct3D and OpenGL) and a sharper, larger screen.

## Uninstall

```bash
microwave down
```

```bash
rm -rf ~/.cache/windows/microwave   # only microwave's folder; ~/.cache/windows/downloads/ is shared with other Windows tools, so it stays
```

Upgrading from a build that used `~/.cache/microwave`: run `microwave down`
with the old build, then move it once (same volume, so instant):

```bash
mkdir -p ~/.cache/windows/downloads && mv ~/.cache/microwave/downloads/* ~/.cache/windows/downloads/ && mv ~/.cache/microwave ~/.cache/windows/microwave
```

## License

[MIT](LICENSE)

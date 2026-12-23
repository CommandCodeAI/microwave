<div align="center">

<a href="https://x.com/vipulgupta2048/status/2135364118521712772"><img src="docs/media/poster.webp" width="100%" alt="microwave: real Windows for your agents. Reheated in seconds, gone when they're done. npm install -g microwave-cli"></a>

[Watch the video](https://x.com/vipulgupta2048/status/2135364118521712772) · [Quickstart](#quickstart) · [Connect your agent](#connect-your-agent) · [Commands](docs/commands.md) · [Security](docs/security.md)

</div>

microwave gives your coding agent a real Windows 11 machine on your Apple Silicon Mac. It restores a saved, running copy of Windows in about 2 seconds, and deletes everything the agent changed when it stops.

<img src="docs/media/up.webp" width="100%" alt="Running microwave up starts Windows 11 in 2 seconds, then an agent opens a terminal, types, reads the clipboard, and clicks the Start menu">

## Quickstart

You need an Apple Silicon Mac with macOS 15 or later, 16 GB of RAM, and about 40 GB of free disk space for the first build.

1. Install microwave:

   ```bash
   npm install -g microwave-cli
   ```

   If you don't have npm, install microwave with [Go](https://go.dev/dl/):

   ```bash
   go install github.com/CommandCodeAI/microwave/cmd/microwave@latest
   ```

2. Build the Windows image:

   ```bash
   microwave setup
   ```

   You run `setup` once. It checks your Mac and offers to install QEMU, which runs the virtual machine, with [Homebrew](https://brew.sh). Then it downloads 8.5 GB from Microsoft and other official publishers, and installs Windows unattended in 30 to 35 minutes. See [Setup and files](docs/setup.md) for what it downloads and where it goes.

3. Start Windows and run a command:

   ```bash
   microwave up
   microwave exec -- ver
   ```

   `exec` prints the Windows version. When you're done, `microwave down` deletes the machine.

## Connect your agent

```bash
microwave agents add
```

This adds microwave's MCP server to the coding agents it finds on your Mac, and installs a skill that teaches them when to use it. Add `--dry-run` to see the changes first, or run `microwave agents remove` to undo them.

It supports Command Code, Antigravity, Claude Code, Codex, Cursor, Devin CLI, Gemini CLI, Kiro, VS Code Copilot, and Zed. [Agents and MCP](docs/agents.md) lists the files it edits, the 22 MCP tools, and the configuration for any other agent.

## Find bugs that only happen on Windows

<img src="docs/media/bug.webp" width="100%" alt="An app saves the photo Trip 10:30.png on a Mac. On Windows it reports success, but the file is empty. An agent finds the colon in the name, replaces it with a dash, and the photo saves">

An app saves a photo as `Trip 10:30.png`. On a Mac, it works. On Windows, the save also reports success, but it leaves an empty file named `Trip 10`, because Windows doesn't allow `:` in file names. With a Windows machine to test on, an agent can see the empty file, fix the name, and check the result. The animation is an illustration of a bug and fix that we ran in microwave.

## What you can run

| Task | Command |
| --- | --- |
| Run a command in cmd | `microwave exec -- dir` |
| Use another shell: `powershell`, `pwsh`, `gitbash`, or `wsl` | `microwave exec --shell wsl -- 'uname -a'` |
| Copy files in or out | `microwave cp ./app.zip win:C:/box/work/` |
| Share a folder with Windows | `microwave up --share ./project` |
| Open a terminal on the Windows desktop | `microwave term open` |
| Click a button by its name | `microwave term ui click Settings` |
| Take a screenshot | `microwave screenshot -o screen.png` |
| Watch the desktop | `microwave vnc` |

`exec` returns the exit code of the Windows command, and every command accepts `--json`. See the [command reference](docs/commands.md) for the rest.

## Performance

| Operation | Time |
| --- | --- |
| Start Windows (`up`) | 1.7 s median, 1.9 s p95 |
| Start, run one command, and stop | 2.1 s median, 2.3 s p95 |
| Stop and delete (`down`) | 0.14 s |
| Eight agents running commands at once on one machine | 2.75 s for all eight |

Measured over 10 rounds on a 16 GB M-series Mac in Low Power Mode, with macOS 26 and QEMU 11.1.3. The first start after you reboot your Mac is slower, because the saved state has to be read from disk. [How it works](docs/how-it-works.md) explains where the time goes.

## How it compares

| Tool | Runs on | Getting a clean Windows | MCP server | Price |
| --- | --- | --- | --- | --- |
| **microwave** | Your Mac | Every `up`, 1.7 s median | Built in | Free, MIT |
| [agentpc](https://github.com/pawanpaudel93/agentpc) | Your Mac or Linux | Every `create` or `reset`, about 4 s | Built in | Free, MIT |
| [VMPal](https://vmpal.com) | Your Mac | Snapshot, or a fresh clone per command | Built in | Free for individuals, paid for teams |
| [Parallels Desktop Pro](https://www.parallels.com/products/desktop/) | Your Mac | Snapshot | Official, keyboard only for now | Paid |
| [UTM](https://mac.getutm.app) | Your Mac | Snapshot, or disposable mode | Community only | Free, Apache 2.0 |
| [VMware Fusion](https://www.vmware.com/products/desktop-hypervisor/workstation-and-fusion) | Your Mac | Snapshot | Community only | Free, closed source |
| [Daytona](https://www.daytona.io) | Its cloud | New sandbox, "in seconds" | Official | Pay by the hour |

microwave comes with cmd, PowerShell 5 and 7, Git Bash, and WSL ready for your agent. We didn't find another tool here that documents all five. The others do more in other areas: most have GPU acceleration, and all of them let you save your own checkpoints and run several machines at once.

Checked against each tool's documentation on December 24, 2026. Times other than microwave's are the vendor's own. See the [full comparison](docs/comparison.md) for sources and which one to choose.

## Security

- Windows has none of your credentials and can't read your clipboard. It sees only the folders you pass to `--share`.
- Other machines can't connect to it. SSH listens on `127.0.0.1` and uses a key made for this install.
- By default, Windows can reach the internet, your local network, and services listening on your Mac. Use `microwave up --offline` to block all of these.

Read the [security model](docs/security.md) before you give an agent shared folders.

## Limitations

- microwave runs only on Apple Silicon Macs, and only Windows 11 for ARM64.
- WSL is version 1, because Apple's hypervisor doesn't give the guest nested virtualization.
- Windows has no GPU acceleration, and its screen is 800x600. Both are on the roadmap.
- You can't drag files into the Windows screen. Use `microwave cp` or a shared folder.

## Uninstall

This deletes your Windows image. Run `setup` again if you want it back.

```bash
microwave agents remove
microwave down
rm -rf ~/.cache/windows/microwave
npm uninstall -g microwave-cli
```

The downloaded installers stay in `~/.cache/windows/downloads`, because other Windows tools can share that folder. Delete it if you don't need them.

## License

All the code is [MIT licensed](LICENSE). Built by [Vipul Gupta](https://github.com/vipulgupta2048) with [Command Code](https://commandcode.ai).

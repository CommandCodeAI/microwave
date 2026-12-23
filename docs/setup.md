# Setup and files

## What setup does

`microwave setup` runs once. It checks your Mac, installs QEMU if you agree, downloads Windows and the tools that go in the image, installs Windows unattended, and saves the running machine. If a download is interrupted, run it again and it resumes.

If QEMU 11.1 or later is missing, `setup` asks before it installs or upgrades it with Homebrew. Pass `--yes` to skip the question, which you need when `setup` runs without a terminal. If you don't have Homebrew, install it from [brew.sh](https://brew.sh) first. To check your Mac without changing anything, run `microwave doctor`.

It gets a Windows 11 ARM64 (English, United States) link from Microsoft's download service, then verifies the ISO against the pinned SHA-256 or the one on [Microsoft's download page](https://www.microsoft.com/software-download/windows11arm64). If it can't get a link, it says why and asks you for one from that page. You can also pass `--iso-url` or `--iso-file`.

The image includes PowerShell 7, Git Bash, WSL, and Node 22, on Windows and in WSL. Windows Update, toasts, widgets, and Edge's background processes are off, so they don't take focus or CPU. Defender stays on and excludes only `C:\box`.

## Where files go

| Path | Contents |
| --- | --- |
| `~/.cache/windows/microwave` | The Windows image, saved state, SSH key, and logs |
| `~/.cache/windows/downloads` | The ISO and installers, shared with other Windows tools |

Set `WINDOWS_HOME` to use another folder. The image takes about 12 GB, plus a 6 GB overlay and 2.6 GB of saved state.

## Upgrade from `~/.cache/microwave`

Early builds kept everything in `~/.cache/microwave`. Run `microwave down` with the old build, then move the folder once:

```bash
mkdir -p ~/.cache/windows/downloads && mv ~/.cache/microwave/downloads/* ~/.cache/windows/downloads/ && mv ~/.cache/microwave ~/.cache/windows/microwave
```

## Host and Windows problems it handles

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

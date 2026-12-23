# Security model

microwave protects your Mac from what runs inside Windows, and it keeps your credentials out of Windows. It doesn't protect you from an agent that you give access to sensitive folders or services.

## Network

Windows uses QEMU's user-mode networking, with no bridge to your network. The only way in is SSH, forwarded on `127.0.0.1`.

By default, Windows can make outbound connections. It can reach the internet, your local network, and services that listen on your Mac's `localhost`. `microwave up --offline` blocks all outbound traffic and can't be combined with `--share`.

## SSH keys

Each install has its own ed25519 key, stored in a folder that only you can read. Windows accepts only that key, and microwave pins the Windows host key in its own `known_hosts`.

microwave never uses your `~/.ssh` keys, SSH agent, or SSH configuration. Every call passes `-F /dev/null`, `IdentitiesOnly`, `IdentityAgent=none`, and `ForwardAgent=no`.

## Credentials, clipboard, and screen

Windows has none of your Mac's credentials and no access to its clipboard. microwave never runs anything from Windows on your Mac.

Screen Sharing (VNC) is off by default. With `--vnc`, it listens on `127.0.0.1` only and uses a random password, which is stored in a file that only you can read and never appears in a process's arguments.

## Shared folders

Windows sees no Mac folders unless you pass `--share` or `--share-ro`. Windows can read everything in a shared folder, and can change it unless you use `--share-ro`, so don't share a folder that holds secrets.

- Each flag shares one folder, served on `127.0.0.1` behind a random path for each run.
- Symbolic links and `..` can't escape the shared folder.
- The server refuses every write to a `--share-ro` folder.
- The secret path is stored in a file that only you can read, and is passed to Windows over stdin. The copy in Windows is deleted after the folder is mapped.
- The server stops with the VM. Nothing stays running or mapped after `down`.

An agent that uses the `windows_up` MCP tool can choose which Mac folders to share. Connect only agents that you would trust with those folders.

## Downloads

`setup` downloads only from official publishers: Microsoft, the GitHub releases of Git for Windows, PowerShell, and WSL, Node.js, Canonical, and Fedora for the virtio drivers. Each file is checked against a SHA-256 before it's used. The pinned values are in [`internal/config/config.go`](../internal/config/config.go). For the Windows ISO, `setup` also accepts the hash that Microsoft publishes.

## Disposal

The base image is read-only after the build. Each `up` writes only to a temporary overlay, which `down` deletes. If an agent crashes, the supervisor and the idle limit stop the VM. See [How it cleans up](how-it-works.md#how-it-cleans-up).

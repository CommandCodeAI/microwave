# microwave-cli

Real Windows for your agents. Reheated in seconds, gone when they're done.

A real Windows 11 machine on your Apple Silicon Mac, ready in about 2 seconds.
This package is the prebuilt `microwave` binary for macOS on Apple Silicon.
`microwave setup` offers to install QEMU, which runs the VM, with Homebrew.

```bash
npm install -g microwave-cli
microwave setup
```

The command is `microwave`. To run it without installing: `npx -y microwave-cli doctor`.

MCP config for your agent:

```json
{ "mcpServers": { "microwave": { "command": "npx", "args": ["-y", "--prefix", "/var/empty", "microwave-cli", "mcp"] } } }
```

Docs: https://github.com/CommandCodeAI/microwave

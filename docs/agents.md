# Agents and MCP

## Connect the agents on your Mac

`microwave agents add` adds the MCP server to every coding agent it finds, and installs the skill where the agent has a skills folder. `microwave agents` shows what it found and what is connected.

It keeps your existing configuration and saves a `.bak` copy before the first edit. If a file changes while microwave is editing it, microwave leaves the file alone. Some agents, such as Claude Code, rewrite their configuration while they run, so quit them before you run `agents add`.

| Agent | MCP configuration | Skill folder |
| --- | --- | --- |
| Command Code (`commandcode`) | `~/.commandcode/mcp.json` | `~/.commandcode/skills` |
| Claude Code (`claude`) | `~/.claude.json` | `~/.claude/skills` |
| Codex (`codex`) | `~/.codex/config.toml` | `~/.agents/skills` |
| Cursor (`cursor`) | `~/.cursor/mcp.json` | `~/.cursor/skills` |
| VS Code, Copilot (`vscode`) | `~/.copilot/mcp-config.json` | `~/.copilot/skills` |
| Gemini CLI (`gemini`) | `~/.gemini/settings.json` | `~/.gemini/skills` |
| Antigravity (`antigravity`) | `~/.gemini/config/mcp_config.json` | `~/.gemini/config/skills` |
| Zed (`zed`) | `~/.config/zed/settings.json` | `~/.agents/skills` |
| Kiro (`kiro`) | `~/.kiro/settings/mcp.json` | `~/.kiro/skills` |
| Devin CLI (`devin`) | `~/.config/devin/mcp_config.json` | `~/.config/devin/skills` |

## Connect another agent

Add a stdio MCP server that runs `microwave mcp`:

```json
{
  "mcpServers": {
    "microwave": { "command": "/path/to/microwave", "args": ["mcp"] }
  }
}
```

`microwave skill` prints a standard `SKILL.md` that teaches an agent when and how to use microwave. Save it as `microwave/SKILL.md` in the agent's skills folder, or append it to your project's `AGENTS.md`.

## MCP tools

| Area | Tools |
| --- | --- |
| Machine | `windows_up`, `windows_down`, `windows_status` |
| Commands and files | `windows_exec`, `windows_copy_in`, `windows_copy_out` |
| Terminal windows | `windows_terminal_open`, `windows_terminal_close` |
| Keyboard and mouse | `windows_type`, `windows_key`, `windows_click`, `windows_move`, `windows_scroll`, `windows_drag` |
| Clipboard | `windows_clipboard`, `windows_clipboard_set` |
| Screen | `windows_screenshot`, `windows_ocr`, `windows_ui_tree`, `windows_ui_find`, `windows_ui_click`, `windows_ui_wait` |

`windows_screenshot` returns the image. `windows_up` can share Mac folders through `share` and `shareReadOnly`, which take absolute paths.

## Share one machine between agents

Agents coordinate through lease files in `~/.cache/windows/microwave`:

- `exec` and `cp` run in parallel.
- `term` commands use the desktop, so one agent runs them at a time and the others wait.
- `setup`, `bench`, and `reset` run alone.
- `down` refuses to stop the machine while another agent is mid-call, unless you pass `--force`.

A job that makes many calls, such as a test run, can hold one `microwave lease` for its whole life. Set `MICROWAVE_LEASE` to that lease for the job's own calls, so they don't queue behind it.

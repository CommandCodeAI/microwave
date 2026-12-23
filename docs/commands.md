# Command reference

Every command starts Windows if it isn't running, except the ones that manage or inspect it. Run `microwave <command> --help` for all flags.

## Run and copy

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

`exec` streams output while the command runs.

## Drive the desktop

One agent at a time can use the desktop. Coordinates are pixels in the 800x600 screenshot.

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

### Read the screen as elements

`term ui` reads the Windows UI Automation tree. Each element has a role, name, value, state, the actions a click can use, and its box in screenshot pixels.

`ui click` uses the element's own action when it has one, such as invoke, toggle, select, or expand. That works even when another window covers the element. Otherwise, it moves the real mouse. To click an exact element from an earlier `tree` or `find`, pass its `ref`.

Some apps have no accessibility tree. For those, `--ocr` reads the screenshot with Windows' own OCR and clicks the text with the mouse. Use it for UAC prompts too, because they appear on a secure desktop that UI Automation can't reach.

## Share folders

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

Windows caches directory listings for a short time, so a file made on the Mac can take a moment to appear in an open folder. Shared folders are slower than the local disk, and symbolic links that point outside the folder aren't followed.

## JSON output and exit codes

With `--json`, a command prints exactly one JSON object on stdout.

| Exit code | Meaning |
| --- | --- |
| `0` | Success |
| `1` | Failed. `exec` returns the Windows command's own exit code instead. |
| `2` | A setup or usage problem. The message says how to fix it. |
| `124` | The command hit its hard deadline. If it started the VM, it also stopped it. |
| `130` | Interrupted |

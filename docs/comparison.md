# How microwave compares

These are the other ways to give a coding agent a Windows 11 machine from an Apple Silicon Mac. We checked each tool's own documentation on December 24, 2026. We didn't benchmark them side by side, so every speed except microwave's is the vendor's own claim.

| | microwave | agentpc | VMPal | Parallels Desktop Pro | UTM 5 | VMware Fusion |
| --- | --- | --- | --- | --- | --- | --- |
| Runs on | Your Mac | Your Mac or a Linux computer | Your Mac (macOS 26 or later) | Your Mac | Your Mac | Your Mac |
| Installs Windows for you | Yes | Yes | Yes | Yes | No, you supply the installer | Downloads it for you |
| Getting a clean Windows | Every `up`: 1.7 s median | Every `create` or `reset`: about 4 s | Roll back a snapshot "in seconds", or run a command in a fresh clone | Go back to a snapshot | Restore a snapshot, or use disposable mode | Go back to a snapshot |
| Save your own checkpoints | No | Yes | Yes | Yes | Yes | Yes |
| MCP server | Built in | Built in | Built in | Official, separate install | Community only | Community only |
| Mouse control for agents | Yes | Yes | Yes | Not yet, keyboard only | Through Shortcuts or AppleScript | Not built in |
| Shells set up for agents | cmd, PowerShell 5 and 7, Git Bash, WSL 1 | PowerShell | Runs any program you name | Runs commands in Windows | Runs any program you name | Runs any program you name |
| Several Windows machines at once | No, agents share one | Yes | Yes | Yes | Yes | Yes |
| GPU acceleration in Windows | No | No | Yes, DirectX 11 and 12 | Yes, up to DirectX 11 | Yes, DirectX 11 and 12 | Yes, DirectX 11 |
| Other systems | No | macOS, Ubuntu, Arch | macOS, Ubuntu, Fedora | macOS, Linux | macOS, Linux, and more | Linux |
| Price | Free | Free | Free for individuals. Teams pay $99 per device once, or $6 per device a month | Paid license | Free, or paid on the Mac App Store | Free, without support |
| License | MIT | MIT | Closed source | Closed source. Its MCP server is MIT | Apache 2.0 | Closed source |

Daytona is the one hosted option here. It runs Windows in its cloud, starts a new machine "in seconds", has an official MCP server, and saves checkpoints. Windows costs $0.0858 per vCPU an hour, plus memory and storage, and needs [a Tier 3 account](https://www.daytona.io/docs/en/windows-sandboxes.md).

## Which one to choose

- **microwave**: you test command-line tools and apps on Windows, and want each run to start from the same clean machine. All five shells are ready, and up to eight agents have shared one machine in our tests.
- **[agentpc](https://github.com/pawanpaudel93/agentpc)**: you want the closest open-source alternative, with a separate machine for each agent, checkpoints you can save at any point, or Linux and macOS guests. Its docs ask for 8 GB of memory for each Windows machine. microwave's uses 2.5 GB.
- **[VMPal](https://vmpal.com)**: you want a polished Mac app, GPU acceleration, or a Windows machine you keep and also use yourself.
- **[Parallels Desktop Pro](https://www.parallels.com/products/desktop/)**: you want a Windows machine for daily work, with commercial support.
- **[UTM](https://mac.getutm.app)** or **[VMware Fusion](https://www.vmware.com/products/desktop-hypervisor/workstation-and-fusion)**: you want a free, general-purpose virtual machine app and don't mind installing Windows and connecting your agent yourself.
- **[Daytona](https://www.daytona.io)**: you want many Windows machines at once, or don't want to run them on your Mac.

## Not in the table

- **Windows Sandbox** starts a clean Windows in seconds, but [it needs a Windows computer](https://learn.microsoft.com/en-us/windows/security/application-security/application-isolation/windows-sandbox/).
- **dockur/windows** runs Windows in Docker. Its README says [Docker Desktop on a Mac isn't supported](https://github.com/dockur/windows), because it has no KVM.
- **Cua** can run Windows in local machines, but its docs list [snapshots as not implemented](https://cua.ai/docs/reference/sandbox-sdk/runtime-support), so there's no saved Windows to go back to.
- **Lima** has [experimental Windows guests](https://lima-vm.io/docs/usage/guests/windows/), and says Windows 11 sometimes fails to start.

## Sources

- **microwave**: the [README](../README.md#why-microwave) has the measurements.
- **agentpc**: [README](https://github.com/pawanpaudel93/agentpc)
- **VMPal**: [features](https://vmpal.com), [pricing](https://vmpal.com/pricing), [commands](https://vmpal.com/docs/command-line/commands)
- **Parallels Desktop**: [features](https://www.parallels.com/products/desktop/), [editions](https://www.parallels.com/products/desktop/buy/), [MCP guide](https://www.parallels.com/blogs/parallels-desktop-virtual-machine-mcp/), [MCP server](https://github.com/Parallels/pdfm-mcp)
- **UTM**: [features](https://mac.getutm.app), [snapshots](https://docs.getutm.app/advanced/snapshots/), [disposable mode](https://docs.getutm.app/advanced/disposable/), [Windows 11 guide](https://docs.getutm.app/guides/windows/), [command line](https://docs.getutm.app/scripting/scripting/)
- **VMware Fusion**: [license](https://knowledge.broadcom.com/external/article/368667/download-and-license-vmware-desktop-hypervisor.html), [Windows 11 on Apple silicon](https://knowledge.broadcom.com/external/article/315609)
- **Daytona**: [Windows sandboxes](https://www.daytona.io/docs/en/windows-sandboxes.md), [snapshots](https://www.daytona.io/docs/en/snapshots.md), [computer use](https://www.daytona.io/docs/en/computer-use.md), [pricing](https://www.daytona.io/pricing)

Something out of date? [Open an issue](https://github.com/CommandCodeAI/microwave/issues).

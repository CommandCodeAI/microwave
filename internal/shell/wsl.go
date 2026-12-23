package shell

import (
	"context"
	"fmt"
	"time"

	"github.com/CommandCodeAI/microwave/internal/brand"
	"github.com/CommandCodeAI/microwave/internal/config"
	"github.com/CommandCodeAI/microwave/internal/sshx"
)

// wslHoldWait is how many seconds a WSL call waits for the hold process
// before it goes ahead without it.
const wslHoldWait = 15

// wslHoldLine is a cmd line that keeps the distro running. WSL shuts a
// distro down when its last process exits. A command that arrives during
// that shutdown fails with Wsl/Service/0xd0000225, and enough of them at
// once crash Windows, so the first WSL call in a VM leaves one sleeping
// process behind and every call waits until it runs.
//
// It is a scheduled task because sshd kills what a session started when
// the session ends. mkdir succeeds for one caller only, so parallel first
// calls start one task. The line ends in success whatever happened.
func wslHoldLine() string {
	dir := brand.GuestDir + `\wsl-hold`
	ready := dir + `\ready`
	task := fmt.Sprintf(`conhost.exe --headless wsl.exe -d %s -u root -- sh -c 'touch %s/wsl-hold/ready; exec sleep infinity'`,
		config.WSLDistro, brand.GuestWSLDir())
	start := fmt.Sprintf(`mkdir %s 2>nul && (schtasks /create /f /tn wsl-hold /it /sc once /st 00:00 /tr "%s" & schtasks /run /tn wsl-hold) >nul 2>&1`, dir, task)
	wait := fmt.Sprintf(`for /l %%i in (1,1,%d) do @if not exist %s ping -n 2 127.0.0.1 >nul`, wslHoldWait, ready)
	return fmt.Sprintf(`(if not exist %s (%s & %s)) & ver >nul`, ready, start, wait)
}

// HoldWSL starts the hold process if it is not running. Exec does this
// itself; call it before starting wsl.exe any other way.
func HoldWSL(ctx context.Context) {
	sshx.Run(ctx, wslHoldLine(), sshx.Opts{Timeout: 2 * wslHoldWait * time.Second})
}

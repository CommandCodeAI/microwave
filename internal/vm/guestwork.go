package vm

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/CommandCodeAI/microwave/internal/sshx"
)

const (
	// workSample is how long guest processes are watched for work.
	workSample = 20 * time.Second
	// workTimeout bounds the whole check on a slow guest.
	workTimeout = 90 * time.Second
	// busyCPUSeconds and busyIOMB, reached within workSample, mean work. An
	// idle desktop's own processes use about 1 s of CPU in that time.
	busyCPUSeconds = 2
	busyIOMB       = 20
)

// workScript adds up the CPU and I/O that the user's processes spend over
// workSample. Only the user's processes and msiexec (MSI installs run as
// SYSTEM) count: Windows servicing keeps a core busy long after a restore,
// so the VM's total CPU says nothing. The output is
// "work=<cpu s>,<MB> (<busiest processes, for the log>)".
var workScript = fmt.Sprintf(`$me = [Security.Principal.WindowsIdentity]::GetCurrent().Name
function Snap {
  $io = @{}
  Get-CimInstance Win32_Process | ForEach-Object { $io[[int]$_.ProcessId] = $_.ReadTransferCount + $_.WriteTransferCount }
  $s = @{}
  Get-Process -IncludeUserName -ErrorAction SilentlyContinue |
    Where-Object { $_.Id -ne $PID -and ($_.UserName -eq $me -or $_.Name -eq 'msiexec') } |
    ForEach-Object { $s["$($_.Id) $($_.Name)"] = @([double]$_.CPU, [double]$io[$_.Id]) }
  $s
}
$a = Snap
Start-Sleep -Seconds %d
$b = Snap
$cpu = 0; $bytes = 0; $top = @{}
foreach ($k in $b.Keys) {
  $old = if ($a.ContainsKey($k)) { $a[$k] } else { @(0, 0) }
  $c = [math]::Max(0, $b[$k][0] - $old[0]); $io = [math]::Max(0, $b[$k][1] - $old[1])
  $cpu += $c; $bytes += $io
  $top[$k] = $c + $io / 10MB
}
$names = ($top.GetEnumerator() | Sort-Object Value -Descending | Select-Object -First 3 | ForEach-Object { $_.Key }) -join ', '
"work=$([int]$cpu),$([int]($bytes / 1MB)) ($names)"`, int(workSample.Seconds()))

// guestWorking reports whether something the user started, such as an
// installer or a build, is still working in the guest. A guest that does
// not answer counts as idle, so a hung VM is still stopped.
func guestWorking() bool {
	out, err := sshx.PowerShellOK(context.Background(), workScript, sshx.Opts{Timeout: workTimeout, Background: true})
	if err != nil {
		logf("guest work check: %v", err)
		return false
	}
	logf("guest work check: %s", strings.TrimSpace(out))
	return isWork(out)
}

// isWork reads workScript's output.
func isWork(out string) bool {
	_, numbers, found := strings.Cut(out, "work=")
	if !found {
		return false
	}
	var cpuSeconds, ioMB int
	if _, err := fmt.Sscanf(numbers, "%d,%d", &cpuSeconds, &ioMB); err != nil {
		return false
	}
	return cpuSeconds >= busyCPUSeconds || ioMB >= busyIOMB
}

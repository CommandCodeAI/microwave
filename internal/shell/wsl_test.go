package shell

import (
	"strings"
	"testing"

	"github.com/CommandCodeAI/microwave/internal/config"
)

func TestWSLHoldLine(t *testing.T) {
	line := wslHoldLine()
	for _, want := range []string{
		`mkdir C:\box\wsl-hold 2>nul && (schtasks`, // one caller starts it
		"wsl.exe -d " + config.WSLDistro + " -u root",
		"touch /mnt/c/box/wsl-hold/ready; exec sleep infinity",
		`do @if not exist C:\box\wsl-hold\ready ping`, // the others wait
	} {
		if !strings.Contains(line, want) {
			t.Errorf("line lacks %q: %s", want, line)
		}
	}
	if !strings.HasSuffix(line, "ver >nul") {
		t.Errorf("a failed hold must not fail the command: %s", line)
	}
}

func TestWSLCommandLineFits(t *testing.T) {
	_, _, launch, err := scriptFor("wsl", "x", "", nil, "1234567890123-abcdefabcdef")
	if err != nil {
		t.Fatal(err)
	}
	line := commandLine(execDir+`\1234567890123-abcdefabcdef.sh`, make([]byte, inlineLimit), "("+wslHoldLine()+") && "+launch)
	if len(line) > 8191 {
		t.Errorf("an inline payload at the limit makes a %d-char cmd line (max 8191)", len(line))
	}
}

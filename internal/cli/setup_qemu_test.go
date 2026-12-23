package cli

import (
	"strings"
	"testing"
)

func TestConfirm(t *testing.T) {
	for input, want := range map[string]bool{"\n": true, "y\n": true, " YES \n": true, "n\n": false, "nope\n": false, "": false} {
		if got := confirm(strings.NewReader(input)); got != want {
			t.Errorf("confirm(%q) = %v", input, got)
		}
	}
}

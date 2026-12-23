package ui

import (
	"strings"
	"unicode"
)

// Printable drops control characters except newline and tab from text the
// guest controls, so it cannot send escape sequences to the Mac's terminal.
func Printable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, s)
}

// PrintableLine is Printable on a single line.
func PrintableLine(s string) string {
	return strings.ReplaceAll(Printable(s), "\n", " ")
}

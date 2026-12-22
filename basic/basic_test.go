package basic

import (
	"strings"
	"testing"
)

// session enters lines and returns the screen text.
func session(t *testing.T, lines ...string) (*Machine, string) {
	t.Helper()
	m := NewMachine(nil)
	for _, l := range lines {
		m.Enter(l)
	}
	var out []string
	for y := 0; y < rows; y++ {
		out = append(out, m.Screen.RowText(y))
	}
	return m, strings.TrimRight(strings.Join(out, "\n"), "\n")
}

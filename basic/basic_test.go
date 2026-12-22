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

func expect(t *testing.T, want string, lines ...string) {
	t.Helper()
	if _, got := session(t, lines...); !strings.Contains(got, want) {
		t.Errorf("%q: want %q in\n%s", lines, want, got)
	}
}

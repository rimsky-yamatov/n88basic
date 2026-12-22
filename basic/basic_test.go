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

func TestExpressions(t *testing.T) {
	expect(t, " 7  2.5  3  1 -1  .3333333", "print 1+2*3; 5/2; 7\\2; 7 mod 2; 2>1; 1/3")
	expect(t, " .3333333333333333", "print 1#/3")
	expect(t, "-4  8  1E+10", "print -2^2; 2^3; 1e10")
	expect(t, "HELLO WORLD", `a$="HELLO":print a$+" WORLD"`)
	expect(t, "BC|C|E| 3 | 65 |A|FF", `print mid$("ABCDE",2,2);"|";mid$("ABC",3);"|";right$("ABCDE",1);"|";instr("ABCD","C");"|";asc("A");"|";chr$(65);"|";hex$(255)`)
}

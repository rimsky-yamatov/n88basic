package basic

import (
	"os"
	"strings"
	"testing"
	"time"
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

func TestControlFlow(t *testing.T) {
	expect(t, " 1  2  3", "10 for i=1 to 3:print i;:next", "run")
	expect(t, "done", `10 for i=5 to 1:print "bad":next i`, `20 print "done"`, "run")
	expect(t, " 11  12  21  22", "10 for i=1 to 2:for j=1 to 2", "20 print i*10+j;", "30 next j,i", "run")
	expect(t, " 8  4  2  1", "10 n=8", "20 while n>0:print n;:n=n\\2:wend", "run")
	expect(t, "B\nA", "10 gosub 100", `20 print "A":end`, `100 print "B":return`, "run")
	expect(t, "two", `10 x=2:on x gosub 100,200`, "20 end", `100 print "one":return`, `200 print "two":return`, "run")
	expect(t, "no\nyes", `10 if 0 then print "yes" else print "no"`, `20 if 1 then 40`, `30 print "bad"`, `40 print "yes"`, "run")
}

func TestDataAndArrays(t *testing.T) {
	expect(t, "TOKYO 6", "10 dim a(3)", "20 for i=1 to 3:read a(i):s=s+a(i):next", "30 read c$:print c$;s", "40 data 1,2,3,TOKYO", "run")
	expect(t, "Subscript out of range in 10", "10 dim a(2):a(3)=1", "run")
	expect(t, " 49", "def fnsq(x)=x*x", "print fnsq(7)")
}

func TestErrors(t *testing.T) {
	expect(t, "Syntax error in 10", "10 print (", "run")
	expect(t, "Division by zero", "print 1/0")
	expect(t, "Undefined line number in 10", "10 goto 99", "run")
	expect(t, "caught 11  20", "10 on error goto 100", "20 x=1/0", `30 end`, `100 print "caught";err;erl:resume 30`, "run")
}

func TestPrintUsing(t *testing.T) {
	expect(t, "  3.14|1,234|**5|AB", `print using "###.##";3.14159;:print "|";:print using "#,###";1234;:print "|";:print using "**#";5;:print "|";:print using "& &";"ABCDE"`)
}

func TestListRenumDelete(t *testing.T) {
	m, out := session(t, "100 goto 200", `200 ? "x":go to 100`, "renum", "list")
	if !strings.Contains(out, "10 GOTO 20\n20 PRINT \"x\":GO TO 10") {
		t.Error(out)
	}
	m.Enter("delete 10")
	if len(m.prog) != 1 {
		t.Error(m.prog)
	}
}

func TestBreakAndCont(t *testing.T) {
	expect(t, "Break in 20\nOk\nafter", "10 a=1", "20 stop", `30 print "after"`, "run", "cont")
}

func TestScreenEditor(t *testing.T) {
	m := NewMachine(nil)
	m.Screen.Print("10 PRINT 1")
	m.editKey(Key{Code: KeyLeft})
	m.editKey(Key{R: '2'})
	if !m.editKey(Key{Code: KeyEnter}) {
		t.Fatal("no enter")
	}
	m.Enter(m.Screen.logicalLine())
	if m.prog[10] != "PRINT 2" {
		t.Error(m.prog)
	}
}

func TestInput(t *testing.T) {
	m := NewMachine(nil)
	for _, r := range "12,bob" {
		m.Keys <- Key{R: r}
	}
	m.Keys <- Key{Code: KeyEnter}
	m.Enter(`input "n,s";a,b$:print a*2;b$`)
	found := false
	for y := 0; y < rows; y++ {
		found = found || m.Screen.RowText(y) == " 24 bob"
	}
	if !found {
		t.Error("input failed")
	}
}

func TestFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	expect(t, "abc 42", `open "d.txt" for output as #1:print #1,"abc,42":close`,
		`open "d.txt" for input as #1:input #1,a$,n:close:print a$;n`)
	expect(t, "10 PRINT 5", "10 print 5", `save "p"`, "new", `load "p"`, "list")
}

func TestGraphics(t *testing.T) {
	m, _ := session(t, "screen 3", "line(0,0)-(10,10),2,bf", "circle(100,100),20,4", "paint(100,100),1,4",
		"dim a%(100):get@(0,0)-(3,3),a%:put@(200,200),a%,pset", `pset(300,300):draw "c6r10"`)
	for _, c := range []struct{ x, y, want int }{{5, 5, 2}, {100, 100, 1}, {120, 100, 4}, {201, 201, 2}, {305, 300, 6}} {
		if got := m.Screen.pixel(c.x, c.y); got != c.want {
			t.Errorf("pixel(%d,%d)=%d want %d", c.x, c.y, got, c.want)
		}
	}
}

func TestMemory(t *testing.T) {
	expect(t, " 65  7", "def seg=&h2000:poke 10,65:out 5,7:print peek(10);inp(5)")
	expect(t, "Z", "cls:def seg=&ha000:poke 800,asc(\"Z\")")
	expect(t, "Advanced feature", "call a")
}

func TestRandomFile(t *testing.T) {
	t.Chdir(t.TempDir())
	expect(t, "bob  | 1234  2.5", `open "r.dat" as #1:field #1,5 as n$,2 as i$,4 as s$`,
		`lset n$="bob":lset i$=mki$(1234):lset s$=mks$(2.5):put #1,3:close`,
		`open "r.dat" as #1:field #1,5 as n$,2 as i$,4 as s$:get #1,3:print n$;"|";cvi(i$);cvs(s$)`)
}

func TestShiftJIS(t *testing.T) {
	if got := decodeText([]byte{0x82, 0xa0, 0xb1}); got != "あｱ" {
		t.Error(got)
	}
}

func TestEvents(t *testing.T) {
	m := NewMachine(nil)
	for _, l := range []string{"10 on key gosub 100:key(1) on", "20 if f=0 then 20", `30 print "got";f:end`, "100 f=1:return"} {
		m.Enter(l)
	}
	go func() {
		for !m.running.Load() {
		}
		time.Sleep(50 * time.Millisecond)
		m.Press(Key{Code: KeyF1})
	}()
	m.Direct("run")
	if v := m.vars["F!"]; v == nil || v.N != 1 {
		t.Error("key event not delivered")
	}
}

func TestChain(t *testing.T) {
	t.Chdir(t.TempDir())
	expect(t, " 5  0", "10 print a;b", `save "two"`, "new", "10 common a:a=5:b=6", `20 chain "two"`, "run")
}

func TestKana(t *testing.T) {
	m := NewMachine(nil)
	m.editKey(Key{Code: KeyKana})
	for _, r := range "konnnitiha gakkou kanji" {
		m.editKey(Key{R: r})
	}
	if got := m.Screen.RowText(0); got != "ｺﾝﾆﾁﾊ ｶﾞｯｺｳ ｶﾝｼﾞ" {
		t.Error(got)
	}
}

func TestPrinterAndSearch(t *testing.T) {
	t.Chdir(t.TempDir())
	expect(t, " 2", "dim a(3):a(2)=7:print search(a,7)")
	session(t, `lprint "x";1`)
	if b, _ := os.ReadFile("printer.txt"); string(b) != "x 1 \n" {
		t.Errorf("%q", b)
	}
}

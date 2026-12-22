package basic

import (
	"fmt"
	"slices"
	"strings"
)

// lineRef parses a line number or "." for the current line.
func (p *parser) lineRef() (int, bool) {
	if t := p.peek(); t.k == tNum {
		p.next()
		if t.s == "." {
			return p.m.lastLine, true
		}
		return int(t.val.N), true
	}
	return 0, false
}

// lineRange parses "a", "a-", "-b" or "a-b".
func (p *parser) lineRange() (int, int) {
	lo, hi := 0, 65529
	a, ok := p.lineRef()
	if ok {
		lo, hi = a, a
	}
	if p.accept("-") || p.accept(",") {
		hi = 65529
		if b, ok := p.lineRef(); ok {
			hi = b
		}
	}
	return lo, hi
}

// List prints the program lines from lo to hi.
func (m *Machine) List(lo, hi int) {
	for _, n := range m.lineNumbers() {
		if n < lo || n > hi {
			continue
		}
		if m.brk.Load() {
			panic(stopSignal{})
		}
		m.Screen.Print(fmt.Sprintf("%d %s\n", n, m.prog[n]))
		m.lastLine = n
	}
}

func (p *parser) listStmt() {
	m := p.m
	lo, hi := p.lineRange()
	p.emit(func() { m.List(lo, hi) })
}

func init() { statements["LIST"] = (*parser).listStmt }
func init() { statements["LLIST"] = (*parser).listStmt }

func (p *parser) runStmt() {
	m := p.m
	var name expr
	start := 0
	if t := p.peek(); t.k == tNum {
		start = p.lineNumber()
	} else if !p.atEnd() {
		name = p.expression()
		if p.accept(",") {
			p.expect("R")
		}
	}
	p.emit(func() {
		if name != nil {
			panic(runSignal{name().str()})
		}
		m.closeAll()
		m.clearVars()
		m.resetEvents()
		m.onError, m.inHandler, m.contPC, m.whileStack = 0, false, -1, nil
		m.pc = 0
		if start > 0 {
			m.pc = m.target(start)
		}
	})
}

func init() { statements["RUN"] = (*parser).runStmt }

func (p *parser) contStmt() {
	m := p.m
	p.emit(func() {
		if m.contPC < 0 || m.contPC > m.progLen {
			fail(17)
		}
		m.pc = m.contPC
	})
}

func init() { statements["CONT"] = (*parser).contStmt }

func (p *parser) newStmt() {
	m := p.m
	p.emit(func() {
		m.closeAll()
		m.prog = map[int]string{}
		m.clearVars()
		m.changed()
		m.onError, m.trace = 0, false
		panic(endSignal{})
	})
}

func init() { statements["NEW"] = (*parser).newStmt }

func (p *parser) deleteStmt() {
	m := p.m
	if p.atEnd() {
		fail(5)
	}
	lo, hi := p.lineRange()
	p.emit(func() {
		found := false
		for _, n := range m.lineNumbers() {
			if n >= lo && n <= hi {
				delete(m.prog, n)
				found = true
			}
		}
		if !found {
			fail(5)
		}
		m.changed()
		panic(endSignal{})
	})
}

func init() { statements["DELETE"] = (*parser).deleteStmt }

func (p *parser) autoStmt() {
	m := p.m
	start, step := 10, 10
	if n, ok := p.lineRef(); ok {
		start = n
	}
	if p.accept(",") {
		step = p.lineNumber()
	}
	p.emit(func() {
		m.auto, m.autoStep = start, step
		panic(endSignal{})
	})
}

func init() { statements["AUTO"] = (*parser).autoStmt }

func (p *parser) editStmt() {
	m := p.m
	n, ok := p.lineRef()
	if !ok {
		fail(2)
	}
	p.emit(func() {
		text, found := m.prog[n]
		if !found {
			fail(8)
		}
		_, y := m.Screen.Cursor()
		m.Screen.Print(fmt.Sprintf("%d %s", n, text))
		_, end := m.Screen.Cursor()
		m.Screen.Locate(0, min(y, end))
		m.lastLine = n
		panic(endSignal{})
	})
}

func init() { statements["EDIT"] = (*parser).editStmt }

// renumberLine rewrites the line number operands of one line.
func renumberLine(src string, to map[int]int) string {
	var out strings.Builder
	expecting := false
	for i := 0; i < len(src); {
		c := src[i]
		j := i + 1
		switch {
		case c == '"':
			_, j = lexString(src, i)
			expecting = false
		case c == '\'':
			out.WriteString(src[i:])
			return out.String()
		case isLetter(c):
			t, end := lexWord(src, i)
			j = end
			switch t.s {
			case "REM":
				out.WriteString(src[i:])
				return out.String()
			case "GOTO", "GOSUB", "THEN", "ELSE", "RESTORE", "RUN", "RESUME", "RETURN", "TO":
				expecting = t.s != "TO" || strings.HasSuffix(strings.TrimRight(out.String(), " "), "GO")
			default:
				expecting = false
			}
		case isDigit(c):
			for j < len(src) && isDigit(src[j]) {
				j++
			}
			if expecting {
				if n, _, ok := splitLine(src[i:j]); ok {
					if v, ok := to[n]; ok {
						out.WriteString(fmt.Sprint(v))
						i = j
						continue
					}
				}
			}
		case c != ' ' && c != ',':
			expecting = false
		}
		out.WriteString(src[i:j])
		i = j
	}
	return out.String()
}

// Renumber renumbers lines from old onwards, starting at first.
func (m *Machine) Renumber(first, old, step int) {
	lines := m.lineNumbers()
	to := map[int]int{}
	next := first
	for _, n := range lines {
		if n < old {
			to[n] = n
			continue
		}
		to[n] = next
		next += step
	}
	i, _ := slices.BinarySearch(lines, old)
	if step < 1 || next-step > 65529 || i > 0 && first <= lines[i-1] {
		fail(5)
	}
	prog := map[int]string{}
	for _, n := range lines {
		prog[to[n]] = renumberLine(m.prog[n], to)
	}
	m.prog = prog
	m.changed()
}

func (p *parser) renumStmt() {
	m := p.m
	a := p.list(3)
	p.emit(func() {
		m.Renumber(evalOr(a[0], 10), evalOr(a[1], 0), evalOr(a[2], 10))
		panic(endSignal{})
	})
}

func init() { statements["RENUM"] = (*parser).renumStmt }

func (p *parser) tronStmt() {
	m := p.m
	p.emit(func() { m.trace = true })
}

func init() { statements["TRON"] = (*parser).tronStmt }

func (p *parser) troffStmt() {
	m := p.m
	p.emit(func() { m.trace = false })
}

func init() { statements["TROFF"] = (*parser).troffStmt }

func (p *parser) systemStmt() {
	m := p.m
	p.emit(func() {
		m.closeAll()
		if m.host != nil {
			m.host.Quit()
		}
		panic(endSignal{})
	})
}

func init() { statements["SYSTEM"] = (*parser).systemStmt }

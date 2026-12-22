package basic

import (
	"fmt"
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

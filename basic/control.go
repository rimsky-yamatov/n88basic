package basic

import (
	"strings"
	"time"
)

type forFrame struct {
	v           *Value
	limit, step float64
	body        int
}

func (f forFrame) done() bool {
	if f.step >= 0 {
		return f.v.N > f.limit
	}
	return f.v.N < f.limit
}

// skipTo moves pc past the instruction matching an opening mark.
func (m *Machine) skipTo(open, close byte, code int) {
	depth := 0
	for ; m.pc < m.progLen || m.pc >= m.progLen && m.pc < len(m.code); m.pc++ {
		switch m.code[m.pc].mark {
		case open:
			depth++
		case close:
			if depth == 0 {
				m.pc++
				return
			}
			depth--
		}
	}
	fail(code)
}

func (p *parser) letStmt() {
	if p.is("MID$") {
		p.next()
		p.midStmt()
		return
	}
	r := p.reference()
	p.expect("=")
	e := p.expression()
	p.emit(func() { assign(r, e()) })
}

// midStmt compiles MID$(v$, start[, length]) = string.
func (p *parser) midStmt() {
	p.expect("(")
	r := p.reference()
	p.expect(",")
	start := p.expression()
	var length expr
	if p.accept(",") {
		length = p.expression()
	}
	p.expect(")")
	p.expect("=")
	e := p.expression()
	p.emit(func() {
		v := r()
		s, from, src := []rune(v.str()), start().int()-1, []rune(e().str())
		if from < 0 || from >= len(s) {
			fail(5)
		}
		n := min(len(src), evalOr(length, len(src)))
		copy(s[from:], src[:max(n, 0)])
		v.S = string(s)
	})
}

func init() { statements["LET"] = (*parser).letStmt }

func (p *parser) gotoLine(n int) {
	m := p.m
	p.emit(func() { m.pc = m.target(n) })
}

func (p *parser) gotoStmt() { p.gotoLine(p.lineNumber()) }

func init() { statements["GOTO"] = (*parser).gotoStmt }

func (p *parser) goStmt() {
	if p.accept("SUB") {
		p.gosubStmt()
		return
	}
	p.expect("TO")
	p.gotoStmt()
}

func init() { statements["GO"] = (*parser).goStmt }

func (m *Machine) gosub(line int) {
	if len(m.gosubStack) > 1000 {
		fail(7)
	}
	i := m.target(line)
	m.gosubStack = append(m.gosubStack, m.pc)
	m.pc = i
}

func (p *parser) gosubStmt() {
	n, m := p.lineNumber(), p.m
	p.emit(func() { m.gosub(n) })
}

func init() { statements["GOSUB"] = (*parser).gosubStmt }

func (p *parser) returnStmt() {
	m := p.m
	n := 0
	if !p.atEnd() {
		n = p.lineNumber()
	}
	p.emit(func() {
		l := len(m.gosubStack)
		if l == 0 {
			fail(3)
		}
		m.pc, m.gosubStack = m.gosubStack[l-1], m.gosubStack[:l-1]
		if l == m.ev.active {
			m.ev.active = 0
		}
		if n > 0 {
			m.pc = m.target(n)
		}
	})
}

func init() { statements["RETURN"] = (*parser).returnStmt }

// branch compiles what follows THEN or ELSE.
func (p *parser) branch() {
	if p.peek().k == tNum {
		p.gotoStmt()
		if p.accept(":") {
			p.sequence()
		}
		return
	}
	p.sequence()
}

func (p *parser) ifStmt() {
	m := p.m
	cond := p.expression()
	p.accept(",")
	if !p.is("GOTO") && !p.is("THEN") {
		fail(2)
	}
	p.accept("THEN")
	var elseAt, endAt int
	p.emit(func() {
		if cond().num() == 0 {
			m.pc = elseAt
		}
	})
	p.branch()
	if p.accept("ELSE") {
		p.emit(func() { m.pc = endAt })
		elseAt = len(m.code)
		p.branch()
		endAt = len(m.code)
		return
	}
	elseAt = len(m.code)
}

func init() { statements["IF"] = (*parser).ifStmt }

func (p *parser) forStmt() {
	m := p.m
	r := p.reference()
	p.expect("=")
	from := p.expression()
	p.expect("TO")
	to := p.expression()
	var step expr
	if p.accept("STEP") {
		step = p.expression()
	}
	p.emitMark('F', func() {
		assign(r, from())
		f := forFrame{v: r(), limit: to().num(), step: 1, body: m.pc}
		if step != nil {
			f.step = step().num()
		}
		// restarting a loop drops the old frame and everything inside it
		for i, old := range m.forStack {
			if old.v == f.v {
				m.forStack = m.forStack[:i]
				break
			}
		}
		if f.done() {
			m.skipTo('F', 'N', 26)
			return
		}
		m.forStack = append(m.forStack, f)
	})
}

func init() { statements["FOR"] = (*parser).forStmt }

func (m *Machine) nextLoop(v *Value) {
	for l := len(m.forStack); l > 0; l = len(m.forStack) {
		f := m.forStack[l-1]
		if v != nil && f.v != v {
			m.forStack = m.forStack[:l-1]
			continue
		}
		*f.v = coerce(sngVal(f.v.N+f.step), f.v.T)
		if f.done() {
			m.forStack = m.forStack[:l-1]
		} else {
			m.pc = f.body
		}
		return
	}
	fail(1)
}

func (p *parser) nextStmt() {
	m := p.m
	if p.atEnd() {
		p.emitMark('N', func() { m.nextLoop(nil) })
		return
	}
	for {
		r := p.reference()
		p.emitMark('N', func() { m.nextLoop(r()) })
		if !p.accept(",") {
			return
		}
	}
}

func init() { statements["NEXT"] = (*parser).nextStmt }

func (p *parser) whileStmt() {
	m := p.m
	cond := p.expression()
	p.emitMark('W', func() {
		here := m.pc - 1
		if l := len(m.whileStack); l == 0 || m.whileStack[l-1] != here {
			m.whileStack = append(m.whileStack, here)
		}
		if cond().num() == 0 {
			m.whileStack = m.whileStack[:len(m.whileStack)-1]
			m.skipTo('W', 'E', 29)
		}
	})
}

func init() { statements["WHILE"] = (*parser).whileStmt }

func (p *parser) wendStmt() {
	m := p.m
	p.emitMark('E', func() {
		l := len(m.whileStack)
		if l == 0 {
			fail(30)
		}
		m.pc = m.whileStack[l-1]
	})
}

func init() { statements["WEND"] = (*parser).wendStmt }

func (p *parser) onStmt() {
	m := p.m
	if p.accept("ERROR") {
		p.expect("GOTO")
		n := p.lineNumber()
		p.emit(func() {
			if n == 0 && m.inHandler {
				panic(&Error{Code: m.errCode})
			}
			m.onError = n
		})
		return
	}
	if p.onEvent() {
		return
	}
	sel := p.expression()
	sub := p.accept("GOSUB")
	if !sub {
		p.expect("GOTO")
	}
	lines := []int{p.lineNumber()}
	for p.accept(",") {
		lines = append(lines, p.lineNumber())
	}
	p.emit(func() {
		i := sel().int()
		if i < 0 || i > 255 {
			fail(5)
		}
		if i == 0 || i > len(lines) {
			return
		}
		if sub {
			m.gosub(lines[i-1])
		} else {
			m.pc = m.target(lines[i-1])
		}
	})
}

func init() { statements["ON"] = (*parser).onStmt }

func (p *parser) resumeStmt() {
	m := p.m
	next := p.accept("NEXT")
	n := 0
	if !next && !p.atEnd() {
		n = p.lineNumber()
	}
	p.emit(func() {
		if !m.inHandler {
			fail(20)
		}
		m.inHandler = false
		switch {
		case next:
			m.pc = m.resumePC + 1
		case n > 0:
			m.pc = m.target(n)
		default:
			m.pc = m.resumePC
		}
	})
}

func init() { statements["RESUME"] = (*parser).resumeStmt }

func (p *parser) errorStmt() {
	e := p.expression()
	p.emit(func() { fail(e().int()) })
}

func init() { statements["ERROR"] = (*parser).errorStmt }

func (p *parser) endStmt() {
	m := p.m
	p.emit(func() {
		m.closeAll()
		m.contPC = m.pc
		m.pc = len(m.code)
	})
}

func init() { statements["END"] = (*parser).endStmt }

func (p *parser) stopStmt() {
	p.emit(func() { panic(stopSignal{}) })
}

func init() { statements["STOP"] = (*parser).stopStmt }

func (p *parser) remStmt() {}

func init() { statements["REM"] = (*parser).remStmt }

func (p *parser) dimStmt() {
	m := p.m
	for {
		t := p.next()
		if t.k != tWord || reserved[t.s] {
			fail(2)
		}
		name, typ := m.varType(t.s)
		bounds := p.args(1, 8)
		p.emit(func() {
			if m.arrays[name] != nil {
				fail(10)
			}
			b := make([]int, len(bounds))
			for i, e := range bounds {
				b[i] = e().int()
			}
			m.dim(name, typ, b)
		})
		if !p.accept(",") {
			return
		}
	}
}

func init() { statements["DIM"] = (*parser).dimStmt }

func (p *parser) eraseStmt() {
	m := p.m
	for {
		name, _ := m.varType(p.next().s + "")
		p.emit(func() {
			if m.arrays[name] == nil {
				fail(5)
			}
			delete(m.arrays, name)
		})
		if !p.accept(",") {
			return
		}
	}
}

func init() { statements["ERASE"] = (*parser).eraseStmt }

func (p *parser) dataStmt() {
	t := p.next()
	s := t.s
	for {
		s = strings.TrimLeft(s, " ")
		var item dataItem
		if strings.HasPrefix(s, "\"") {
			end := strings.IndexByte(s[1:], '"')
			if end < 0 {
				end = len(s) - 1
			}
			item = dataItem{s[1 : end+1], true}
			s = s[min(end+2, len(s)):]
		}
		i := strings.IndexByte(s, ',')
		rest := s
		if i >= 0 {
			rest = s[:i]
		}
		if !item.quoted {
			item.s = strings.TrimSpace(rest)
		}
		p.m.data = append(p.m.data, item)
		if i < 0 {
			return
		}
		s = s[i+1:]
	}
}

func init() { statements["DATA"] = (*parser).dataStmt }

func (p *parser) readStmt() {
	m := p.m
	for {
		r := p.reference()
		p.emit(func() {
			if m.dataPos >= len(m.data) {
				fail(4)
			}
			item := m.data[m.dataPos]
			m.dataPos++
			v := r()
			if v.T == '$' {
				v.S = item.s
				return
			}
			n, used := parseNumber(item.s)
			if used != len(item.s) || item.quoted {
				fail(2)
			}
			*v = coerce(n, v.T)
		})
		if !p.accept(",") {
			return
		}
	}
}

func init() { statements["READ"] = (*parser).readStmt }

func (p *parser) restoreStmt() {
	m := p.m
	n := -1
	if !p.atEnd() {
		n = p.lineNumber()
	}
	p.emit(func() {
		if n < 0 {
			m.dataPos = 0
			return
		}
		m.target(n)
		m.dataPos = m.dataLine[n]
	})
}

func init() { statements["RESTORE"] = (*parser).restoreStmt }

func (p *parser) swapStmt() {
	a := p.reference()
	p.expect(",")
	b := p.reference()
	p.emit(func() {
		x, y := a(), b()
		if x.T != y.T {
			fail(13)
		}
		*x, *y = *y, *x
	})
}

func init() { statements["SWAP"] = (*parser).swapStmt }

func (p *parser) defStmt() {
	m := p.m
	t := p.next()
	if t.s == "SEG" {
		p.defSeg()
		return
	}
	if strings.HasPrefix(t.s, "USR") { // accepted and ignored
		for !p.atEnd() {
			p.next()
		}
		return
	}
	if t.s == "FN" {
		t = p.next()
		t.s = "FN" + t.s
	}
	if !strings.HasPrefix(t.s, "FN") {
		fail(2)
	}
	name, _ := m.varType(t.s)
	f := &userFn{}
	if p.accept("(") {
		for {
			n, _ := m.varType(p.next().s + "")
			f.params = append(f.params, n)
			if !p.accept(",") {
				break
			}
		}
		p.expect(")")
	}
	p.expect("=")
	f.body = p.expression()
	p.emit(func() { m.fns[name] = f })
}

func init() { statements["DEF"] = (*parser).defStmt }

// defTypes compiles DEFINT, DEFSNG, DEFDBL and DEFSTR.
func (p *parser) defTypes(typ byte) {
	m := p.m
	for {
		a := p.next().s
		b := a
		if p.accept("-") {
			b = p.next().s
		}
		if len(a) != 1 || len(b) != 1 || a[0] < 'A' || b[0] > 'Z' {
			fail(2)
		}
		set := func() {
			for c := a[0]; c <= b[0]; c++ {
				m.defType[c-'A'] = typ
			}
		}
		set() // takes effect for the lines compiled after this one
		p.emit(set)
		if !p.accept(",") {
			return
		}
	}
}

func init() { statements["DEFINT"] = func(p *parser) { p.defTypes('%') } }
func init() { statements["DEFSNG"] = func(p *parser) { p.defTypes('!') } }
func init() { statements["DEFDBL"] = func(p *parser) { p.defTypes('#') } }
func init() { statements["DEFSTR"] = func(p *parser) { p.defTypes('$') } }

func (p *parser) optionStmt() {
	m := p.m
	p.expect("BASE")
	e := p.expression()
	p.emit(func() {
		n := e().int()
		if n != 0 && n != 1 {
			fail(5)
		}
		m.base = n
	})
}

func init() { statements["OPTION"] = (*parser).optionStmt }

func (p *parser) clearStmt() {
	m := p.m
	for !p.atEnd() {
		if !p.accept(",") {
			p.expression()
		}
	}
	p.emit(func() {
		m.closeAll()
		m.clearVars()
		m.onError, m.inHandler = 0, false
	})
}

func init() { statements["CLEAR"] = (*parser).clearStmt }

func (p *parser) randomizeStmt() {
	m := p.m
	e := p.optional()
	p.emit(func() {
		seed := time.Now().UnixNano()
		if e != nil {
			seed = int64(e().num())
		}
		m.rng.Seed(seed)
	})
}

func init() { statements["RANDOMIZE"] = (*parser).randomizeStmt }

// sleep waits while staying responsive to the break key.
func (m *Machine) sleep(seconds float64) {
	end := time.Now().Add(time.Duration(seconds * float64(time.Second)))
	for !m.brk.Load() && time.Now().Before(end) {
		time.Sleep(min(time.Until(end), 10*time.Millisecond))
	}
}

// sleepStmt is an extension: SLEEP seconds.
func (p *parser) sleepStmt() {
	m := p.m
	e := p.expression()
	p.emit(func() { m.sleep(e().num()) })
}

func init() { statements["SLEEP"] = (*parser).sleepStmt }

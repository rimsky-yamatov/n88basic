package basic

// statements maps a keyword to the function compiling that statement.
var statements = map[string]func(*parser){}

func (p *parser) emit(fn func()) { p.m.code = append(p.m.code, instr{line: p.line, fn: fn}) }

func (p *parser) emitMark(mark byte, fn func()) {
	p.emit(fn)
	p.m.code[len(p.m.code)-1].mark = mark
}

func (p *parser) statement() {
	t := p.peek()
	if t.k == tWord {
		if f := statements[t.s]; f != nil {
			p.next()
			f(p)
			return
		}
	}
	if p.accept("'") {
		return
	}
	p.letStmt()
}

// sequence compiles colon separated statements up to the end of line or ELSE.
func (p *parser) sequence() {
	for {
		for p.accept(":") {
		}
		if p.peek().k == tEOL || p.is("ELSE") {
			return
		}
		p.statement()
		if !p.atEnd() {
			fail(2)
		}
	}
}

// compileLine appends the instructions of one line. A line with a syntax
// error compiles to an instruction that raises it when reached.
func (m *Machine) compileLine(line int, src string) {
	start := len(m.code)
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*Error)
			if !ok {
				panic(r)
			}
			code := e.Code
			m.code = append(m.code[:start], instr{line: line, fn: func() { fail(code) }})
		}
	}()
	p := &parser{m: m, ts: lex(src), line: line}
	p.sequence()
	if p.peek().k != tEOL {
		fail(2)
	}
}

// compile rebuilds the instructions of the stored program.
func (m *Machine) compile() {
	if !m.dirty {
		m.code = m.code[:m.progLen]
		return
	}
	m.code, m.data = nil, nil
	m.lineAt, m.dataLine = map[int]int{}, map[int]int{}
	for _, n := range m.lineNumbers() {
		m.lineAt[n] = len(m.code)
		m.dataLine[n] = len(m.data)
		m.compileLine(n, m.prog[n])
	}
	m.emitHalt()
	m.progLen, m.dirty = len(m.code), false
	m.forStack, m.gosubStack, m.whileStack = nil, nil, nil
}

func (m *Machine) emitHalt() {
	m.code = append(m.code, instr{fn: func() { m.pc = len(m.code) }})
}

// target returns the instruction index of a program line.
func (m *Machine) target(line int) int {
	i, ok := m.lineAt[line]
	if !ok {
		fail(8)
	}
	return i
}

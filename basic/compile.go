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

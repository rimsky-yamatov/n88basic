package basic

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

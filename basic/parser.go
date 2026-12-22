package basic

// expr is a compiled expression.
type expr func() Value

// parser compiles the tokens of one line into instructions.
type parser struct {
	m    *Machine
	ts   []token
	pos  int
	line int
}

func (p *parser) peek() token { return p.ts[p.pos] }

func (p *parser) next() token {
	t := p.ts[p.pos]
	if t.k != tEOL {
		p.pos++
	}
	return t
}

// is reports whether the next token is the given word or operator.
func (p *parser) is(s string) bool {
	t := p.peek()
	return (t.k == tWord || t.k == tOp) && t.s == s
}

func (p *parser) accept(s string) bool {
	if p.is(s) {
		p.pos++
		return true
	}
	return false
}

func (p *parser) expect(s string) {
	if !p.accept(s) {
		fail(2)
	}
}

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

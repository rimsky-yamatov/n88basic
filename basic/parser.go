package basic

import (
	"strings"
)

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

func (p *parser) atEnd() bool {
	return p.peek().k == tEOL || p.is(":") || p.is("ELSE") || p.is("'")
}

// lineNumber reads a line number operand.
func (p *parser) lineNumber() int {
	t := p.next()
	if t.k == tOp && t.s == "*" {
		fail(2)
	}
	if t.k != tNum {
		fail(2)
	}
	return int(t.val.N)
}

// args parses "(a, b, ...)" with between lo and hi arguments.
func (p *parser) args(lo, hi int) []expr {
	p.expect("(")
	var out []expr
	for {
		out = append(out, p.expression())
		if !p.accept(",") {
			break
		}
	}
	p.expect(")")
	if len(out) < lo || len(out) > hi {
		fail(2)
	}
	return out
}

// optional parses an expression that may be omitted between commas.
func (p *parser) optional() expr {
	if p.atEnd() || p.is(",") {
		return nil
	}
	return p.expression()
}

// list parses up to n comma separated optional expressions.
func (p *parser) list(n int) []expr {
	out := make([]expr, n)
	for i := 0; i < n; i++ {
		out[i] = p.optional()
		if !p.accept(",") {
			break
		}
	}
	return out
}

func evalOr(e expr, def int) int {
	if e == nil {
		return def
	}
	return e().int()
}

// varType returns the type of a variable name, applying DEFINT and friends.
func (m *Machine) varType(name string) (string, byte) {
	last := name[len(name)-1]
	if strings.IndexByte("$%!#", last) >= 0 {
		return name, last
	}
	t := m.defType[name[0]-'A']
	return name + string(t), t
}

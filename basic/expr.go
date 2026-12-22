package basic

import (
	"math"
	"strings"
)

func (p *parser) expression() expr { return p.binary(0) }

var precedence = [][]string{
	{"IMP"}, {"EQV"}, {"XOR"}, {"OR"}, {"AND"}, nil /* NOT */, {"=", "<>", "<", ">", "<=", ">="},
	{"+", "-"}, {"MOD"}, {"\\"}, {"*", "/"},
}

func (p *parser) binary(level int) expr {
	if level == len(precedence) {
		return p.unary()
	}
	if precedence[level] == nil {
		if p.accept("NOT") {
			x := p.binary(level)
			return func() Value { return intVal(^x().int()) }
		}
		return p.binary(level + 1)
	}
	left := p.binary(level + 1)
	for {
		op := ""
		for _, o := range precedence[level] {
			if p.accept(o) {
				op = o
				break
			}
		}
		if op == "" {
			return left
		}
		l, r := left, p.binary(level+1)
		left = func() Value { return apply(op, l(), r()) }
	}
}

func compare(op string, a, b Value) Value {
	var c int
	if a.T == '$' {
		c = strings.Compare(a.S, b.str())
	} else if x, y := a.num(), b.num(); x < y {
		c = -1
	} else if x > y {
		c = 1
	}
	switch op {
	case "=":
		return boolVal(c == 0)
	case "<>":
		return boolVal(c != 0)
	case "<":
		return boolVal(c < 0)
	case ">":
		return boolVal(c > 0)
	case "<=":
		return boolVal(c <= 0)
	}
	return boolVal(c >= 0)
}

func logical(op string, x, y int) Value {
	switch op {
	case "AND":
		return intVal(x & y)
	case "OR":
		return intVal(x | y)
	case "XOR":
		return intVal(x ^ y)
	case "EQV":
		return intVal(^(x ^ y))
	}
	return intVal(^x | y)
}

func apply(op string, a, b Value) Value {
	switch op {
	case "=", "<>", "<", ">", "<=", ">=":
		return compare(op, a, b)
	case "AND", "OR", "XOR", "EQV", "IMP":
		return logical(op, a.int(), b.int())
	case "+":
		if a.T == '$' {
			s := a.S + b.str()
			if len(s) > 32767 {
				fail(15)
			}
			return strVal(s)
		}
	}
	x, y := a.num(), b.num()
	t := wider(a.T, b.T)
	switch op {
	case "+":
		return numResult(x+y, t)
	case "-":
		return numResult(x-y, t)
	case "*":
		return numResult(x*y, t)
	case "/":
		if y == 0 {
			fail(11)
		}
		if t == '%' {
			t = '!'
		}
		return numResult(x/y, t)
	case "\\", "MOD":
		i, j := a.int(), b.int()
		if j == 0 {
			fail(11)
		}
		if op == "MOD" {
			return numResult(float64(i%j), '%')
		}
		return numResult(float64(i/j), '%')
	}
	fail(2)
	return Value{}
}

func (p *parser) unary() expr {
	if p.accept("-") {
		x := p.unary()
		return func() Value {
			v := x()
			return numResult(-v.num(), v.T)
		}
	}
	if p.accept("+") {
		return p.unary()
	}
	return p.power()
}

func (p *parser) power() expr {
	left := p.primary()
	for p.accept("^") {
		l := left
		neg := p.accept("-")
		r := p.primary()
		left = func() Value {
			a, b := l(), r()
			y := b.num()
			if neg {
				y = -y
			}
			t := wider(a.T, b.T)
			if t == '%' {
				t = '!'
			}
			return numResult(math.Pow(a.num(), y), t)
		}
	}
	return left
}

func (p *parser) primary() expr {
	t := p.next()
	switch t.k {
	case tNum:
		v := t.val
		return func() Value { return v }
	case tStr:
		v := strVal(t.s)
		return func() Value { return v }
	case tOp:
		if t.s == "(" {
			x := p.expression()
			p.expect(")")
			return x
		}
	case tWord:
		if f := p.function(t.s); f != nil {
			return f
		}
		if reserved[t.s] {
			fail(2)
		}
		p.pos--
		ref := p.reference()
		return func() Value { return *ref() }
	}
	fail(2)
	return nil
}

var reserved = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields("AND AUTO BEEP CIRCLE CLEAR CLOSE CLS COLOR CONSOLE CONT DATA DEF DELETE DIM DRAW EDIT ELSE END EQV ERASE ERROR FILES FOR GOSUB GOTO IF IMP INPUT KEY KILL LET LINE LIST LOAD LOCATE MERGE MOD NEW NEXT NOT ON OPEN OPTION OR OUTPUT PAINT PLAY PRESET PRINT PSET PUT GET RANDOMIZE READ REM RENUM RESTORE RESUME RETURN ROLL RUN SAVE SCREEN STEP STOP SWAP SYSTEM THEN TO TROFF TRON VIEW WEND WHILE WIDTH WINDOW XOR") {
		m[w] = true
	}
	return m
}()

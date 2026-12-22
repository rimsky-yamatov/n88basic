package basic

import (
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

// functions holds built-ins registered from other files.
var functions = map[string]func(*parser) expr{}

type userFn struct {
	params []string
	body   expr
}

var mathFns = map[string]func(float64) float64{
	"SIN": math.Sin, "COS": math.Cos, "TAN": math.Tan, "ATN": math.Atan, "EXP": math.Exp,
	"LOG": math.Log, "SQR": math.Sqrt, "INT": math.Floor, "FIX": math.Trunc, "ABS": math.Abs,
}

func (p *parser) mathFunction(name string) expr {
	f := mathFns[name]
	a := p.args(1, 1)[0]
	return func() Value {
		v := a()
		t := v.T
		if name != "INT" && name != "FIX" && name != "ABS" && t == '%' {
			t = '!'
		}
		return numResult(f(v.num()), t)
	}
}

// numberFunction compiles the numeric functions.
func (p *parser) numberFunction(name string) expr {
	one := func(f func(Value) Value) expr {
		a := p.args(1, 1)[0]
		return func() Value { return f(a()) }
	}
	switch name {
	case "SGN":
		return one(func(v Value) Value {
			n := v.num()
			if n > 0 {
				return intVal(1)
			}
			if n < 0 {
				return intVal(-1)
			}
			return intVal(0)
		})
	case "CINT":
		return one(func(v Value) Value { return coerce(v, '%') })
	case "CSNG":
		return one(func(v Value) Value { return coerce(v, '!') })
	case "CDBL":
		return one(func(v Value) Value { return coerce(v, '#') })
	case "LEN":
		return one(func(v Value) Value { return intVal(len([]rune(v.str()))) })
	case "ASC":
		return one(func(v Value) Value {
			for _, r := range v.str() {
				return intVal(int(r))
			}
			fail(5)
			return Value{}
		})
	case "VAL":
		return one(func(v Value) Value {
			n, _ := parseNumber(strings.TrimSpace(v.str()))
			return n
		})
	}
	return nil
}

func (p *parser) rndFunction() expr {
	var a expr
	if p.is("(") {
		a = p.args(1, 1)[0]
	}
	m := p.m
	return func() Value {
		x := 1.0
		if a != nil {
			x = a().num()
		}
		if x < 0 {
			m.rng = rand.New(rand.NewSource(int64(math.Float64bits(x))))
		}
		if x != 0 {
			m.lastRnd = m.rng.Float64()
		}
		return sngVal(float64(float32(m.lastRnd)))
	}
}

func clampLen(n, l int) int {
	if n < 0 {
		fail(5)
	}
	return min(n, l)
}

// substringFunction compiles LEFT$, RIGHT$ and MID$.
func (p *parser) substringFunction(name string) expr {
	lo, hi := 2, 2
	if name == "MID$" {
		hi = 3
	}
	a := p.args(lo, hi)
	return func() Value {
		s := []rune(a[0]().str())
		n := a[1]().int()
		switch name {
		case "LEFT$":
			return strVal(string(s[:clampLen(n, len(s))]))
		case "RIGHT$":
			return strVal(string(s[len(s)-clampLen(n, len(s)):]))
		}
		if n < 1 {
			fail(5)
		}
		s = s[min(n-1, len(s)):]
		if len(a) == 3 {
			s = s[:clampLen(a[2]().int(), len(s))]
		}
		return strVal(string(s))
	}
}

func indexOf(start int, s, sub []rune) int {
	if start < 1 {
		fail(5)
	}
	if start > len(s) {
		return 0
	}
	i := strings.Index(string(s[start-1:]), string(sub))
	if i < 0 {
		return 0
	}
	return start + len([]rune(string(s[start-1:])[:i]))
}

func (p *parser) instrFunction() expr {
	a := p.args(2, 3)
	return func() Value {
		start, i := 1, 0
		if len(a) == 3 {
			start, i = a[0]().int(), 1
		}
		return intVal(indexOf(start, []rune(a[i]().str()), []rune(a[i+1]().str())))
	}
}

// stringFunction compiles the functions that build strings.
func (p *parser) stringFunction(name string) expr {
	if name == "STRING$" {
		a := p.args(2, 2)
		return func() Value {
			n, c := a[0]().int(), a[1]()
			r := ""
			if c.T == '$' {
				if c.S == "" {
					fail(5)
				}
				r = string([]rune(c.S)[:1])
			} else {
				r = string(rune(c.int()))
			}
			return strVal(strings.Repeat(r, clampLen(n, 32767)))
		}
	}
	a := p.args(1, 1)[0]
	return func() Value {
		v := a()
		switch name {
		case "STR$":
			return strVal(strings.TrimSuffix(display(coerce(v, v.T)), " "))
		case "CHR$":
			return strVal(string(rune(v.int())))
		case "SPACE$":
			return strVal(strings.Repeat(" ", clampLen(v.int(), 32767)))
		case "HEX$":
			return strVal(strings.ToUpper(strconv.FormatUint(uint64(uint16(v.int())), 16)))
		}
		return strVal(strconv.FormatUint(uint64(uint16(v.int())), 8))
	}
}

// systemFunction compiles functions that look at the machine.
func (p *parser) systemFunction(name string) expr {
	m := p.m
	switch name {
	case "INKEY$":
		return func() Value { return strVal(m.inkey()) }
	case "CSRLIN":
		return func() Value { _, y := m.Screen.Cursor(); return intVal(y) }
	case "ERR":
		return func() Value { return intVal(m.errCode) }
	case "ERL":
		return func() Value { return sngVal(float64(m.errLine)) }
	case "TIME$":
		return func() Value { return strVal(time.Now().Add(m.clock).Format("15:04:05")) }
	case "DATE$":
		return func() Value { return strVal(time.Now().Format("06/01/02")) }
	case "TIMER":
		return func() Value { return sngVal(float64(time.Since(m.start).Milliseconds()) / 1000) }
	case "POS":
		p.args(1, 1)
		return func() Value { x, _ := m.Screen.Cursor(); return intVal(x) }
	case "FRE":
		p.args(1, 1)
		return func() Value { return sngVal(524288) }
	case "EOF", "LOF":
		a := p.args(1, 1)[0]
		return func() Value {
			f := m.file(a().int())
			if name == "LOF" {
				return sngVal(float64(f.size()))
			}
			return boolVal(f.eof())
		}
	case "INPUT$":
		a := p.args(1, 1)[0]
		return func() Value {
			s := ""
			for n := a().int(); n > 0; n-- {
				s += string(m.waitKey().R)
			}
			return strVal(s)
		}
	}
	return nil
}

func (p *parser) pointFunction() expr {
	a := p.args(2, 2)
	m := p.m
	return func() Value {
		x, y := m.view.toScreen(a[0]().num(), a[1]().num())
		m.Screen.mu.Lock()
		defer m.Screen.mu.Unlock()
		return intVal(m.Screen.pixel(x, y))
	}
}

func (p *parser) fnCall(name string) expr {
	var args []expr
	if p.is("(") {
		args = p.args(1, 8)
	}
	m := p.m
	key, _ := m.varType(name)
	return func() Value {
		f := m.fns[key]
		if f == nil {
			fail(18)
		}
		if len(args) != len(f.params) {
			fail(5)
		}
		vals := make([]Value, len(args))
		for i, a := range args {
			vals[i] = a()
		}
		saved := make([]*Value, len(args))
		for i, n := range f.params {
			saved[i] = m.vars[n]
			v := coerce(vals[i], n[len(n)-1])
			m.vars[n] = &v
		}
		m.depth++
		if m.depth > 100 {
			fail(7)
		}
		defer func() {
			m.depth--
			for i, n := range f.params {
				if saved[i] == nil {
					delete(m.vars, n)
				} else {
					m.vars[n] = saved[i]
				}
			}
		}()
		_, t := m.varType(name)
		return coerce(f.body(), t)
	}
}

// function compiles a built-in call, or returns nil if name is not a function.
func (p *parser) function(name string) expr {
	if f := functions[name]; f != nil {
		return f(p)
	}
	if _, ok := mathFns[name]; ok {
		return p.mathFunction(name)
	}
	switch name {
	case "SGN", "CINT", "CSNG", "CDBL", "LEN", "ASC", "VAL":
		return p.numberFunction(name)
	case "LEFT$", "RIGHT$", "MID$":
		return p.substringFunction(name)
	case "STRING$", "STR$", "CHR$", "SPACE$", "HEX$", "OCT$":
		return p.stringFunction(name)
	case "INKEY$", "CSRLIN", "ERR", "ERL", "TIME$", "DATE$", "TIMER", "POS", "FRE", "EOF", "LOF", "INPUT$":
		return p.systemFunction(name)
	case "RND":
		return p.rndFunction()
	case "INSTR":
		return p.instrFunction()
	case "POINT":
		return p.pointFunction()
	}
	if strings.HasPrefix(name, "FN") && len(name) > 2 {
		return p.fnCall(name)
	}
	return nil
}

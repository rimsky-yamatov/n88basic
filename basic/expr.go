package basic

import (
	"strings"
)

var precedence = [][]string{
	{"IMP"}, {"EQV"}, {"XOR"}, {"OR"}, {"AND"}, nil /* NOT */, {"=", "<>", "<", ">", "<=", ">="},
	{"+", "-"}, {"MOD"}, {"\\"}, {"*", "/"},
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

var reserved = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields("AND AUTO BEEP CIRCLE CLEAR CLOSE CLS COLOR CONSOLE CONT DATA DEF DELETE DIM DRAW EDIT ELSE END EQV ERASE ERROR FILES FOR GOSUB GOTO IF IMP INPUT KEY KILL LET LINE LIST LOAD LOCATE MERGE MOD NEW NEXT NOT ON OPEN OPTION OR OUTPUT PAINT PLAY PRESET PRINT PSET PUT GET RANDOMIZE READ REM RENUM RESTORE RESUME RETURN ROLL RUN SAVE SCREEN STEP STOP SWAP SYSTEM THEN TO TROFF TRON VIEW WEND WHILE WIDTH WINDOW XOR") {
		m[w] = true
	}
	return m
}()

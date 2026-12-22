package basic

import (
	"math"
)

// Value is a BASIC value. T is the type suffix: '%', '!', '#' or '$'.
type Value struct {
	T byte
	N float64
	S string
}

func intVal(n int) Value { return Value{T: '%', N: float64(n)} }

func sngVal(n float64) Value { return Value{T: '!', N: n} }

func dblVal(n float64) Value { return Value{T: '#', N: n} }

func strVal(s string) Value { return Value{T: '$', S: s} }

func boolVal(b bool) Value {
	if b {
		return intVal(-1)
	}
	return intVal(0)
}

func (v Value) num() float64 {
	if v.T == '$' {
		fail(13)
	}
	return v.N
}

func (v Value) str() string {
	if v.T != '$' {
		fail(13)
	}
	return v.S
}

// round converts to an integer the way CINT does.
func (v Value) int() int {
	n := math.Floor(v.num() + 0.5)
	if n < math.MinInt32 || n > math.MaxInt32 {
		fail(6)
	}
	return int(n)
}

// coerce converts v to the variable type t.
func coerce(v Value, t byte) Value {
	if t == '$' {
		return strVal(v.str())
	}
	n := v.num()
	switch t {
	case '%':
		n = math.Floor(n + 0.5)
		if n < -32768 || n > 32767 {
			fail(6)
		}
	case '!':
		if math.Abs(n) > math.MaxFloat32 {
			fail(6)
		}
		n = float64(float32(n))
	}
	return Value{T: t, N: n}
}

// wider returns the result type of arithmetic between a and b.
func wider(a, b byte) byte {
	if a == '#' || b == '#' {
		return '#'
	}
	if a == '%' && b == '%' {
		return '%'
	}
	return '!'
}

func numResult(n float64, t byte) Value {
	if math.IsInf(n, 0) {
		fail(6)
	}
	if math.IsNaN(n) {
		fail(5)
	}
	if t == '%' && (n < -32768 || n > 32767 || n != math.Trunc(n)) {
		t = '!'
	}
	return Value{T: t, N: n}
}

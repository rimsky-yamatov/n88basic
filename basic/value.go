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

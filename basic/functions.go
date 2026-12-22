package basic

import (
	"math"
	"strings"
)

type userFn struct {
	params []string
	body   expr
}

var mathFns = map[string]func(float64) float64{
	"SIN": math.Sin, "COS": math.Cos, "TAN": math.Tan, "ATN": math.Atan, "EXP": math.Exp,
	"LOG": math.Log, "SQR": math.Sqrt, "INT": math.Floor, "FIX": math.Trunc, "ABS": math.Abs,
}

func clampLen(n, l int) int {
	if n < 0 {
		fail(5)
	}
	return min(n, l)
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

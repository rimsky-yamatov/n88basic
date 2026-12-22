package basic

import (
	"math"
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

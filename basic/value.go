package basic

import (
	"math"
	"strconv"
	"strings"
)

// Value is a BASIC value. T is the type suffix: '%', '!', '#' or '$'.
type Value struct {
	T byte
	N float64
	S string
}

func intVal(n int) Value     { return Value{T: '%', N: float64(n)} }
func sngVal(n float64) Value { return Value{T: '!', N: n} }
func dblVal(n float64) Value { return Value{T: '#', N: n} }
func strVal(s string) Value  { return Value{T: '$', S: s} }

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

// formatNumber formats a number without the sign padding added by PRINT.
func formatNumber(v Value) string {
	if v.N == 0 {
		return "0"
	}
	digits, exp := 7, "E"
	if v.T == '#' {
		digits, exp = 16, "D"
	}
	s := strconv.FormatFloat(v.N, 'e', digits-1, 64)
	mant, es, _ := strings.Cut(s, "e")
	e, _ := strconv.Atoi(es)
	if e >= -7 && e < digits {
		r, _ := strconv.ParseFloat(s, 64)
		out := strconv.FormatFloat(r, 'f', -1, 64)
		if strings.HasPrefix(out, "0.") {
			out = out[1:]
		} else if strings.HasPrefix(out, "-0.") {
			out = "-" + out[2:]
		}
		return out
	}
	if strings.Contains(mant, ".") {
		mant = strings.TrimRight(strings.TrimRight(mant, "0"), ".")
	}
	sg := "+"
	if e < 0 {
		sg, e = "-", -e
	}
	es = strconv.Itoa(e)
	if len(es) < 2 {
		es = "0" + es
	}
	return mant + exp + sg + es
}

// display is the text PRINT writes for v.
func display(v Value) string {
	if v.T == '$' {
		return v.S
	}
	s := formatNumber(v)
	if v.N >= 0 {
		s = " " + s
	}
	return s + " "
}

// parseNumber reads a leading number as VAL does and reports how many bytes it used.
func parseNumber(s string) (Value, int) {
	if len(s) > 1 && s[0] == '&' {
		base, i := 8, 1
		switch s[1] {
		case 'H', 'h':
			base, i = 16, 2
		case 'O', 'o':
			i = 2
		}
		j := i
		for j < len(s) && strings.IndexByte("0123456789ABCDEF"[:base], upperByte(s[j])) >= 0 {
			j++
		}
		n, err := strconv.ParseUint(s[i:j], base, 17)
		if err != nil {
			return intVal(0), j
		}
		return intVal(int(int16(n))), j
	}
	i, mantissa := 0, 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	dot := false
	for i < len(s) && (isDigit(s[i]) || s[i] == '.' && !dot) {
		if s[i] == '.' {
			dot = true
		} else {
			mantissa++
		}
		i++
	}
	if mantissa == 0 {
		return intVal(0), 0
	}
	t := byte('!')
	end := i
	if i < len(s) && strings.IndexByte("EeDd", s[i]) >= 0 {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		k := j
		for k < len(s) && isDigit(s[k]) {
			k++
		}
		if k > j {
			if upperByte(s[i]) == 'D' {
				t = '#'
			}
			end = k
		}
	}
	n, _ := strconv.ParseFloat(strings.NewReplacer("D", "E", "d", "e").Replace(s[:end]), 64)
	if mantissa > 7 {
		t = '#'
	}
	if end < len(s) && strings.IndexByte("%!#", s[end]) >= 0 {
		t = s[end]
		end++
	} else if t == '!' && !dot && n == math.Trunc(n) && math.Abs(n) <= 32767 {
		t = '%'
	}
	return Value{T: t, N: n}, end
}

func isDigit(c byte) bool  { return c >= '0' && c <= '9' }
func isLetter(c byte) bool { return c|0x20 >= 'a' && c|0x20 <= 'z' }

func upperByte(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - 32
	}
	return c
}

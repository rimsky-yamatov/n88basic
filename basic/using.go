package basic

import (
	"math"
	"strconv"
	"strings"
)

// usingField formats values for one field of a PRINT USING format.
type usingField func(Value) string

type usingPart struct {
	literal string
	field   usingField
}

func group(digits string) string {
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}
	return digits
}

// numericField builds a formatter for a specification such as "**$#,###.##-".
func numericField(spec string) usingField {
	plus := strings.HasPrefix(spec, "+")
	trailPlus := len(spec) > 1 && strings.HasSuffix(spec, "+")
	trailMinus := strings.HasSuffix(spec, "-")
	stars := strings.Contains(spec, "**")
	dollar := strings.Contains(spec, "$")
	comma := strings.Contains(spec, ",")
	power := strings.Contains(spec, "^^^^")
	decimals := -1
	if i := strings.IndexByte(spec, '.'); i >= 0 {
		decimals = 0
		for _, c := range spec[i+1:] {
			if c != '#' {
				break
			}
			decimals++
		}
	}
	width := len(spec)
	return func(v Value) string {
		x := v.num()
		neg := x < 0
		x = math.Abs(x)
		var body string
		if power {
			body = strconv.FormatFloat(x, 'E', max(decimals, 0), 64)
		} else {
			body = strconv.FormatFloat(x, 'f', max(decimals, 0), 64)
			whole, frac, _ := strings.Cut(body, ".")
			if comma {
				whole = group(whole)
			}
			body = whole
			if decimals >= 0 {
				body += "." + frac
			}
		}
		if dollar {
			body = "$" + body
		}
		switch {
		case plus || trailPlus:
			sg := "+"
			if neg {
				sg = "-"
			}
			if plus {
				body = sg + body
			} else {
				body += sg
			}
		case trailMinus:
			if neg {
				body += "-"
			} else {
				body += " "
			}
		case neg:
			body = "-" + body
		}
		if len(body) > width {
			return "%" + body
		}
		pad := " "
		if stars {
			pad = "*"
		}
		return strings.Repeat(pad, width-len(body)) + body
	}
}

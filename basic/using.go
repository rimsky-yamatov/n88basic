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

// fieldAt recognizes a field at the start of f and returns its length.
func fieldAt(f []rune) (usingField, int) {
	switch f[0] {
	case '!':
		return func(v Value) string { return string([]rune(v.str() + " ")[:1]) }, 1
	case '@':
		return func(v Value) string { return v.str() }, 1
	case '&':
		n := 1
		for n < len(f) && f[n] == ' ' {
			n++
		}
		if n < len(f) && f[n] == '&' {
			w := n + 1
			return func(v Value) string { return string([]rune(v.str() + strings.Repeat(" ", w))[:w]) }, w
		}
		return nil, 0
	}
	s := string(f)
	n := 0
	for _, prefix := range []string{"**$", "**", "$$", "+#", "#", ".#"} {
		if strings.HasPrefix(s, prefix) {
			n = len(prefix)
			break
		}
	}
	if n == 0 {
		return nil, 0
	}
	for n < len(s) && strings.IndexByte("#.,", s[n]) >= 0 {
		n++
	}
	if strings.HasPrefix(s[n:], "^^^^") {
		n += 4
	}
	if n < len(s) && (s[n] == '-' || s[n] == '+') {
		n++
	}
	return numericField(s[:n]), n
}

func parseUsing(format string) []usingPart {
	var parts []usingPart
	f := []rune(format)
	lit := ""
	for i := 0; i < len(f); {
		if f[i] == '_' && i+1 < len(f) {
			lit += string(f[i+1])
			i += 2
			continue
		}
		if field, n := fieldAt(f[i:]); field != nil {
			parts = append(parts, usingPart{lit, field})
			lit, i = "", i+n
			continue
		}
		lit += string(f[i])
		i++
	}
	return append(parts, usingPart{literal: lit})
}

func (p *parser) printUsing(out func() writer) {
	format := p.expression()
	if !p.accept(";") {
		p.expect(",")
	}
	var args []expr
	newline := true
	for !p.atEnd() {
		args = append(args, p.expression())
		newline = !p.accept(";") && !p.accept(",")
	}
	p.emit(func() {
		parts := parseUsing(format().str())
		if len(parts) < 2 {
			fail(5)
		}
		w, i := out(), 0
		for _, a := range args {
			if i == len(parts)-1 {
				w.write(parts[i].literal)
				i = 0
			}
			w.write(parts[i].literal + parts[i].field(a()))
			i++
		}
		if i == len(parts)-1 {
			w.write(parts[i].literal)
		}
		if newline {
			w.write("\n")
		}
	})
}

package basic

import (
	"strings"
)

type kind int

const (
	tEOL kind = iota
	tNum
	tStr
	tWord // identifier or keyword, upper case
	tOp
	tRaw // text of DATA or a comment
)

type token struct {
	k   kind
	s   string
	val Value
}

// normalize upper-cases a program line outside strings, comments and DATA, as LIST shows it.
func normalize(line string) string {
	var out strings.Builder
	inStr, data := false, false
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case c == '"':
			inStr = !inStr
		case inStr:
		case c == '\'':
			out.WriteString(line[i:])
			return out.String()
		case c == ':':
			data = false
		case data:
		case c == '?':
			out.WriteString("PRINT")
			if i+1 < len(line) && line[i+1] != ' ' {
				out.WriteByte(' ')
			}
			continue
		case isLetter(c):
			j := i
			for j < len(line) && (isLetter(line[j]) || isDigit(line[j]) || line[j] == '.') {
				j++
			}
			w := strings.ToUpper(line[i:j])
			out.WriteString(w)
			i = j - 1
			if w == "REM" {
				out.WriteString(line[j:])
				return out.String()
			}
			data = w == "DATA"
			continue
		}
		out.WriteByte(c)
	}
	return out.String()
}

func lexString(src string, i int) (token, int) {
	j := strings.IndexByte(src[i+1:], '"')
	if j < 0 {
		return token{k: tStr, s: src[i+1:]}, len(src)
	}
	return token{k: tStr, s: src[i+1 : i+1+j]}, i + j + 2
}

func lexWord(src string, i int) (token, int) {
	j := i
	for j < len(src) && (isLetter(src[j]) || isDigit(src[j]) || src[j] == '.') {
		j++
	}
	if j < len(src) && strings.IndexByte("$%!#", src[j]) >= 0 {
		j++
	}
	return token{k: tWord, s: strings.ToUpper(src[i:j])}, j
}

// rawData returns the DATA text up to an unquoted colon.
func rawData(src string, i int) (token, int) {
	quoted := false
	j := i
	for ; j < len(src) && (quoted || src[j] != ':'); j++ {
		if src[j] == '"' {
			quoted = !quoted
		}
	}
	return token{k: tRaw, s: src[i:j]}, j
}

// lex splits a line into tokens.
func lex(src string) []token {
	var ts []token
	for i := 0; i < len(src); {
		c := src[i]
		var t token
		switch {
		case c == ' ' || c == '\t':
			i++
			continue
		case c == '\'':
			return append(ts, token{k: tOp, s: "'"}, token{k: tEOL})
		case c == '"':
			t, i = lexString(src, i)
		case isDigit(c) || c == '.' || c == '&':
			v, n := parseNumber(src[i:])
			if n == 0 {
				fail(2)
			}
			t, i = token{k: tNum, s: src[i : i+n], val: v}, i+n
		case isLetter(c):
			t, i = lexWord(src, i)
			if t.s == "REM" {
				return append(ts, t, token{k: tEOL})
			}
			if t.s == "DATA" {
				var d token
				d, i = rawData(src, i)
				ts = append(ts, t, d)
				continue
			}
		default:
			n := 1
			if i+1 < len(src) {
				switch src[i : i+2] {
				case "<=", ">=", "<>", "=<", "=>", "><":
					n = 2
				}
			}
			s := src[i : i+n]
			switch s {
			case "=<":
				s = "<="
			case "=>":
				s = ">="
			case "><":
				s = "<>"
			}
			t, i = token{k: tOp, s: s}, i+n
		}
		ts = append(ts, t)
	}
	return append(ts, token{k: tEOL})
}

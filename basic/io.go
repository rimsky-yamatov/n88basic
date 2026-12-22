package basic

import (
	"strings"
)

// writer is the destination of PRINT: the screen or a file.
type writer struct {
	write  func(string)
	column func() int
	width  func() int
}

func (m *Machine) screenWriter() writer {
	return writer{
		write:  m.Screen.Print,
		column: func() int { x, _ := m.Screen.Cursor(); return x },
		width:  func() int { m.Screen.mu.Lock(); defer m.Screen.mu.Unlock(); return m.Screen.cols },
	}
}

// fileNumber parses an optional "#n," prefix.
func (p *parser) fileNumber() expr {
	if !p.accept("#") {
		return nil
	}
	n := p.expression()
	p.expect(",")
	return n
}

func textWidth(s string) int {
	n := 0
	for _, r := range s {
		n += runeWidth(r)
	}
	return n
}

// printItem returns the action for one PRINT item.
func (p *parser) printItem() func(writer) {
	switch {
	case p.accept(","):
		return func(w writer) {
			col := w.column()
			next := (col/14 + 1) * 14
			if next+14 > w.width() {
				w.write("\n")
				return
			}
			w.write(strings.Repeat(" ", next-col))
		}
	case p.is("TAB") || p.is("SPC"):
		tab := p.next().s == "TAB"
		a := p.args(1, 1)[0]
		return func(w writer) {
			n := max(a().int(), 0)
			if tab {
				if w.column() > n {
					w.write("\n")
				}
				n -= w.column()
			}
			w.write(strings.Repeat(" ", max(n, 0)))
		}
	}
	e := p.expression()
	return func(w writer) {
		v := e()
		s := display(v)
		if col := w.column(); col > 0 && v.T != '$' && col+textWidth(s)-1 > w.width() {
			w.write("\n")
		}
		w.write(s)
	}
}

func (p *parser) printTo(out func() writer) {
	if p.accept("USING") {
		p.printUsing(out)
		return
	}
	var items []func(writer)
	newline := true
	for !p.atEnd() {
		if p.accept(";") {
			newline = false
			continue
		}
		newline = !p.is(",")
		items = append(items, p.printItem())
	}
	p.emit(func() {
		w := out()
		for _, it := range items {
			it(w)
		}
		if newline {
			w.write("\n")
		}
	})
}

func (p *parser) printStmt() {
	m := p.m
	if n := p.fileNumber(); n != nil {
		p.printTo(func() writer { return m.file(n().int()).writer() })
		return
	}
	p.printTo(m.screenWriter)
}

func init() { statements["PRINT"] = (*parser).printStmt }

func init() { statements["LPRINT"] = (*parser).printStmt }

func (p *parser) writeStmt() {
	m := p.m
	n := p.fileNumber()
	var items []expr
	for !p.atEnd() {
		items = append(items, p.expression())
		if !p.accept(",") && !p.accept(";") {
			break
		}
	}
	p.emit(func() {
		parts := make([]string, len(items))
		for i, e := range items {
			if v := e(); v.T == '$' {
				parts[i] = "\"" + v.S + "\""
			} else {
				parts[i] = formatNumber(v)
			}
		}
		w := m.screenWriter()
		if n != nil {
			w = m.file(n().int()).writer()
		}
		w.write(strings.Join(parts, ",") + "\n")
	})
}

func init() { statements["WRITE"] = (*parser).writeStmt }

// splitInput splits comma separated input, honoring quotes.
func splitInput(s string) []dataItem {
	var out []dataItem
	for {
		s = strings.TrimLeft(s, " ")
		if strings.HasPrefix(s, "\"") {
			item, rest, _ := strings.Cut(s[1:], "\"")
			out = append(out, dataItem{item, true})
			_, after, more := strings.Cut(rest, ",")
			if !more {
				return out
			}
			s = after
			continue
		}
		item, rest, more := strings.Cut(s, ",")
		out = append(out, dataItem{strings.TrimRight(item, " "), false})
		if !more {
			return out
		}
		s = rest
	}
}

// store assigns typed input to the references, reporting success.
func store(refs []ref, items []dataItem) bool {
	if len(items) != len(refs) {
		return false
	}
	vals := make([]Value, len(refs))
	for i, r := range refs {
		if t := r().T; t == '$' {
			vals[i] = strVal(items[i].s)
		} else {
			n, used := parseNumber(items[i].s)
			if used != len(items[i].s) {
				return false
			}
			vals[i] = coerce(n, t)
		}
	}
	for i, r := range refs {
		assign(r, vals[i])
	}
	return true
}

// prompt parses the optional prompt string of INPUT.
func (p *parser) prompt() (string, bool) {
	p.accept(";")
	if p.peek().k != tStr {
		return "", true
	}
	s := p.next().s
	if p.accept(",") {
		return s, false
	}
	p.expect(";")
	return s, true
}

func (p *parser) inputStmt() {
	m := p.m
	n := p.fileNumber()
	text, question := p.prompt()
	refs := []ref{p.reference()}
	for p.accept(",") {
		refs = append(refs, p.reference())
	}
	if question {
		text += "? "
	}
	p.emit(func() {
		if n != nil {
			f := m.file(n().int())
			for _, r := range refs {
				v := r()
				if !store([]ref{r}, []dataItem{{s: f.field(v.T == '$')}}) {
					fail(13)
				}
			}
			return
		}
		for {
			m.Screen.Print(text)
			if store(refs, splitInput(m.readLine())) {
				return
			}
			m.Screen.Print("?Redo from start\n")
		}
	})
}

func init() { statements["INPUT"] = (*parser).inputStmt }

func (p *parser) lineInput() {
	m := p.m
	n := p.fileNumber()
	text, _ := p.prompt()
	r := p.reference()
	p.emit(func() {
		if n != nil {
			assign(r, strVal(m.file(n().int()).line()))
			return
		}
		m.Screen.Print(text)
		assign(r, strVal(m.readLine()))
	})
}

package basic

// lineRef parses a line number or "." for the current line.
func (p *parser) lineRef() (int, bool) {
	if t := p.peek(); t.k == tNum {
		p.next()
		if t.s == "." {
			return p.m.lastLine, true
		}
		return int(t.val.N), true
	}
	return 0, false
}

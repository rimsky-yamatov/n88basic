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

// lineRange parses "a", "a-", "-b" or "a-b".
func (p *parser) lineRange() (int, int) {
	lo, hi := 0, 65529
	a, ok := p.lineRef()
	if ok {
		lo, hi = a, a
	}
	if p.accept("-") || p.accept(",") {
		hi = 65529
		if b, ok := p.lineRef(); ok {
			hi = b
		}
	}
	return lo, hi
}

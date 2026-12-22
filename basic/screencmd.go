package basic

func (p *parser) clsStmt() {
	m := p.m
	e := p.optional()
	p.emit(func() {
		n := evalOr(e, 1)
		if n&1 != 0 {
			m.Screen.ClearText()
		}
		if n&2 != 0 {
			m.clearGraphics()
		}
	})
}

func init() { statements["CLS"] = (*parser).clsStmt }

func (p *parser) locateStmt() {
	m := p.m
	a := p.list(3)
	p.emit(func() {
		x, y := m.Screen.Cursor()
		x, y = evalOr(a[0], x), evalOr(a[1], y)
		if x < 0 || x > 79 || y < 0 || y >= rows {
			fail(5)
		}
		m.Screen.Locate(x, y)
	})
}

func init() { statements["LOCATE"] = (*parser).locateStmt }

func paletteColor(code int) [3]uint8 {
	if code < 0 || code > 0xfff {
		fail(5)
	}
	if code < 8 {
		return defaultPalette[code]
	}
	return [3]uint8{uint8(code >> 4 & 15 * 17), uint8(code >> 8 * 17), uint8(code & 15 * 17)}
}

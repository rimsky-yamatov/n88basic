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

func (p *parser) colorStmt() {
	m := p.m
	s := m.Screen
	if p.accept("=") {
		a := p.args(2, 2)
		p.emit(func() {
			n, c := a[0]().int(), paletteColor(a[1]().int())
			if n < 0 || n > 7 {
				fail(5)
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			s.palette[n] = c
		})
		return
	}
	a := p.list(4)
	p.emit(func() {
		fg, bg, gfg := evalOr(a[0], -1), evalOr(a[1], -1), evalOr(a[3], -1)
		if fg > 7 || bg > 7 || gfg > 7 {
			fail(5)
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if fg >= 0 {
			s.fg, s.gfg = uint8(fg), uint8(fg)
		}
		if bg >= 0 {
			s.bg = uint8(bg)
		}
		if gfg >= 0 {
			s.gfg = uint8(gfg)
		}
	})
}

func init() { statements["COLOR"] = (*parser).colorStmt }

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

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

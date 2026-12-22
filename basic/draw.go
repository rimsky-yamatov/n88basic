package basic

type point func() (float64, float64)

// coordinate parses [STEP](x, y), relative to the last point when STEP is given.
func (p *parser) coordinate() point {
	m := p.m
	step := p.accept("STEP")
	a := p.args(2, 2)
	return func() (float64, float64) {
		x, y := a[0]().num(), a[1]().num()
		if step {
			x, y = x+m.lastX, y+m.lastY
		}
		m.lastX, m.lastY = x, y
		return x, y
	}
}

func (m *Machine) device(pt point) (int, int) {
	return m.view.toScreen(pt())
}

func (m *Machine) graphicColor(e expr) uint8 {
	c := evalOr(e, -1)
	if c < 0 {
		return m.Screen.gfg
	}
	if c > 7 {
		fail(5)
	}
	return uint8(c)
}

// draw runs f with the screen locked.
func (m *Machine) draw(f func(s *Screen, clip rect)) {
	s := m.Screen
	s.mu.Lock()
	defer s.mu.Unlock()
	f(s, m.view.clip)
}

func (m *Machine) clearGraphics() {
	m.draw(func(s *Screen, c rect) { s.fillBox(c, c.x0, c.y0, c.x1, c.y1, 0) })
}

func (p *parser) dot(preset bool) {
	m := p.m
	pt := p.coordinate()
	var color expr
	if p.accept(",") {
		color = p.expression()
	}
	p.emit(func() {
		x, y := m.device(pt)
		c := m.graphicColor(color)
		if preset && color == nil {
			c = 0
		}
		m.draw(func(s *Screen, clip rect) { s.plot(clip, x, y, c) })
	})
}

func init() { statements["PSET"] = func(p *parser) { p.dot(false) } }

func init() { statements["PRESET"] = func(p *parser) { p.dot(true) } }

// picture is a block saved by GET@ and kept on the array.
type picture struct {
	w, h int
	pix  []uint8
}

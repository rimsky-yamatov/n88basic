package basic

import "fmt"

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

// setMode selects 640x200 (SCREEN 0 and 1) or 640x400 graphics.
func (m *Machine) setMode(mode int) {
	if mode < 0 || mode > 3 {
		fail(5)
	}
	s := m.Screen
	s.mu.Lock()
	s.gh = 400
	if mode < 2 {
		s.gh = 200
	}
	s.gfx = [ScreenW * ScreenH]uint8{}
	clip := s.fullClip()
	s.mu.Unlock()
	m.view = view{clip: clip}
}

func (p *parser) screenStmt() {
	m := p.m
	a := p.list(4)
	p.emit(func() {
		if a[0] != nil {
			m.setMode(a[0]().int())
		}
	})
}

func init() { statements["SCREEN"] = (*parser).screenStmt }

func (p *parser) widthStmt() {
	m := p.m
	a := p.list(2)
	p.emit(func() {
		cols := evalOr(a[0], 80)
		if cols != 80 && cols != 40 {
			fail(5)
		}
		s := m.Screen
		s.mu.Lock()
		defer s.mu.Unlock()
		s.cols = cols
		s.clearText()
	})
}

func init() { statements["WIDTH"] = (*parser).widthStmt }

func (p *parser) consoleStmt() {
	m := p.m
	a := p.list(4)
	p.emit(func() {
		s := m.Screen
		s.mu.Lock()
		defer s.mu.Unlock()
		if a[2] != nil {
			s.showKeys = a[2]().int() != 0
		}
		top, height := evalOr(a[0], s.top), evalOr(a[1], s.height)
		if top < 0 || top >= rows || height < 1 {
			fail(5)
		}
		limit := rows - top
		if s.showKeys {
			limit--
		}
		s.top, s.height = top, max(1, min(height, limit))
		s.cy = max(s.top, min(s.cy, s.top+s.height-1))
	})
}

func init() { statements["CONSOLE"] = (*parser).consoleStmt }

func (p *parser) keyStmt() {
	m := p.m
	if p.is("ON") || p.is("OFF") || p.is("STOP") {
		p.next() // KEY ON/OFF: show or hide the key guide
		show := p.ts[p.pos-1].s == "ON"
		p.emit(func() {
			m.Screen.mu.Lock()
			defer m.Screen.mu.Unlock()
			m.Screen.showKeys = show
		})
		return
	}
	if p.is("(") {
		n := p.args(1, 1)[0]
		p.switchEvent(func() int {
			i := n().int()
			if i < 1 || i > 10 {
				fail(5)
			}
			return i
		})
		return
	}
	if p.accept("LIST") {
		p.emit(func() {
			for i, k := range m.Screen.keys {
				m.Screen.Print(fmt.Sprintf("F%-2d %q\n", i+1, k))
			}
		})
		return
	}
	n := p.expression()
	p.expect(",")
	v := p.expression()
	p.emit(func() {
		i, s := n().int(), v().str()
		if i < 1 || i > 10 {
			fail(5)
		}
		m.Screen.mu.Lock()
		defer m.Screen.mu.Unlock()
		m.Screen.keys[i-1] = s
	})
}

func init() { statements["KEY"] = (*parser).keyStmt }

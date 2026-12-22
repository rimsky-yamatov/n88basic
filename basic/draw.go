package basic

import (
	"math"
	"strconv"
	"strings"
)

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

func (p *parser) lineStmt() {
	m := p.m
	if p.accept("INPUT") {
		p.lineInput()
		return
	}
	var from point
	if !p.is("-") {
		from = p.coordinate()
	}
	p.expect("-")
	to := p.coordinate()
	var color, style expr
	shape := ""
	if p.accept(",") {
		color = p.optional()
		if p.accept(",") {
			if p.is("B") || p.is("BF") {
				shape = p.next().s
			}
			if p.accept(",") {
				style = p.expression()
			}
		}
	}
	p.emit(func() {
		var x0, y0 int
		if from != nil {
			x0, y0 = m.device(from)
		} else {
			x0, y0 = m.view.toScreen(m.lastX, m.lastY)
		}
		x1, y1 := m.device(to)
		c, pattern := m.graphicColor(color), uint16(0xffff)
		if style != nil {
			pattern = uint16(style().int())
		}
		m.draw(func(s *Screen, clip rect) {
			switch shape {
			case "B":
				s.box(clip, x0, y0, x1, y1, c, pattern)
			case "BF":
				s.fillBox(clip, x0, y0, x1, y1, c)
			default:
				s.line(clip, x0, y0, x1, y1, c, pattern)
			}
		})
	})
}

func init() { statements["LINE"] = (*parser).lineStmt }

func (p *parser) circleStmt() {
	m := p.m
	center := p.coordinate()
	p.expect(",")
	radius := p.expression()
	var a [4]expr // color, start, end, aspect
	var fill bool
	var fillColor expr
	for i := 0; i < 5 && p.accept(","); i++ {
		if i == 4 {
			p.expect("F")
			fill = true
			if p.accept(",") {
				fillColor = p.expression()
			}
			break
		}
		a[i] = p.optional()
	}
	p.emit(func() {
		x, y := m.device(center)
		r, c := radius().num(), m.graphicColor(a[0])
		if m.view.hasWindow {
			r *= float64(m.view.clip.x1-m.view.clip.x0) / (m.view.wx1 - m.view.wx0)
		}
		start, end, aspect := 0.0, 2*math.Pi, float64(m.Screen.gh)/400
		if a[1] != nil {
			start = a[1]().num()
		}
		if a[2] != nil {
			end = a[2]().num()
		}
		if a[3] != nil {
			aspect = a[3]().num()
		}
		if r < 0 || r > 10000 || aspect < 0 || math.Abs(start) > 2*math.Pi+0.01 || math.Abs(end) > 2*math.Pi+0.01 {
			fail(5)
		}
		inner := c
		if fillColor != nil {
			inner = m.graphicColor(fillColor)
		}
		m.draw(func(s *Screen, clip rect) {
			if fill {
				s.circle(clip, x, y, r, inner, start, end, aspect, true)
			}
			s.circle(clip, x, y, r, c, start, end, aspect, false)
		})
	})
}

func init() { statements["CIRCLE"] = (*parser).circleStmt }

func (p *parser) paintStmt() {
	m := p.m
	pt := p.coordinate()
	var a []expr
	if p.accept(",") {
		a = p.list(2)
	}
	a = append(a, nil, nil)
	p.emit(func() {
		x, y := m.device(pt)
		c := m.graphicColor(a[0])
		border := c
		if a[1] != nil {
			border = m.graphicColor(a[1])
		}
		m.draw(func(s *Screen, clip rect) { s.paint(clip, x, y, c, border) })
	})
}

func init() { statements["PAINT"] = (*parser).paintStmt }

// picture is a block saved by GET@ and kept on the array.
type picture struct {
	w, h int
	pix  []uint8
}

func (p *parser) arrayName() string {
	t := p.next()
	if t.k != tWord {
		fail(2)
	}
	name, _ := p.m.varType(t.s)
	return name
}

func (p *parser) getStmt() {
	m := p.m
	if !p.accept("@") && !p.is("(") && !p.is("STEP") {
		p.recordIO(false)
		return
	}
	a := p.coordinate()
	p.expect("-")
	b := p.coordinate()
	p.expect(",")
	name := p.arrayName()
	p.emit(func() {
		x0, y0 := m.device(a)
		x1, y1 := m.device(b)
		arr := m.arrays[name]
		if arr == nil || x1 < x0 || y1 < y0 || x1-x0 >= ScreenW || y1-y0 >= ScreenH {
			fail(5)
		}
		img := &picture{w: x1 - x0 + 1, h: y1 - y0 + 1}
		m.draw(func(s *Screen, _ rect) {
			for y := y0; y <= y1; y++ {
				for x := x0; x <= x1; x++ {
					img.pix = append(img.pix, uint8(max(s.pixel(x, y), 0)))
				}
			}
		})
		arr.img = img
	})
}

func init() { statements["GET"] = (*parser).getStmt }

func combine(mode string, old, new uint8) uint8 {
	switch mode {
	case "PRESET":
		return 7 ^ new
	case "XOR":
		return old ^ new
	case "OR":
		return old | new
	case "AND":
		return old & new
	}
	return new
}

func (p *parser) putStmt() {
	m := p.m
	if !p.accept("@") && !p.is("(") && !p.is("STEP") {
		p.recordIO(true)
		return
	}
	at := p.coordinate()
	p.expect(",")
	name := p.arrayName()
	mode := "XOR"
	if p.accept(",") {
		mode = p.next().s
	}
	p.emit(func() {
		x0, y0 := m.device(at)
		arr := m.arrays[name]
		if arr == nil || arr.img == nil {
			fail(5)
		}
		img := arr.img
		m.draw(func(s *Screen, clip rect) {
			for i, c := range img.pix {
				x, y := x0+i%img.w, y0+i/img.w
				if old := s.pixel(x, y); old >= 0 {
					s.plot(clip, x, y, combine(mode, uint8(old), c))
				}
			}
		})
	})
}

func init() { statements["PUT"] = (*parser).putStmt }

func (p *parser) rollStmt() {
	m := p.m
	a := p.list(2)
	p.emit(func() {
		dy, dx := evalOr(a[0], 0), evalOr(a[1], 0)
		m.draw(func(s *Screen, _ rect) { s.roll(dy, dx) })
	})
}

func init() { statements["ROLL"] = (*parser).rollStmt }

func (p *parser) viewStmt() {
	m := p.m
	relative := p.accept("SCREEN")
	if p.atEnd() {
		p.emit(func() { m.view.clip, m.view.screenRelative = m.Screen.fullClip(), false })
		return
	}
	a := p.args(2, 2)
	p.expect("-")
	b := p.args(2, 2)
	var opt []expr
	if p.accept(",") {
		opt = p.list(2)
	}
	opt = append(opt, nil, nil)
	p.emit(func() {
		r := rect{a[0]().int(), a[1]().int(), b[0]().int(), b[1]().int()}
		full := m.Screen.fullClip()
		if r.x0 < 0 || r.y0 < 0 || r.x1 > full.x1 || r.y1 > full.y1 || r.x0 >= r.x1 || r.y0 >= r.y1 {
			fail(5)
		}
		m.view.clip, m.view.screenRelative = r, relative
		m.draw(func(s *Screen, clip rect) {
			if opt[0] != nil {
				s.fillBox(clip, r.x0, r.y0, r.x1, r.y1, m.graphicColor(opt[0]))
			}
			if opt[1] != nil {
				s.box(full, r.x0-1, r.y0-1, r.x1+1, r.y1+1, m.graphicColor(opt[1]), 0xffff)
			}
		})
	})
}

func init() { statements["VIEW"] = (*parser).viewStmt }

func (p *parser) windowStmt() {
	m := p.m
	if p.atEnd() {
		p.emit(func() { m.view.hasWindow = false })
		return
	}
	a := p.args(2, 2)
	p.expect("-")
	b := p.args(2, 2)
	p.emit(func() {
		v := &m.view
		v.wx0, v.wy0, v.wx1, v.wy1 = a[0]().num(), a[1]().num(), b[0]().num(), b[1]().num()
		if v.wx0 == v.wx1 || v.wy0 == v.wy1 {
			fail(5)
		}
		v.hasWindow = true
	})
}

func init() { statements["WINDOW"] = (*parser).windowStmt }

var drawDirections = map[byte][2]int{
	'U': {0, -1}, 'D': {0, 1}, 'L': {-1, 0}, 'R': {1, 0},
	'E': {1, -1}, 'F': {1, 1}, 'G': {-1, 1}, 'H': {-1, -1},
}

// turtle interprets the DRAW command language.
func (m *Machine) turtle(cmd string) {
	s := strings.ToUpper(strings.ReplaceAll(cmd, " ", ""))
	x, y := m.view.toScreen(m.lastX, m.lastY)
	color := m.Screen.gfg
	i := 0
	// Not parseNumber: in "R80D80" the D is a command, not an exponent.
	number := func(def int) int {
		j := i
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		for j < len(s) && isDigit(s[j]) {
			j++
		}
		n, err := strconv.Atoi(s[i:j])
		if err != nil {
			return def
		}
		i = j
		return max(-10000, min(n, 10000))
	}
	blind, stay := false, false
	for i < len(s) {
		c := s[i]
		i++
		nx, ny := x, y
		switch {
		case c == ';':
			continue
		case c == 'B':
			blind = true
			continue
		case c == 'N':
			stay = true
			continue
		case c == 'C':
			color = uint8(number(7) & 7)
			continue
		case c == 'M':
			rel := i < len(s) && (s[i] == '+' || s[i] == '-')
			a := number(0)
			if i >= len(s) || s[i] != ',' {
				fail(5)
			}
			i++
			b := number(0)
			if rel {
				nx, ny = x+a, y+b
			} else {
				nx, ny = a, b
			}
		default:
			d, ok := drawDirections[c]
			if !ok {
				fail(5)
			}
			n := number(1)
			nx, ny = x+d[0]*n, y+d[1]*n
		}
		if !blind {
			m.draw(func(sc *Screen, clip rect) { sc.line(clip, x, y, nx, ny, color, 0xffff) })
		}
		if !stay {
			x, y = nx, ny
			m.lastX, m.lastY = float64(x), float64(y)
		}
		blind, stay = false, false
	}
}

func (p *parser) drawStmt() {
	m := p.m
	e := p.expression()
	p.emit(func() { m.turtle(e().str()) })
}

func init() { statements["DRAW"] = (*parser).drawStmt }

package basic

import (
	"math"
)

type rect struct{ x0, y0, x1, y1 int }

// view is the VIEW/WINDOW coordinate state.
type view struct {
	clip           rect
	hasWindow      bool
	wx0, wy0       float64
	wx1, wy1       float64
	screenRelative bool
}

func (s *Screen) fullClip() rect { return rect{0, 0, ScreenW - 1, s.gh - 1} }

func (v *view) toScreen(x, y float64) (int, int) {
	c := v.clip
	if v.hasWindow {
		x = float64(c.x0) + (x-v.wx0)*float64(c.x1-c.x0)/(v.wx1-v.wx0)
		y = float64(c.y0) + (y-v.wy0)*float64(c.y1-c.y0)/(v.wy1-v.wy0)
	} else if !v.screenRelative {
		x, y = x+float64(c.x0), y+float64(c.y0)
	}
	return int(math.Floor(x + 0.5)), int(math.Floor(y + 0.5))
}

func (s *Screen) plot(c rect, x, y int, col uint8) {
	if x >= c.x0 && x <= c.x1 && y >= c.y0 && y <= c.y1 && x >= 0 && y >= 0 && x < ScreenW && y < ScreenH {
		s.gfx[y*ScreenW+x] = col
	}
}

func (s *Screen) pixel(x, y int) int {
	if x < 0 || y < 0 || x >= ScreenW || y >= s.gh {
		return -1
	}
	return int(s.gfx[y*ScreenW+x])
}

// line draws with a 16 bit line style pattern.
func (s *Screen) line(c rect, x0, y0, x1, y1 int, col uint8, style uint16) {
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := sign(x1-x0), sign(y1-y0)
	e := dx + dy
	for n := 0; n < 100000; n++ {
		if style&(0x8000>>(n%16)) != 0 {
			s.plot(c, x0, y0, col)
		}
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * e
		if e2 >= dy {
			e, x0 = e+dy, x0+sx
		}
		if e2 <= dx {
			e, y0 = e+dx, y0+sy
		}
	}
}

func abs(a int) int { return max(a, -a) }

func sign(a int) int {
	if a < 0 {
		return -1
	}
	if a > 0 {
		return 1
	}
	return 0
}

func (s *Screen) box(c rect, x0, y0, x1, y1 int, col uint8, style uint16) {
	s.line(c, x0, y0, x1, y0, col, style)
	s.line(c, x1, y0, x1, y1, col, style)
	s.line(c, x1, y1, x0, y1, col, style)
	s.line(c, x0, y1, x0, y0, col, style)
}

func (s *Screen) fillBox(c rect, x0, y0, x1, y1 int, col uint8) {
	x0, x1 = min(x0, x1), max(x0, x1)
	y0, y1 = min(y0, y1), max(y0, y1)
	for y := max(y0, c.y0); y <= min(y1, c.y1); y++ {
		for x := max(x0, c.x0); x <= min(x1, c.x1); x++ {
			s.plot(c, x, y, col)
		}
	}
}

// inArc reports whether angle a lies between from and to, counterclockwise.
func inArc(a, from, to float64) bool {
	if from <= to {
		return a >= from && a <= to
	}
	return a >= from || a <= to
}

// circle draws an ellipse or arc. Negative angles also draw the radius line.
func (s *Screen) circle(c rect, cx, cy int, r float64, col uint8, start, end, aspect float64, fill bool) {
	rx, ry := r, r*aspect
	if aspect > 1 {
		rx, ry = r/aspect, r
	}
	from, to := math.Abs(start), math.Abs(end)
	full := start == 0 && end >= 2*math.Pi-1e-9
	if fill && full {
		for dy := -int(ry); dy <= int(ry); dy++ {
			t := 1.0
			if ry > 0 {
				t = 1 - float64(dy*dy)/(ry*ry)
			}
			w := int(rx*math.Sqrt(math.Max(t, 0)) + 0.5)
			s.fillBox(c, cx-w, cy+dy, cx+w, cy+dy, col)
		}
		return
	}
	n := int(math.Min(math.Max(rx, ry)*8+8, 20000))
	for i := 0; i <= n; i++ {
		a := 2 * math.Pi * float64(i) / float64(n)
		if full || inArc(a, from, to) {
			s.plot(c, cx+int(math.Round(rx*math.Cos(a))), cy-int(math.Round(ry*math.Sin(a))), col)
		}
	}
	for _, a := range []float64{start, end} {
		if a < 0 {
			s.line(c, cx, cy, cx+int(math.Round(rx*math.Cos(-a))), cy-int(math.Round(ry*math.Sin(-a))), col, 0xffff)
		}
	}
}

// paint flood fills from (x, y) until reaching the border color.
func (s *Screen) paint(c rect, x, y int, col, border uint8) {
	open := func(x, y int) bool {
		if x < c.x0 || x > c.x1 || y < c.y0 || y > c.y1 {
			return false
		}
		p := s.pixel(x, y)
		return p >= 0 && p != int(border) && p != int(col)
	}
	stack := [][2]int{{x, y}}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		x, y := p[0], p[1]
		if !open(x, y) {
			continue
		}
		for open(x-1, y) {
			x--
		}
		for ; open(x, y); x++ {
			s.plot(c, x, y, col)
			for _, ny := range []int{y - 1, y + 1} {
				if open(x, ny) {
					stack = append(stack, [2]int{x, ny})
				}
			}
		}
	}
}

// roll scrolls the graphics plane up by dy dots and left by dx dots.
func (s *Screen) roll(dy, dx int) {
	old := s.gfx
	s.gfx = [ScreenW * ScreenH]uint8{}
	for y := 0; y < s.gh; y++ {
		for x := 0; x < ScreenW; x++ {
			sx, sy := x+dx, y+dy
			if sx >= 0 && sx < ScreenW && sy >= 0 && sy < s.gh {
				s.gfx[y*ScreenW+x] = old[sy*ScreenW+sx]
			}
		}
	}
}

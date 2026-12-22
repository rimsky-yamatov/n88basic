package basic

type rect struct{ x0, y0, x1, y1 int }

// view is the VIEW/WINDOW coordinate state.
type view struct {
	clip           rect
	hasWindow      bool
	wx0, wy0       float64
	wx1, wy1       float64
	screenRelative bool
}

func (s *Screen) plot(c rect, x, y int, col uint8) {
	if x >= c.x0 && x <= c.x1 && y >= c.y0 && y <= c.y1 && x >= 0 && y >= 0 && x < ScreenW && y < ScreenH {
		s.gfx[y*ScreenW+x] = col
	}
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

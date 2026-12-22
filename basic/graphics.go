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

package basic

type rect struct{ x0, y0, x1, y1 int }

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

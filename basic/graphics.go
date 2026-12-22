package basic

type rect struct{ x0, y0, x1, y1 int }

func abs(a int) int { return max(a, -a) }

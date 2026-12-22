package basic

// writer is the destination of PRINT: the screen or a file.
type writer struct {
	write  func(string)
	column func() int
	width  func() int
}

func textWidth(s string) int {
	n := 0
	for _, r := range s {
		n += runeWidth(r)
	}
	return n
}

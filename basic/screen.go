package basic

// ScreenW and ScreenH are the size of the emulated display in dots.
const (
	ScreenW = 640
	ScreenH = 400
	rows    = 25
)

type cell struct {
	r     rune // 0 is blank, -1 is the right half of a wide character
	color uint8
}

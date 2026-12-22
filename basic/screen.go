package basic

import (
	"sync"
)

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

var defaultPalette = [8][3]uint8{
	{0, 0, 0}, {0, 0, 255}, {255, 0, 0}, {255, 0, 255},
	{0, 255, 0}, {0, 255, 255}, {255, 255, 0}, {255, 255, 255},
}

// Screen holds the text and graphics planes. All exported methods are safe for concurrent use.
type Screen struct {
	mu       sync.Mutex
	cols     int
	text     [rows][80]cell
	wrap     [rows]bool // row continues on the next row
	cx, cy   int
	fg, bg   uint8
	gfg      uint8
	gfx      [ScreenW * ScreenH]uint8
	gh       int // graphics height: 200 or 400
	palette  [8][3]uint8
	top      int // scroll region
	height   int
	showKeys bool
	keys     [10]string
	cursorOn bool
}

// NewScreen returns a screen in the power-on state.
func NewScreen() *Screen {
	s := &Screen{}
	s.Reset()
	return s
}

// Reset restores the power-on state.
func (s *Screen) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cols, s.fg, s.bg, s.gfg, s.gh = 80, 7, 0, 7, 400
	s.palette = defaultPalette
	s.top, s.height, s.showKeys = 0, rows-1, true
	s.keys = [10]string{"load \"", "auto ", "go to ", "list ", "run\r", "save \"", "key ", "print ", "edit .\r", "cont\r"}
	s.clearText()
	s.gfx = [ScreenW * ScreenH]uint8{}
}

func (s *Screen) clearRow(y int) {
	for x := range s.text[y] {
		s.text[y][x] = cell{color: s.fg}
	}
	s.wrap[y] = false
}

func (s *Screen) clearText() {
	for y := s.top; y < s.top+s.height; y++ {
		s.clearRow(y)
	}
	s.cx, s.cy = 0, s.top
}

// ClearText clears the scroll region and homes the cursor.
func (s *Screen) ClearText() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clearText()
}

func (s *Screen) scroll() {
	end := s.top + s.height - 1
	for y := s.top; y < end; y++ {
		s.text[y], s.wrap[y] = s.text[y+1], s.wrap[y+1]
	}
	s.clearRow(end)
}

func (s *Screen) newline() {
	s.cx = 0
	if s.cy >= s.top+s.height-1 {
		s.scroll()
		s.cy = s.top + s.height - 1
		return
	}
	s.cy++
}

func (s *Screen) putRune(r rune) {
	w := runeWidth(r)
	if s.cx+w > s.cols {
		y := s.cy
		s.wrap[y] = true
		if y == s.top+s.height-1 && y > 0 {
			s.newline()
			s.wrap[s.cy-1] = true
		} else {
			s.newline()
		}
	}
	s.text[s.cy][s.cx] = cell{r, s.fg}
	if w == 2 {
		s.text[s.cy][s.cx+1] = cell{-1, s.fg}
	}
	s.cx += w
}

// Print writes a string at the cursor, handling newlines and wrapping.
func (s *Screen) Print(str string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range str {
		switch r {
		case '\n':
			s.wrap[s.cy] = false
			s.newline()
		case '\r':
			s.cx = 0
		case '\a':
		case '\f':
			s.clearText()
		default:
			s.putRune(r)
		}
	}
}

// Cursor returns the cursor column and row.
func (s *Screen) Cursor() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cx, s.cy
}

// Locate moves the cursor, clamping to the screen.
func (s *Screen) Locate(x, y int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cx = max(0, min(x, s.cols-1))
	s.cy = max(0, min(y, rows-1))
}

// RowText returns one row as a string without trailing blanks.
func (s *Screen) RowText(y int) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return trimRight(s.cells(y, 0, s.cols))
}

func (s *Screen) cells(y, from, to int) string {
	var out []rune
	for x := from; x < to; x++ {
		switch r := s.text[y][x].r; r {
		case -1:
		case 0:
			out = append(out, ' ')
		default:
			out = append(out, r)
		}
	}
	return string(out)
}

func trimRight(s string) string {
	for len(s) > 0 && s[len(s)-1] == ' ' {
		s = s[:len(s)-1]
	}
	return s
}

// logicalLine returns the whole logical line under the cursor and moves below it.
func (s *Screen) logicalLine() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	y := s.cy
	for y > s.top && s.wrap[y-1] {
		y--
	}
	line := ""
	for {
		line += s.cells(y, 0, s.cols)
		if !s.wrap[y] || y >= rows-1 {
			break
		}
		y++
	}
	s.cy, s.cx = y, 0
	return trimRight(line)
}

func (s *Screen) moveCursor(dx, dy int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := (s.cy+dy)*s.cols + s.cx + dx
	p = max(0, min(p, (s.top+s.height)*s.cols-1))
	s.cy, s.cx = p/s.cols, p%s.cols
}

// lastRow returns the final row of the logical line containing row y.
func (s *Screen) lastRow(y int) int {
	for y < s.top+s.height-1 && s.wrap[y] {
		y++
	}
	return y
}

// deleteAt removes the character at the cursor, pulling the logical line left.
func (s *Screen) deleteAt() {
	s.mu.Lock()
	defer s.mu.Unlock()
	end := (s.lastRow(s.cy) + 1) * s.cols
	for p := s.cy*s.cols + s.cx; p < end-1; p++ {
		s.text[p/s.cols][p%s.cols] = s.text[(p+1)/s.cols][(p+1)%s.cols]
	}
	s.text[(end-1)/s.cols][(end-1)%s.cols] = cell{color: s.fg}
}

// insertBlank opens one blank cell at the cursor, pushing the logical line right.
func (s *Screen) insertBlank() {
	s.mu.Lock()
	defer s.mu.Unlock()
	last := s.lastRow(s.cy)
	if c := s.text[last][s.cols-1].r; c != 0 && c != ' ' && last < s.top+s.height-1 {
		s.wrap[last] = true
		last++
		for y := s.top + s.height - 1; y > last; y-- {
			s.text[y], s.wrap[y] = s.text[y-1], s.wrap[y-1]
		}
		s.clearRow(last)
	}
	for p := (last+1)*s.cols - 1; p > s.cy*s.cols+s.cx; p-- {
		s.text[p/s.cols][p%s.cols] = s.text[(p-1)/s.cols][(p-1)%s.cols]
	}
	s.text[s.cy][s.cx] = cell{color: s.fg}
}

func (s *Screen) setCursorVisible(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cursorOn = v
}

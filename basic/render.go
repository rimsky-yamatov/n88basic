package basic

func (s *Screen) putPixel(dst []byte, x, y int, c [3]uint8) {
	i := (y*ScreenW + x) * 4
	dst[i], dst[i+1], dst[i+2], dst[i+3] = c[0], c[1], c[2], 255
}

func (s *Screen) renderGraphics(dst []byte) {
	for y := 0; y < ScreenH; y++ {
		gy := y * s.gh / ScreenH
		for x := 0; x < ScreenW; x++ {
			c := s.gfx[gy*ScreenW+x]
			if c == 0 {
				c = s.bg
			}
			s.putPixel(dst, x, y, s.palette[c&7])
		}
	}
}

func (s *Screen) renderGlyph(dst []byte, r rune, px, py, sx int, color uint8) {
	g := glyph(r)
	stride := len(g) / 16
	for y := 0; y < 16; y++ {
		for x := 0; x < stride*8; x++ {
			if g[y*stride+x/8]&(0x80>>(x%8)) == 0 {
				continue
			}
			for k := 0; k < sx; k++ {
				if px+x*sx+k < ScreenW {
					s.putPixel(dst, px+x*sx+k, py+y, s.palette[color&7])
				}
			}
		}
	}
}

func (s *Screen) renderText(dst []byte) {
	sx := 80 / s.cols
	for y := 0; y < rows; y++ {
		for x := 0; x < s.cols; x++ {
			if c := s.text[y][x]; c.r > 0 {
				s.renderGlyph(dst, c.r, x*8*sx, y*16, sx, c.color)
			}
		}
	}
}

func (s *Screen) renderKeys(dst []byte) {
	if !s.showKeys || s.top+s.height >= rows {
		return
	}
	for i, k := range s.keys {
		label := []rune(k)
		if len(label) > 6 {
			label = label[:6]
		}
		x0 := i*64 + 4
		for y := 384; y < 400; y++ {
			for x := x0; x < x0+56; x++ {
				s.putPixel(dst, x, y, s.palette[7])
			}
		}
		for j, r := range label {
			if r >= ' ' {
				s.renderGlyph(dst, r, x0+4+j*8, 384, 1, 0)
			}
		}
	}
}

func (s *Screen) renderCursor(dst []byte) {
	sx := 80 / s.cols
	for y := s.cy*16 + 2; y < s.cy*16+16; y++ {
		for x := s.cx * 8 * sx; x < (s.cx+1)*8*sx && x < ScreenW; x++ {
			i := (y*ScreenW + x) * 4
			dst[i], dst[i+1], dst[i+2] = ^dst[i], ^dst[i+1], ^dst[i+2]
		}
	}
}

// Render draws the screen into dst, an RGBA buffer of ScreenW x ScreenH.
func (s *Screen) Render(dst []byte, blink bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.renderGraphics(dst)
	s.renderText(dst)
	s.renderKeys(dst)
	if s.cursorOn && blink {
		s.renderCursor(dst)
	}
}

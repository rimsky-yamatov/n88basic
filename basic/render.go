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

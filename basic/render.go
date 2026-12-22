package basic

func (s *Screen) putPixel(dst []byte, x, y int, c [3]uint8) {
	i := (y*ScreenW + x) * 4
	dst[i], dst[i+1], dst[i+2], dst[i+3] = c[0], c[1], c[2], 255
}

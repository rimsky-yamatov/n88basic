package basic

type point func() (float64, float64)

func (m *Machine) device(pt point) (int, int) {
	return m.view.toScreen(pt())
}

func (m *Machine) graphicColor(e expr) uint8 {
	c := evalOr(e, -1)
	if c < 0 {
		return m.Screen.gfg
	}
	if c > 7 {
		fail(5)
	}
	return uint8(c)
}

// draw runs f with the screen locked.
func (m *Machine) draw(f func(s *Screen, clip rect)) {
	s := m.Screen
	s.mu.Lock()
	defer s.mu.Unlock()
	f(s, m.view.clip)
}

// picture is a block saved by GET@ and kept on the array.
type picture struct {
	w, h int
	pix  []uint8
}

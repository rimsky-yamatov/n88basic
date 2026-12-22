package basic

type point func() (float64, float64)

func (m *Machine) device(pt point) (int, int) {
	return m.view.toScreen(pt())
}

// picture is a block saved by GET@ and kept on the array.
type picture struct {
	w, h int
	pix  []uint8
}

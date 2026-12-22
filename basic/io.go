package basic

// writer is the destination of PRINT: the screen or a file.
type writer struct {
	write  func(string)
	column func() int
	width  func() int
}

func (m *Machine) screenWriter() writer {
	return writer{
		write:  m.Screen.Print,
		column: func() int { x, _ := m.Screen.Cursor(); return x },
		width:  func() int { m.Screen.mu.Lock(); defer m.Screen.mu.Unlock(); return m.Screen.cols },
	}
}

// fileNumber parses an optional "#n," prefix.
func (p *parser) fileNumber() expr {
	if !p.accept("#") {
		return nil
	}
	n := p.expression()
	p.expect(",")
	return n
}

func textWidth(s string) int {
	n := 0
	for _, r := range s {
		n += runeWidth(r)
	}
	return n
}

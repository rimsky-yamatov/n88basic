package basic

// inkey returns a pending keystroke as a string without waiting.
func (m *Machine) inkey() string {
	select {
	case k := <-m.Keys:
		if r := keyRune(k); r != 0 {
			return string(r)
		}
	default:
	}
	return ""
}

// keyRune gives the character code programs see for a key.
func keyRune(k Key) rune {
	switch k.Code {
	case 0:
		return k.R
	case KeyEnter:
		return 13
	case KeyBackspace:
		return 8
	case KeyTab:
		return 9
	case KeyRight:
		return 28
	case KeyLeft:
		return 29
	case KeyUp:
		return 30
	case KeyDown:
		return 31
	}
	return 0
}

// waitKey blocks for a character key while a program runs.
func (m *Machine) waitKey() Key {
	for {
		k := <-m.Keys
		if k.Code == KeyBreak || m.brk.Load() {
			panic(stopSignal{})
		}
		if r := keyRune(k); r != 0 {
			return Key{R: r}
		}
	}
}

package basic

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

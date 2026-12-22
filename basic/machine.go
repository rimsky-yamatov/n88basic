package basic

// Key is one keystroke sent to the machine. R is set for characters, Code for other keys.
type Key struct {
	R    rune
	Code int
}

package basic

// Key is one keystroke sent to the machine. R is set for characters, Code for other keys.
type Key struct {
	R    rune
	Code int
}

// Note is a tone (Freq 0 is a rest) lasting Dur seconds.
type Note struct{ Freq, Dur float64 }

// Host provides what the machine needs from the outside world.
type Host interface {
	Play(notes []Note)
	Quit()
}

type dataItem struct {
	s      string
	quoted bool
}

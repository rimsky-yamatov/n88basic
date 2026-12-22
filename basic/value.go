package basic

// Value is a BASIC value. T is the type suffix: '%', '!', '#' or '$'.
type Value struct {
	T byte
	N float64
	S string
}

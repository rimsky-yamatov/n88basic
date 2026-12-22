package basic

type array struct {
	dims []int // upper bounds
	data []Value
	base int
	img  *picture // set by GET@
}

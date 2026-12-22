package basic

// usingField formats values for one field of a PRINT USING format.
type usingField func(Value) string

type usingPart struct {
	literal string
	field   usingField
}

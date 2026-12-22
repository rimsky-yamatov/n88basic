package basic

// usingField formats values for one field of a PRINT USING format.
type usingField func(Value) string

type usingPart struct {
	literal string
	field   usingField
}

func group(digits string) string {
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}
	return digits
}

package basic

import "fmt"

// Error is a BASIC runtime or syntax error.
type Error struct {
	Code int
	Line int // 0 in direct mode
}

var errorText = map[int]string{
	1: "NEXT without FOR", 2: "Syntax error", 3: "RETURN without GOSUB", 4: "Out of DATA",
	5: "Illegal function call", 6: "Overflow", 7: "Out of memory", 8: "Undefined line number",
	9: "Subscript out of range", 10: "Duplicate definition", 11: "Division by zero",
	12: "Illegal direct", 13: "Type mismatch", 15: "String too long", 17: "Can't continue",
	18: "Undefined user function", 19: "No RESUME", 20: "RESUME without error",
	22: "Missing operand", 26: "FOR without NEXT", 29: "WHILE without WEND", 30: "WEND without WHILE",
	52: "Bad file number", 53: "File not found", 54: "Bad file mode", 55: "File already open",
	57: "Disk I/O error", 58: "File already exists", 62: "Input past end", 73: "Advanced feature", 64: "Bad file name",
}

func (e *Error) Error() string {
	msg, ok := errorText[e.Code]
	if !ok {
		msg = "Unprintable error"
	}
	if e.Line > 0 {
		return fmt.Sprintf("%s in %d", msg, e.Line)
	}
	return msg
}

func fail(code int) { panic(&Error{Code: code}) }

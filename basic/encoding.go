package basic

import (
	"unicode/utf8"

	"golang.org/x/text/encoding/japanese"
)

// decodeText reads UTF-8, falling back to Shift_JIS as used by the old machines.
func decodeText(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	if out, err := japanese.ShiftJIS.NewDecoder().Bytes(b); err == nil {
		return string(out)
	}
	return string(b)
}

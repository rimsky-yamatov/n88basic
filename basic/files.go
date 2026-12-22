package basic

import (
	"path/filepath"
	"strings"
)

func fileName(name, ext string) string {
	if i := strings.IndexByte(name, ':'); i == 1 && isDigit(name[0]) {
		name = name[2:]
	}
	if name == "" {
		fail(64)
	}
	if filepath.Ext(name) == "" {
		name += ext
	}
	return name
}

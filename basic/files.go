package basic

import (
	"path/filepath"
	"strconv"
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

// splitLine separates a leading line number from the rest of the line.
func splitLine(l string) (int, string, bool) {
	i := 0
	for i < len(l) && isDigit(l[i]) {
		i++
	}
	n, err := strconv.Atoi(l[:i])
	if err != nil || n > 65529 {
		return 0, "", false
	}
	return n, strings.TrimPrefix(l[i:], " "), true
}

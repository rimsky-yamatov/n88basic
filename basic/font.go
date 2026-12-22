package basic

import (
	_ "embed"
	"sync"
)

//go:embed font/unifont.hex.gz
var fontData []byte

var (
	fontOnce sync.Once
	glyphs   map[rune][]byte
)

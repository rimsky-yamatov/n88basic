package basic

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/hex"
	"strconv"
	"strings"
	"sync"
)

//go:embed font/unifont.hex.gz
var fontData []byte

var (
	fontOnce sync.Once
	glyphs   map[rune][]byte
)

func loadFont() {
	glyphs = map[rune][]byte{}
	z, err := gzip.NewReader(bytes.NewReader(fontData))
	if err != nil {
		panic(err)
	}
	sc := bufio.NewScanner(z)
	for sc.Scan() {
		code, bits, ok := strings.Cut(sc.Text(), ":")
		n, err := strconv.ParseInt(code, 16, 32)
		if !ok || err != nil {
			continue
		}
		b, err := hex.DecodeString(bits)
		if err == nil {
			glyphs[rune(n)] = b
		}
	}
}

// glyph returns the bitmap of r: 16 bytes (half width) or 32 bytes (full width).
func glyph(r rune) []byte {
	fontOnce.Do(loadFont)
	if g, ok := glyphs[r]; ok {
		return g
	}
	return glyphs['?']
}

func runeWidth(r rune) int {
	if r > 0x7e && len(glyph(r)) == 32 {
		return 2
	}
	return 1
}

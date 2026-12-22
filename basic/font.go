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

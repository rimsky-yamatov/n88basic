package basic

import (
	"math"
	"strings"
)

var noteOffsets = map[byte]int{'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}

// mml turns a PLAY string into notes, keeping octave, tempo and length between calls.
func (m *Machine) mml(src string) []Note {
	s := strings.ToUpper(strings.ReplaceAll(src, " ", ""))
	i := 0
	number := func(def int) int {
		n := 0
		start := i
		for i < len(s) && isDigit(s[i]) && n < 10000 {
			n = n*10 + int(s[i]-'0')
			i++
		}
		if i == start {
			return def
		}
		return n
	}
	duration := func(length int) float64 {
		if length < 1 || length > 64 {
			fail(5)
		}
		d := 240 / float64(m.tempo) / float64(length)
		for add := d / 2; i < len(s) && s[i] == '.'; add /= 2 {
			d += add
			i++
		}
		return d
	}
	var out []Note
	for i < len(s) {
		c := s[i]
		i++
		switch c {
		case 'O':
			m.playOctave = min(number(4), 8)
		case '<':
			m.playOctave--
		case '>':
			m.playOctave++
		case 'T':
			m.tempo = max(32, min(number(120), 255))
		case 'L':
			m.noteLen = number(4)
		case 'V', '@', 'M', 'S', 'Q':
			number(0)
		case 'R', 'P':
			out = append(out, Note{0, duration(number(m.noteLen))})
		default:
			semi, ok := noteOffsets[c]
			if !ok {
				continue
			}
			if i < len(s) && (s[i] == '#' || s[i] == '+') {
				semi++
				i++
			} else if i < len(s) && s[i] == '-' {
				semi--
				i++
			}
			key := (m.playOctave-4)*12 + semi - 9
			out = append(out, Note{440 * math.Pow(2, float64(key)/12), duration(number(m.noteLen))})
		}
	}
	return out
}

// sound plays up to three voices together and waits for the longest one.
func (m *Machine) sound(voices ...[]Note) {
	if m.host == nil {
		return
	}
	m.host.Play(voices)
	longest := 0.0
	for _, notes := range voices {
		total := 0.0
		for _, n := range notes {
			total += n.Dur
		}
		longest = max(longest, total)
	}
	m.sleep(longest)
}

func (p *parser) playStmt() {
	m := p.m
	parts := []expr{p.expression()}
	for p.accept(",") {
		parts = append(parts, p.expression())
	}
	if len(parts) > 3 {
		fail(5)
	}
	p.emit(func() {
		octave, length := m.playOctave, m.noteLen
		voices := make([][]Note, len(parts))
		for i, e := range parts {
			m.playOctave, m.noteLen = octave, length
			voices[i] = m.mml(e().str())
		}
		m.sound(voices...)
	})
}

func init() { statements["PLAY"] = (*parser).playStmt }

func (p *parser) beepStmt() {
	m := p.m
	e := p.optional()
	p.emit(func() {
		if evalOr(e, 1) != 0 {
			m.sound([]Note{{880, 0.15}})
		}
	})
}

func init() { statements["BEEP"] = (*parser).beepStmt }

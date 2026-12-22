package basic

import (
	"strings"

	"golang.org/x/text/width"
)

// romaji lists syllables and their half width katakana.
var romaji = func() map[string]string {
	t := map[string]string{"-": "ｰ", ".": "｡", ",": "､", "[": "｢", "]": "｣", "nn": "ﾝ"}
	rows := map[string]string{
		"": "ｱ ｲ ｳ ｴ ｵ", "k": "ｶ ｷ ｸ ｹ ｺ", "s": "ｻ ｼ ｽ ｾ ｿ", "t": "ﾀ ﾁ ﾂ ﾃ ﾄ",
		"n": "ﾅ ﾆ ﾇ ﾈ ﾉ", "h": "ﾊ ﾋ ﾌ ﾍ ﾎ", "m": "ﾏ ﾐ ﾑ ﾒ ﾓ", "y": "ﾔ ｲ ﾕ ｲｪ ﾖ",
		"r": "ﾗ ﾘ ﾙ ﾚ ﾛ", "w": "ﾜ ｳｨ ｳ ｳｪ ｦ", "g": "ｶﾞ ｷﾞ ｸﾞ ｹﾞ ｺﾞ", "z": "ｻﾞ ｼﾞ ｽﾞ ｾﾞ ｿﾞ",
		"d": "ﾀﾞ ﾁﾞ ﾂﾞ ﾃﾞ ﾄﾞ", "b": "ﾊﾞ ﾋﾞ ﾌﾞ ﾍﾞ ﾎﾞ", "p": "ﾊﾟ ﾋﾟ ﾌﾟ ﾍﾟ ﾎﾟ", "x": "ｧ ｨ ｩ ｪ ｫ",
	}
	vowels := []string{"a", "i", "u", "e", "o"}
	for c, row := range rows {
		kana := strings.Fields(row)
		for i, v := range vowels {
			t[c+v] = kana[i]
		}
		if c != "" && c != "y" && c != "w" && c != "x" {
			t[c+"ya"], t[c+"yu"], t[c+"yo"] = kana[1]+"ｬ", kana[1]+"ｭ", kana[1]+"ｮ"
		}
	}
	for k, v := range map[string]string{"shi": "ｼ", "chi": "ﾁ", "tsu": "ﾂ", "fu": "ﾌ", "ji": "ｼﾞ",
		"sha": "ｼｬ", "shu": "ｼｭ", "sho": "ｼｮ", "cha": "ﾁｬ", "chu": "ﾁｭ", "cho": "ﾁｮ",
		"ja": "ｼﾞｬ", "ju": "ｼﾞｭ", "jo": "ｼﾞｮ", "xtu": "ｯ", "xya": "ｬ", "xyu": "ｭ", "xyo": "ｮ"} {
		t[k] = v
	}
	return t
}()

// kanaStep adds a typed letter to the pending romaji and returns what to
// erase from the screen and what to print instead.
func (m *Machine) kanaStep(r rune) (erase int, out string) {
	typed := m.pending + strings.ToLower(string(r))
	for i := 0; i < len(typed); i++ {
		tail := typed[i:]
		if kana, ok := romaji[tail]; ok {
			m.pending = ""
			return len(tail) - 1, kana
		}
	}
	// a doubled consonant gives a small tsu
	if n := len(typed); n >= 2 && typed[n-1] == typed[n-2] && strings.ContainsRune("kstpgzdbcfjhm", r) {
		m.pending = typed[n-1:]
		return 1, "ｯ" + m.pending
	}
	if n := len(typed); n >= 2 && typed[n-2] == 'n' && !strings.ContainsRune("aiueoyn", r) {
		m.pending = typed[n-1:]
		return 1, "ﾝ" + m.pending
	}
	m.pending = typed
	if len(typed) > 3 {
		m.pending = typed[len(typed)-3:]
	}
	return 0, string(r)
}

func (m *Machine) typeRune(r rune) {
	out, erase := string(r), 0
	if m.kana && r < 128 {
		erase, out = m.kanaStep(r)
	}
	for ; erase > 0; erase-- {
		m.Screen.moveCursor(-1, 0)
		m.Screen.deleteAt()
	}
	for _, c := range out {
		if m.insert {
			m.Screen.insertBlank()
		}
		m.Screen.Print(string(c))
	}
}

// japanese registers the Japanese string functions.
func init() {
	convert := func(f func(string) string) func(*parser) expr {
		return func(p *parser) expr {
			a := p.args(1, 1)[0]
			return func() Value { return strVal(f(a().str())) }
		}
	}
	functions["AKCNV$"] = convert(width.Widen.String)
	functions["KACNV$"] = convert(width.Narrow.String)
	functions["KLEN"] = func(p *parser) expr {
		a := p.args(1, 2)
		return func() Value { return intVal(len([]rune(a[0]().str()))) }
	}
	functions["KMID$"] = func(p *parser) expr { return p.substringFunction("MID$") }
}

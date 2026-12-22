package basic

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type file struct {
	w    *os.File // nil when reading
	data []rune
	pos  int
	col  int

	random *os.File // random access mode
	record int
	fields []fieldDef
}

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

func fsFail(err error) {
	if errors.Is(err, fs.ErrNotExist) {
		fail(53)
	}
	if err != nil {
		fail(57)
	}
}

func (m *Machine) file(n int) *file {
	f := m.files[n]
	if f == nil {
		fail(52)
	}
	return f
}

func (f *file) writer() writer {
	if f.w == nil {
		fail(54)
	}
	return writer{
		write: func(s string) {
			_, err := f.w.WriteString(s)
			fsFail(err)
			if i := strings.LastIndexByte(s, '\n'); i >= 0 {
				f.col = textWidth(s[i+1:])
			} else {
				f.col += textWidth(s)
			}
		},
		column: func() int { return f.col },
		width:  func() int { return 255 },
	}
}

func (f *file) eof() bool { return f.pos >= len(f.data) }

func (f *file) size() int {
	if f.random != nil {
		info, err := f.random.Stat()
		fsFail(err)
		return int(info.Size() / recordSize)
	}
	return len(string(f.data))
}

func (f *file) line() string {
	if f.w != nil {
		fail(54)
	}
	if f.eof() {
		fail(62)
	}
	start := f.pos
	for f.pos < len(f.data) && f.data[f.pos] != '\n' {
		f.pos++
	}
	s := string(f.data[start:f.pos])
	f.pos++
	return strings.TrimSuffix(s, "\r")
}

// field reads the next comma or line separated item.
func (f *file) field(isString bool) string {
	if f.w != nil {
		fail(54)
	}
	for !f.eof() && strings.ContainsRune(" \r\n", f.data[f.pos]) {
		f.pos++
	}
	if f.eof() {
		fail(62)
	}
	stop := ",\r\n"
	if !isString {
		stop = ", \r\n"
	}
	quoted := f.data[f.pos] == '"'
	if quoted {
		f.pos++
		stop = "\""
	}
	start := f.pos
	for !f.eof() && !strings.ContainsRune(stop, f.data[f.pos]) {
		f.pos++
	}
	s := string(f.data[start:f.pos])
	if quoted {
		f.pos++
	}
	for !f.eof() && f.data[f.pos] == ' ' {
		f.pos++
	}
	if !f.eof() && f.data[f.pos] == ',' {
		f.pos++
	}
	return s
}

func (m *Machine) closeFile(n int) {
	if f := m.files[n]; f != nil && f.random != nil {
		f.random.Close()
	}
	if f := m.files[n]; f != nil && f.w != nil {
		f.w.Close()
	}
	delete(m.files, n)
}

func (m *Machine) closeAll() {
	for n := range m.files {
		m.closeFile(n)
	}
}

func (m *Machine) open(name, mode string, n int) {
	if n < 1 || n > 15 {
		fail(52)
	}
	if m.files[n] != nil {
		fail(55)
	}
	f := &file{}
	name = fileName(name, "")
	if mode == "RANDOM" {
		m.files[n] = openRandom(name)
		return
	}
	if mode == "INPUT" {
		b, err := os.ReadFile(name)
		fsFail(err)
		f.data = []rune(decodeText(b))
	} else {
		flags := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
		if mode == "APPEND" {
			flags = os.O_CREATE | os.O_WRONLY | os.O_APPEND
		}
		w, err := os.OpenFile(name, flags, 0o644)
		fsFail(err)
		f.w = w
	}
	m.files[n] = f
}

func (p *parser) openStmt() {
	m := p.m
	name := p.expression()
	mode := "RANDOM"
	if p.accept("FOR") {
		mode = p.next().s
	}
	p.expect("AS")
	p.accept("#")
	n := p.expression()
	p.emit(func() { m.open(name().str(), mode, n().int()) })
}

func init() { statements["OPEN"] = (*parser).openStmt }

func (p *parser) closeStmt() {
	m := p.m
	if p.atEnd() {
		p.emit(m.closeAll)
		return
	}
	for {
		p.accept("#")
		n := p.expression()
		p.emit(func() { m.closeFile(n().int()) })
		if !p.accept(",") {
			return
		}
	}
}

func init() { statements["CLOSE"] = (*parser).closeStmt }

// Save writes the program as UTF-8 text.
func (m *Machine) Save(name string) error {
	var b strings.Builder
	for _, n := range m.lineNumbers() {
		fmt.Fprintf(&b, "%d %s\n", n, m.prog[n])
	}
	return os.WriteFile(fileName(name, ".bas"), []byte(b.String()), 0o644)
}

func (m *Machine) readProgram(name string) (map[int]string, error) {
	b, err := os.ReadFile(fileName(name, ".bas"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, &Error{Code: 53}
	} else if err != nil {
		return nil, &Error{Code: 57}
	}
	lines := map[int]string{}
	for _, l := range strings.Split(strings.TrimPrefix(decodeText(b), "\ufeff"), "\n") {
		l = strings.Trim(l, " \t\r\x1a")
		if l == "" {
			continue
		}
		n, text, ok := splitLine(l)
		if !ok {
			return nil, &Error{Code: 2}
		}
		lines[n] = normalize(text)
	}
	return lines, nil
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

// Load replaces the program with the file's contents.
func (m *Machine) Load(name string) error {
	lines, err := m.readProgram(name)
	if err != nil {
		return err
	}
	m.closeAll()
	m.prog = lines
	m.clearVars()
	m.changed()
	return nil
}

func raise(err error) {
	var e *Error
	if errors.As(err, &e) {
		fail(e.Code)
	}
	fsFail(err)
}

func (p *parser) saveStmt() {
	m := p.m
	name := p.expression()
	if p.accept(",") {
		p.next()
	}
	p.emit(func() { raise(m.Save(name().str())) })
}

func init() { statements["SAVE"] = (*parser).saveStmt }

func (p *parser) loadStmt() {
	m := p.m
	name := p.expression()
	run := false
	if p.accept(",") {
		p.expect("R")
		run = true
	}
	p.emit(func() {
		if run {
			panic(runSignal{name().str()})
		}
		raise(m.Load(name().str()))
		panic(endSignal{})
	})
}

func init() { statements["LOAD"] = (*parser).loadStmt }

func (p *parser) mergeStmt() {
	m := p.m
	name := p.expression()
	p.emit(func() {
		lines, err := m.readProgram(name().str())
		raise(err)
		for n, l := range lines {
			m.prog[n] = l
		}
		m.changed()
		panic(endSignal{})
	})
}

func init() { statements["MERGE"] = (*parser).mergeStmt }

func (p *parser) killStmt() {
	name := p.expression()
	p.emit(func() { fsFail(os.Remove(fileName(name().str(), ""))) })
}

func init() { statements["KILL"] = (*parser).killStmt }

func (p *parser) renameStmt() {
	from := p.expression()
	p.expect("AS")
	to := p.expression()
	p.emit(func() {
		dst := fileName(to().str(), "")
		if _, err := os.Stat(dst); err == nil {
			fail(58)
		}
		fsFail(os.Rename(fileName(from().str(), ""), dst))
	})
}

func init() { statements["NAME"] = (*parser).renameStmt }

func (p *parser) filesStmt() {
	m := p.m
	var dir expr
	if !p.atEnd() {
		dir = p.expression()
	}
	p.emit(func() {
		path := "."
		if dir != nil {
			path = dir().str()
		}
		entries, err := os.ReadDir(path)
		fsFail(err)
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() {
				name += "/"
			}
			pad := 20 - textWidth(name)%20
			if x, _ := m.Screen.Cursor(); x+textWidth(name) > 79 {
				m.Screen.Print("\n")
			}
			m.Screen.Print(name + strings.Repeat(" ", pad))
		}
		m.message(strconv.Itoa(len(entries)) + " file(s)")
	})
}

func init() { statements["FILES"] = (*parser).filesStmt }

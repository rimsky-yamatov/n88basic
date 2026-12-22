package basic

import (
	"fmt"
	"strings"
)

// inkey returns a pending keystroke as a string without waiting.
func (m *Machine) inkey() string {
	select {
	case k := <-m.Keys:
		if r := keyRune(k); r != 0 {
			return string(r)
		}
	default:
	}
	return ""
}

// keyRune gives the character code programs see for a key.
func keyRune(k Key) rune {
	switch k.Code {
	case 0:
		return k.R
	case KeyEnter:
		return 13
	case KeyBackspace:
		return 8
	case KeyTab:
		return 9
	case KeyRight:
		return 28
	case KeyLeft:
		return 29
	case KeyUp:
		return 30
	case KeyDown:
		return 31
	}
	return 0
}

// waitKey blocks for a character key while a program runs.
func (m *Machine) waitKey() Key {
	for {
		k := <-m.Keys
		if k.Code == KeyBreak || m.brk.Load() {
			panic(stopSignal{})
		}
		if r := keyRune(k); r != 0 {
			return Key{R: r}
		}
	}
}

// editKey applies a keystroke to the screen editor. It reports true on Enter.
func (m *Machine) editKey(k Key) bool {
	s := m.Screen
	switch k.Code {
	case 0:
		m.typeRune(k.R)
	case KeyKana:
		m.kana, m.pending = !m.kana, ""
	case KeyEnter:
		m.insert = false
		return true
	case KeyBackspace:
		if x, y := s.Cursor(); x > 0 || y > 0 {
			s.moveCursor(-1, 0)
			s.deleteAt()
		}
	case KeyDelete:
		s.deleteAt()
	case KeyInsert:
		m.insert = !m.insert
	case KeyLeft:
		s.moveCursor(-1, 0)
	case KeyRight:
		s.moveCursor(1, 0)
	case KeyUp:
		s.moveCursor(0, -1)
	case KeyDown:
		s.moveCursor(0, 1)
	case KeyHome:
		s.Locate(0, 0)
	case KeyClear:
		s.ClearText()
	case KeyEnd:
		x, y := s.Cursor()
		s.Locate(textWidth(s.RowText(y)), y)
		_ = x
	case KeyTab:
		x, _ := s.Cursor()
		s.Print(strings.Repeat(" ", 8-x%8))
	default:
		if k.Code >= KeyF1 && k.Code < KeyF1+10 {
			for _, r := range s.keys[k.Code-KeyF1] {
				if r == '\r' {
					return true
				}
				s.Print(string(r))
			}
		}
	}
	return false
}

// readLine lets the user edit and returns the text typed after the prompt.
func (m *Machine) readLine() string {
	x, y := m.Screen.Cursor()
	m.Screen.mu.Lock()
	prefix := m.Screen.cells(y, 0, x)
	m.Screen.mu.Unlock()
	m.Screen.setCursorVisible(true)
	defer m.Screen.setCursorVisible(false)
	for {
		k := <-m.Keys
		if k.Code == KeyBreak {
			panic(stopSignal{})
		}
		if m.editKey(k) {
			line := m.Screen.logicalLine()
			m.Screen.Print("\n")
			return strings.TrimPrefix(line, prefix)
		}
	}
}

// Enter handles a line entered in the screen editor.
func (m *Machine) Enter(line string) {
	line = strings.TrimLeft(line, " ")
	if line == "" {
		m.auto = 0
		return
	}
	if isDigit(line[0]) {
		n, text, ok := splitLine(line)
		switch {
		case !ok:
			m.message((&Error{Code: 2}).Error())
		case strings.TrimSpace(text) == "":
			if _, found := m.prog[n]; !found && m.auto == 0 {
				m.message((&Error{Code: 8}).Error())
			}
			delete(m.prog, n)
			m.changed()
		default:
			m.prog[n] = normalize(text)
			m.lastLine = n
			m.changed()
		}
		if m.auto > 0 {
			m.auto = n + m.autoStep
		}
		return
	}
	m.auto = 0
	m.Direct(line)
	if m.auto == 0 {
		if x, _ := m.Screen.Cursor(); x > 0 && !strings.HasPrefix(strings.ToUpper(line), "EDIT") {
			m.Screen.Print("\n")
		}
		if !strings.HasPrefix(strings.ToUpper(line), "EDIT") {
			m.Screen.Print("Ok\n")
		}
	}
}

// Banner prints the start-up message.
func (m *Machine) Banner() {
	m.Screen.Print("N-88 BASIC compatible interpreter Version 1.0\n")
	m.Screen.Print("524288 Bytes free\nOk\n")
}

// Loop is the interactive main loop. It returns when Keys is closed.
func (m *Machine) Loop() {
	for {
		m.Screen.setCursorVisible(true)
		k, open := <-m.Keys
		if !open {
			return
		}
		if k.Code == KeyBreak {
			m.brk.Store(false)
			if m.auto > 0 {
				m.auto = 0
				m.message("Ok")
			}
			continue
		}
		if !m.editKey(k) {
			continue
		}
		line := m.Screen.logicalLine()
		m.Screen.Print("\n")
		m.Screen.setCursorVisible(false)
		asked := m.auto
		m.Enter(line)
		if m.auto > 0 {
			mark := " "
			if _, used := m.prog[m.auto]; used {
				mark = "*"
			}
			m.Screen.Print(fmt.Sprintf("%d%s", m.auto, mark))
		} else if asked > 0 {
			m.message("Ok")
		}
	}
}

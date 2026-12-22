package basic

import (
	"fmt"
	"runtime"
)

type stopSignal struct{}             // STOP or the break key
type endSignal struct{}              // the program text changed, so execution must end
type runSignal struct{ name string } // RUN "file"

// step executes instructions until the end, a signal or an error.
func (m *Machine) step() (signal any) {
	defer func() {
		switch r := recover().(type) {
		case nil:
		case runtime.Error:
			signal = &Error{Code: 5}
		default:
			signal = r
		}
	}()
	for n := 0; m.pc < len(m.code); n++ {
		if m.brk.Load() {
			if m.ev.enabled.Load()&(1<<eventStop) == 0 || m.ev.line[eventStop] == 0 {
				return stopSignal{}
			}
			m.brk.Store(false)
			m.ev.pending.Or(1 << eventStop)
		}
		if m.ev.enabled.Load() != 0 {
			m.dispatch()
		}
		if n%5000 == 4999 {
			runtime.Gosched()
		}
		in := m.code[m.pc]
		m.pc++
		if m.trace && in.line > 0 && (m.pc < 2 || m.code[m.pc-2].line != in.line) {
			m.Screen.Print(fmt.Sprintf("[%d]", in.line))
		}
		in.fn()
	}
	return nil
}

func (m *Machine) currentLine() int {
	if m.pc > 0 && m.pc <= len(m.code) {
		return m.code[m.pc-1].line
	}
	return 0
}

// handle gives an error to the ON ERROR handler, reporting whether it took it.
func (m *Machine) handle(e *Error) bool {
	m.errCode, m.errLine = e.Code, e.Line
	if e.Line == 0 {
		m.errLine = 65535
	}
	i, ok := m.lineAt[m.onError]
	if m.onError == 0 || m.inHandler || !ok || e.Line == 0 {
		return false
	}
	m.resumePC, m.pc, m.inHandler = m.pc-1, i, true
	return true
}

func (m *Machine) message(s string) {
	if x, _ := m.Screen.Cursor(); x > 0 {
		m.Screen.Print("\n")
	}
	m.Screen.Print(s + "\n")
}

// execute runs from the current pc and reports errors and breaks.
func (m *Machine) execute() {
	m.running.Store(true)
	defer m.running.Store(false)
	for {
		switch s := m.step().(type) {
		case nil, endSignal:
			return
		case stopSignal:
			m.brk.Store(false)
			line := m.currentLine()
			if line > 0 {
				m.contPC = m.pc
				m.message(fmt.Sprintf("Break in %d", line))
			} else {
				m.message("Break")
			}
			return
		case runSignal:
			if err := m.Load(s.name); err != nil {
				m.message(err.Error())
				return
			}
			m.compile()
			m.clearVars()
			m.pc = 0
		case chainSignal:
			if err := m.chain(s); err != nil {
				m.message(err.Error())
				return
			}
		case *Error:
			s.Line = m.currentLine()
			if !m.handle(s) {
				if s.Line > 0 {
					m.lastLine = s.Line
				}
				m.message(s.Error())
				return
			}
		default:
			panic(s)
		}
	}
}

// Direct compiles and runs a line typed without a line number.
func (m *Machine) Direct(line string) {
	m.brk.Store(false)
	m.compile()
	m.pc = len(m.code)
	m.compileLine(0, line)
	m.execute()
}

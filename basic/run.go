package basic

import (
	"fmt"
	"runtime"
)

type stopSignal struct{}

type endSignal struct{}

type runSignal struct{ name string }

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
			return stopSignal{}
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

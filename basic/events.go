package basic

import (
	"sync/atomic"
	"time"
)

// Event numbers: 1-10 are the function keys.
const (
	eventStop  = 11
	eventTime  = 12
	eventCount = 13
)

type events struct {
	line    [eventCount]int
	enabled atomic.Uint32 // bit set: trap the event
	pending atomic.Uint32
	stopped uint32 // KEY(n) STOP: remember but do not call
	active  int    // gosub depth of the running handler, 0 if none
	timeAt  string
	lastSec string
}

// Press delivers a keystroke, turning trapped function keys into events.
func (m *Machine) Press(k Key) {
	if n := k.Code - KeyF1 + 1; k.Code >= KeyF1 && n <= 10 && m.ev.enabled.Load()&(1<<n) != 0 && m.running.Load() {
		m.ev.pending.Or(1 << n)
		return
	}
	select {
	case m.Keys <- k:
	default:
	}
}

// dispatch calls the handler of one pending event.
func (m *Machine) dispatch() {
	if m.ev.enabled.Load()&(1<<eventTime) != 0 {
		if now := time.Now().Format("15:04:05"); now != m.ev.lastSec {
			m.ev.lastSec = now
			if now == m.ev.timeAt {
				m.ev.pending.Or(1 << eventTime)
			}
		}
	}
	ready := m.ev.pending.Load() &^ m.ev.stopped
	if ready == 0 || m.ev.active > 0 || m.pc >= m.progLen {
		return
	}
	for n := 1; n < eventCount; n++ {
		if ready&(1<<n) != 0 && m.ev.line[n] > 0 {
			m.ev.pending.And(^uint32(1 << n))
			m.gosub(m.ev.line[n])
			m.ev.active = len(m.gosubStack)
			return
		}
	}
}

func (m *Machine) resetEvents() {
	m.ev.line = [eventCount]int{}
	m.ev.enabled.Store(0)
	m.ev.pending.Store(0)
	m.ev.stopped, m.ev.active = 0, 0
}

// switchEvent compiles the ON, OFF or STOP that follows an event name.
func (p *parser) switchEvent(number func() int) {
	m := p.m
	mode := p.next().s
	if mode != "ON" && mode != "OFF" && mode != "STOP" {
		fail(2)
	}
	p.emit(func() {
		n := number()
		bit := uint32(1) << n
		switch mode {
		case "ON":
			m.ev.enabled.Or(bit)
			m.ev.stopped &^= bit
		case "OFF":
			m.ev.enabled.And(^bit)
			m.ev.pending.And(^bit)
		case "STOP":
			m.ev.stopped |= bit
		}
	})
}

// onEvent compiles ON KEY/STOP/TIME$ ... GOSUB, reporting whether it matched.
func (p *parser) onEvent() bool {
	m := p.m
	first := 0
	var at expr
	switch {
	case p.accept("KEY"):
		first = 1
	case p.accept("STOP"):
		first = eventStop
	case p.accept("TIME$"):
		first = eventTime
		p.expect("=")
		at = p.expression()
	default:
		return false
	}
	p.expect("GOSUB")
	var lines []int
	for {
		n := 0
		if !p.atEnd() && !p.is(",") {
			n = p.lineNumber()
		}
		lines = append(lines, n)
		if !p.accept(",") {
			break
		}
	}
	p.emit(func() {
		if at != nil {
			m.ev.timeAt = at().str()
		}
		for i, l := range lines {
			if n := first + i; n < eventCount {
				m.ev.line[n] = l
			}
		}
	})
	return true
}

func init() {
	statements["STOP"] = func(p *parser) {
		if p.is("ON") || p.is("OFF") || p.is("STOP") {
			p.switchEvent(func() int { return eventStop })
			return
		}
		p.stopStmt()
	}
	statements["TIME$"] = func(p *parser) {
		if p.is("ON") || p.is("OFF") || p.is("STOP") {
			p.switchEvent(func() int { return eventTime })
			return
		}
		p.setClock()
	}
}

// setClock compiles TIME$="hh:mm:ss"; it changes only the BASIC clock.
func (p *parser) setClock() {
	m := p.m
	p.expect("=")
	e := p.expression()
	p.emit(func() {
		t, err := time.Parse("15:04:05", e().str())
		if err != nil {
			fail(5)
		}
		now := time.Now()
		want := time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), t.Second(), 0, now.Location())
		m.clock = want.Sub(now)
	})
}

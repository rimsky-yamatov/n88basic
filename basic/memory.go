package basic

import "os"

// The machine has 1MB of emulated memory and 64K I/O ports.
// PC-98 text VRAM at segment &HA000 is mapped to the text screen.
const textVRAM = 0xA0000

func (m *Machine) address(off int) int {
	if off < -32768 || off > 0xffff {
		fail(5)
	}
	return (m.segment<<4 + off&0xffff) & 0xfffff
}

func (m *Machine) poke(addr int, b byte) {
	m.mem[addr&0xfffff] = b
	i := addr - textVRAM
	if i < 0 || i >= rows*80*2 || i%2 != 0 {
		return
	}
	s := m.Screen
	s.mu.Lock()
	defer s.mu.Unlock()
	s.text[i/160][i%160/2] = cell{rune(b), s.fg}
}

func (p *parser) defSeg() {
	m := p.m
	var e expr
	if p.accept("=") {
		e = p.expression()
	}
	p.emit(func() { m.segment = evalOr(e, 0) & 0xffff })
}

func (p *parser) pokeStmt() {
	m := p.m
	a := p.expression()
	p.expect(",")
	v := p.expression()
	p.emit(func() {
		n := v().int()
		if n < 0 || n > 255 {
			fail(5)
		}
		m.poke(m.address(a().int()), byte(n))
	})
}

func init() { statements["POKE"] = (*parser).pokeStmt }

func init() {
	functions["PEEK"] = func(p *parser) expr {
		a, m := p.args(1, 1)[0], p.m
		return func() Value { return intVal(int(m.mem[m.address(a().int())])) }
	}
	functions["INP"] = func(p *parser) expr {
		a, m := p.args(1, 1)[0], p.m
		return func() Value { return intVal(int(m.ports[uint16(a().int())])) }
	}
}

func (p *parser) outStmt() {
	m := p.m
	a := p.expression()
	p.expect(",")
	v := p.expression()
	p.emit(func() { m.ports[uint16(a().int())] = byte(v().int()) })
}

func init() { statements["OUT"] = (*parser).outStmt }

// waitStmt compiles WAIT port, and[, xor].
func (p *parser) waitStmt() {
	m := p.m
	a := p.list(3)
	if a[0] == nil || a[1] == nil {
		fail(22)
	}
	p.emit(func() {
		port, mask, flip := uint16(a[0]().int()), a[1]().int(), evalOr(a[2], 0)
		if (int(m.ports[port])^flip)&mask == 0 {
			m.pc-- // keep waiting; the break key still works
			m.sleep(0.01)
		}
	})
}

func init() { statements["WAIT"] = (*parser).waitStmt }

func (p *parser) bsaveStmt() {
	m := p.m
	name := p.expression()
	p.expect(",")
	a := p.expression()
	p.expect(",")
	n := p.expression()
	p.emit(func() {
		start, size := m.address(a().int()), n().int()
		if size < 0 || start+size > len(m.mem) {
			fail(5)
		}
		data := append([]byte{byte(start), byte(start >> 8), byte(start >> 16)}, m.mem[start:start+size]...)
		fsFail(os.WriteFile(fileName(name().str(), ".bin"), data, 0o644))
	})
}

func init() { statements["BSAVE"] = (*parser).bsaveStmt }

func (p *parser) bloadStmt() {
	m := p.m
	name := p.expression()
	var at expr
	if p.accept(",") {
		at = p.expression()
	}
	p.emit(func() {
		data, err := os.ReadFile(fileName(name().str(), ".bin"))
		fsFail(err)
		if len(data) < 3 {
			fail(57)
		}
		addr := int(data[0]) | int(data[1])<<8 | int(data[2])<<16
		if at != nil {
			addr = m.address(at().int())
		}
		for i, b := range data[3:] {
			m.poke(addr+i, b)
		}
	})
}

func init() { statements["BLOAD"] = (*parser).bloadStmt }

// Machine code cannot run here, so CALL, USR and MON report that clearly.
func init() {
	statements["CALL"] = func(p *parser) {
		for !p.atEnd() {
			p.next()
		}
		p.emit(func() { fail(73) })
	}
	statements["MON"] = statements["CALL"]
}

package basic

import (
	"encoding/binary"
	"io"
	"math"
	"os"
	"strings"
	"unicode/utf8"
)

const recordSize = 256

type fieldDef struct {
	v     ref
	width int
}

// toBytes encodes a string: codes below 256 are single bytes (so MKI$ data
// survives), anything else is UTF-8.
func toBytes(s string) []byte {
	var out []byte
	for _, r := range s {
		if r < 256 {
			out = append(out, byte(r))
		} else {
			out = utf8.AppendRune(out, r)
		}
	}
	return out
}

// fromBytes is the exact inverse of toBytes for binary data.
func fromBytes(b []byte) string {
	var out strings.Builder
	for len(b) > 0 {
		r, n := utf8.DecodeRune(b)
		if r < 256 || r == utf8.RuneError && n == 1 {
			r, n = rune(b[0]), 1
		}
		out.WriteRune(r)
		b = b[n:]
	}
	return out.String()
}

// justify pads or cuts s to width bytes.
func justify(s string, width int, right bool) string {
	b := toBytes(s)
	if len(b) > width {
		b = b[:width]
	}
	pad := strings.Repeat(" ", width-len(b))
	if right {
		return pad + fromBytes(b)
	}
	return fromBytes(b) + pad
}

func (m *Machine) randomFile(n int) *file {
	f := m.file(n)
	if f.random == nil {
		fail(54)
	}
	return f
}

func (p *parser) fieldStmt() {
	m := p.m
	p.accept("#")
	n := p.expression()
	var defs []fieldDef
	var widths []expr
	for p.accept(",") {
		widths = append(widths, p.expression())
		p.expect("AS")
		defs = append(defs, fieldDef{v: p.reference()})
	}
	p.emit(func() {
		f := m.randomFile(n().int())
		total := 0
		for i, w := range widths {
			defs[i].width = w().int()
			total += defs[i].width
			if defs[i].width < 0 || total > recordSize {
				fail(5)
			}
			assign(defs[i].v, strVal(strings.Repeat(" ", defs[i].width)))
		}
		f.fields = append([]fieldDef(nil), defs...)
	})
}

func init() { statements["FIELD"] = (*parser).fieldStmt }

// justifyStmt compiles LSET and RSET.
func (p *parser) justifyStmt(right bool) {
	r := p.reference()
	p.expect("=")
	e := p.expression()
	p.emit(func() {
		v := r()
		assign(r, strVal(justify(e().str(), len(toBytes(v.str())), right)))
	})
}

func init() { statements["LSET"] = func(p *parser) { p.justifyStmt(false) } }
func init() { statements["RSET"] = func(p *parser) { p.justifyStmt(true) } }

// recordIO compiles GET #n and PUT #n.
func (p *parser) recordIO(write bool) {
	m := p.m
	p.accept("#")
	n := p.expression()
	var num expr
	if p.accept(",") {
		num = p.expression()
	}
	p.emit(func() {
		f := m.randomFile(n().int())
		f.record = evalOr(num, f.record+1)
		if f.record < 1 {
			fail(5)
		}
		buf := make([]byte, recordSize)
		offset := int64(f.record-1) * recordSize
		if write {
			at := 0
			for _, d := range f.fields {
				copy(buf[at:at+d.width], toBytes(d.v().str()))
				at += d.width
			}
			_, err := f.random.WriteAt(buf, offset)
			fsFail(err)
			return
		}
		if _, err := f.random.ReadAt(buf, offset); err != nil && err != io.EOF {
			fail(57)
		}
		at := 0
		for _, d := range f.fields {
			assign(d.v, strVal(fromBytes(buf[at:at+d.width])))
			at += d.width
		}
	})
}

func openRandom(name string) *file {
	h, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE, 0o644)
	fsFail(err)
	return &file{random: h}
}

// packFunction compiles MKI$, MKS$ and MKD$.
func packFunction(size int) func(*parser) expr {
	return func(p *parser) expr {
		a := p.args(1, 1)[0]
		return func() Value {
			b := make([]byte, 8)
			switch size {
			case 2:
				binary.LittleEndian.PutUint16(b, uint16(coerce(a(), '%').int()))
			case 4:
				binary.LittleEndian.PutUint32(b, math.Float32bits(float32(a().num())))
			default:
				binary.LittleEndian.PutUint64(b, math.Float64bits(a().num()))
			}
			var s []rune
			for _, c := range b[:size] {
				s = append(s, rune(c))
			}
			return strVal(string(s))
		}
	}
}

// unpackFunction compiles CVI, CVS and CVD.
func unpackFunction(size int) func(*parser) expr {
	return func(p *parser) expr {
		a := p.args(1, 1)[0]
		return func() Value {
			b := toBytes(a().str())
			if len(b) < size {
				fail(5)
			}
			switch size {
			case 2:
				return intVal(int(int16(binary.LittleEndian.Uint16(b))))
			case 4:
				return numResult(float64(math.Float32frombits(binary.LittleEndian.Uint32(b))), '!')
			}
			return numResult(math.Float64frombits(binary.LittleEndian.Uint64(b)), '#')
		}
	}
}

func init() {
	functions["MKI$"], functions["CVI"] = packFunction(2), unpackFunction(2)
	functions["MKS$"], functions["CVS"] = packFunction(4), unpackFunction(4)
	functions["MKD$"], functions["CVD"] = packFunction(8), unpackFunction(8)
	functions["LOC"] = func(p *parser) expr {
		a, m := p.args(1, 1)[0], p.m
		return func() Value { return intVal(m.file(a().int()).record) }
	}
}

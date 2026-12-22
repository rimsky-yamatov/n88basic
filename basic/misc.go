package basic

import "os"

// printer appends LPRINT and LLIST output to printer.txt.
func (m *Machine) printer() writer {
	return writer{
		write: func(s string) {
			f, err := os.OpenFile("printer.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			fsFail(err)
			defer f.Close()
			_, err = f.WriteString(s)
			fsFail(err)
			for _, r := range s {
				if r == '\n' {
					m.printColumn = 0
				} else {
					m.printColumn += runeWidth(r)
				}
			}
		},
		column: func() int { return m.printColumn },
		width:  func() int { return 80 },
	}
}

func (p *parser) lprintStmt() {
	p.printTo(p.m.printer)
}

func (p *parser) llistStmt() {
	m := p.m
	lo, hi := p.lineRange()
	p.emit(func() {
		out := m.printer()
		for _, n := range m.lineNumbers() {
			if n >= lo && n <= hi {
				out.write(formatNumber(intVal(n)) + " " + m.prog[n] + "\n")
			}
		}
	})
}

// searchFunction compiles SEARCH(array, value [,start]).
func (p *parser) searchFunction() expr {
	m := p.m
	p.expect("(")
	name, _ := m.varType(p.next().s + "")
	p.expect(",")
	want := p.expression()
	var start expr
	if p.accept(",") {
		start = p.expression()
	}
	p.expect(")")
	return func() Value {
		a := m.arrays[name]
		if a == nil || len(a.dims) != 1 {
			fail(5)
		}
		v := want()
		for i := evalOr(start, a.base); i >= a.base && i <= a.dims[0]; i++ {
			if compare("=", *a.element([]int{i}), v).N != 0 {
				return intVal(i)
			}
		}
		return intVal(-1)
	}
}

// mapFunction compiles PMAP(value, mode): 0 and 1 give screen X and Y from
// world coordinates, 2 and 3 the reverse.
func (p *parser) mapFunction() expr {
	a := p.args(2, 2)
	m := p.m
	return func() Value {
		x, mode := a[0]().num(), a[1]().int()
		if mode < 0 || mode > 3 {
			fail(5)
		}
		v, c := m.view, m.view.clip
		if !v.hasWindow {
			return sngVal(x)
		}
		from, to := []float64{v.wx0, v.wx1, float64(c.x0), float64(c.x1)}, []int{0, 2}
		if mode%2 == 1 {
			from = []float64{v.wy0, v.wy1, float64(c.y0), float64(c.y1)}
		}
		if mode >= 2 {
			to = []int{2, 0}
		}
		i, j := to[0], to[1]
		return sngVal(from[j] + (x-from[i])*(from[j+1]-from[j])/(from[i+1]-from[i]))
	}
}

func init() {
	statements["LPRINT"] = (*parser).lprintStmt
	statements["LLIST"] = (*parser).llistStmt
	functions["SEARCH"] = (*parser).searchFunction
	functions["PMAP"] = (*parser).mapFunction
}

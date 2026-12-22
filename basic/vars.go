package basic

// ref returns a pointer to a variable or array element at run time.
type ref func() *Value

type array struct {
	dims []int // upper bounds
	data []Value
	base int
	img  *picture // set by GET@
}

func zero(t byte) Value { return Value{T: t} }

func (m *Machine) dim(name string, t byte, bounds []int) *array {
	size := 1
	for _, b := range bounds {
		if b < m.base {
			fail(9)
		}
		size *= b - m.base + 1
		if size > 1<<20 || size <= 0 {
			fail(7)
		}
	}
	a := &array{dims: bounds, data: make([]Value, size), base: m.base}
	for i := range a.data {
		a.data[i] = zero(t)
	}
	m.arrays[name] = a
	return a
}

func (a *array) element(at []int) *Value {
	if len(at) != len(a.dims) {
		fail(9)
	}
	off := 0
	for i, x := range at {
		if x < a.base || x > a.dims[i] {
			fail(9)
		}
		off = off*(a.dims[i]-a.base+1) + x - a.base
	}
	return &a.data[off]
}

func (m *Machine) clearVars() {
	m.vars = map[string]*Value{}
	m.arrays = map[string]*array{}
	m.fns = map[string]*userFn{}
	m.forStack, m.gosubStack = nil, nil
	m.dataPos, m.base = 0, 0
	for i := range m.defType {
		m.defType[i] = '!'
	}
}

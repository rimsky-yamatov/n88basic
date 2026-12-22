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

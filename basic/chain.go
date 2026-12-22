package basic

// chain loads another program, keeping the COMMON variables (or all of them).
func (m *Machine) chain(s chainSignal) error {
	lines, err := m.readProgram(s.name)
	if err != nil {
		return err
	}
	vars, arrays := m.vars, m.arrays
	if !s.all {
		vars, arrays = map[string]*Value{}, map[string]*array{}
		for name := range m.common {
			if v, ok := m.vars[name]; ok {
				vars[name] = v
			}
			if a, ok := m.arrays[name]; ok {
				arrays[name] = a
			}
		}
	}
	m.prog = lines
	m.clearVars()
	m.vars, m.arrays = vars, arrays
	m.changed()
	m.compile()
	m.pc = 0
	if s.line > 0 {
		m.pc = m.target(s.line)
	}
	return nil
}

type chainSignal struct {
	name string
	line int
	all  bool
}

func (p *parser) chainStmt() {
	name := p.expression()
	var line expr
	all := false
	if p.accept(",") {
		line = p.optional()
		if p.accept(",") {
			p.expect("ALL")
			all = true
		}
	}
	p.emit(func() { panic(chainSignal{name().str(), evalOr(line, 0), all}) })
}

func init() { statements["CHAIN"] = (*parser).chainStmt }

func (p *parser) commonStmt() {
	m := p.m
	var names []string
	for {
		t := p.next()
		if t.k != tWord {
			fail(2)
		}
		name, _ := m.varType(t.s)
		if p.accept("(") {
			p.expect(")")
		}
		names = append(names, name)
		if !p.accept(",") {
			break
		}
	}
	p.emit(func() {
		for _, n := range names {
			m.common[n] = true
		}
	})
}

func init() { statements["COMMON"] = (*parser).commonStmt }

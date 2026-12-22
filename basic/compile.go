package basic

func (p *parser) emit(fn func()) { p.m.code = append(p.m.code, instr{line: p.line, fn: fn}) }

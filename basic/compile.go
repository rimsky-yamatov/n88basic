package basic

// statements maps a keyword to the function compiling that statement.
var statements = map[string]func(*parser){}

func (p *parser) emit(fn func()) { p.m.code = append(p.m.code, instr{line: p.line, fn: fn}) }

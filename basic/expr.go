package basic

var precedence = [][]string{
	{"IMP"}, {"EQV"}, {"XOR"}, {"OR"}, {"AND"}, nil /* NOT */, {"=", "<>", "<", ">", "<=", ">="},
	{"+", "-"}, {"MOD"}, {"\\"}, {"*", "/"},
}

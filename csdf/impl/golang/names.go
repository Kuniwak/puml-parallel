package golang

import (
	"go/token"
	"unicode"
)

// exportedName is name as an exported Go identifier: the letters, digits
// and underscores it has, the first in upper case, with Process before them
// when the first has no upper case or is not a letter.
func exportedName(name string) string {
	var rs []rune
	for _, r := range name {
		if r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			rs = append(rs, r)
		}
	}
	if len(rs) == 0 {
		return "Process"
	}
	rs[0] = unicode.ToUpper(rs[0])
	if !unicode.IsUpper(rs[0]) {
		return "Process" + string(rs)
	}
	return string(rs)
}

// memberName is the name of a diagram, a state variable, as the field of a
// Go struct: the name, with _ after a Go keyword.
func memberName(name string) string {
	if token.IsKeyword(name) {
		return name + "_"
	}
	return name
}

// generatedLocals are the local variables generated code declares itself,
// which a field of an event is named apart from.
var generatedLocals = map[string]bool{"s": true, "p": true, "i": true, "vs": true, "ok": true}

// localName is the name of a diagram, a field of an event, as a local Go
// variable: the name, with _ after a Go keyword, a predeclared identifier
// or a local variable the generated code declares.
func localName(name string) string {
	if token.IsKeyword(name) || predeclared[name] || generatedLocals[name] {
		return name + "_"
	}
	return name
}

var predeclared = map[string]bool{
	"any": true, "bool": true, "byte": true, "comparable": true, "complex64": true,
	"complex128": true, "error": true, "float32": true, "float64": true, "int": true,
	"int8": true, "int16": true, "int32": true, "int64": true, "rune": true,
	"string": true, "uint": true, "uint8": true, "uint16": true, "uint32": true,
	"uint64": true, "uintptr": true, "true": true, "false": true, "iota": true,
	"nil": true, "append": true, "cap": true, "clear": true, "close": true,
	"complex": true, "copy": true, "delete": true, "imag": true, "len": true,
	"make": true, "max": true, "min": true, "new": true, "panic": true,
	"print": true, "println": true, "real": true, "recover": true,
}

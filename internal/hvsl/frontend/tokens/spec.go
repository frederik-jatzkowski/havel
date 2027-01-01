//go:build gosetta

package tokens

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Spec() *gosetta.TokenSpec {
	f := gosetta.Syntax().TokenFactory(build.Types())

	return f.Spec(
		f.Symbol("Func", "func"),
		f.Symbol("Let", "let"),
		f.Symbol("Return", "return"),
		f.Symbol("If", "if"),
		f.Symbol("Else", "else"),
		f.Symbol("For", "for"),
		f.Symbol("Type", "type"),
		f.Symbol("Struct", "struct"),
		// The families of operations. The operations themselves are identifiers.
		f.Symbol("Debug", "debug"),
		f.Symbol("Literal", "literal"),
		f.Symbol("Alu", "alu"),
		f.Symbol("Mem", "mem"),
		f.Symbol("Call", "call"),
		f.Symbol("LParen", "("),
		f.Symbol("RParen", ")"),
		f.Symbol("LBrace", "{"),
		f.Symbol("RBrace", "}"),
		f.Symbol("LBracket", "["),
		f.Symbol("RBracket", "]"),
		f.Symbol("Comma", ","),
		f.Symbol("Semicolon", ";"),
		f.Symbol("Dot", "."),
		f.Symbol("Star", "*"),
		f.Symbol("Arrow", "->"),
		f.Pattern("Ident", "[_a-zA-Z][_a-zA-Z0-9]*", f.String("Name")),
		f.Pattern("Number", "0b[01]+|0x[0-9a-f]+|[0-9]+", f.String("Text")),
		f.Skip("Whitespace", "[ \t\r\n]+"),
		f.Skip("Comment", "//[^\n]*"),
	)
}

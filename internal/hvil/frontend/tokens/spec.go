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
		f.Symbol("Declare", "declare"),
		f.Symbol("Block", "block"),
		f.Symbol("Return", "return"),
		f.Symbol("If", "if"),
		f.Symbol("Then", "then"),
		f.Symbol("Else", "else"),
		f.Symbol("Goto", "goto"),
		// The families of operations. The operations themselves are identifiers.
		f.Symbol("Mem", "mem"),
		f.Symbol("Alu", "alu"),
		f.Symbol("Call", "call"),
		f.Symbol("Debug", "debug"),
		// With these words reserved, the first token of an argument tells its kind.
		f.Symbol("Byte", "byte"),
		f.Symbol("Ref", "ref"),
		f.Symbol("Self", "self"),
		f.Symbol("LParen", "("),
		f.Symbol("RParen", ")"),
		f.Symbol("LBracket", "["),
		f.Symbol("RBracket", "]"),
		f.Symbol("LBrace", "{"),
		f.Symbol("RBrace", "}"),
		f.Symbol("Colon", ":"),
		f.Symbol("Comma", ","),
		f.Symbol("Semicolon", ";"),
		f.Symbol("Dollar", "$"),
		f.Symbol("Assign", "="),
		f.Symbol("Dot", "."),
		f.Pattern("Ident", "[a-z][_a-z0-9]*", f.String("Name")),
		f.Pattern("Number", "0b[01]+|0x[0-9a-f]+|[0-9]+", f.String("Text")),
		f.Skip("Whitespace", "[ \t\r\n]+"),
		f.Skip("Comment", "//[^\n]*"),
	)
}

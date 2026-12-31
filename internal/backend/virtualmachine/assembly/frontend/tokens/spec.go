//go:build gosetta

package tokens

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Spec() *gosetta.TokenSpec {
	f := gosetta.Syntax().TokenFactory(build.Types())

	return f.Spec(
		f.Symbol("Static", ".static"),
		f.Symbol("Code", ".code"),
		f.Symbol("Byte", "byte"),
		f.Symbol("LParen", "("),
		f.Symbol("RParen", ")"),
		f.Symbol("Colon", ":"),
		f.Symbol("Ampersand", "&"),
		f.Pattern("Register", "r[0-9]+|pc|sp", f.String("Name")),
		f.Pattern("Ident", "[a-zA-Z_][a-zA-Z0-9_.]*", f.String("Name")),
		f.Pattern("Number", "0b[01]+|0x[0-9a-f]+|[0-9]+", f.String("Text")),
		// A line break also covers the blank lines and the indentation after it.
		f.Pattern("Newline", "\n[ \t\r\n]*"),
		f.Skip("Whitespace", "[ \t\r]+"),
		f.Skip("Comment", "//[^\n]*"),
	)
}

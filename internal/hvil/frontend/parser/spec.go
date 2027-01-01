//go:build gosetta

package parser

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/cst"
)

func Spec() *gosetta.ParserSpec {
	return gosetta.Syntax().SyntaxFactory(build.Types()).Parser(cst.Spec())
}

//go:build gosetta

package parser

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend/syntax"
	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Spec() *gosetta.ParserSpec {
	return gosetta.Syntax().SyntaxFactory(build.Types()).Parser(syntax.Spec())
}

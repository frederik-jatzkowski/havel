//go:build gosetta

package functionscope

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
)

// Spec collects the functions. Each one is visible in the whole program.
func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(ast.Spec())

	return f.Pass(
		f.Declarations(
			f.Declare(ast.Function.UseName, f.VisibleIn[ast.Program]()),
		),
		f.Scopes(
			f.IndependentScope[ast.Program](),
		),
	)
}

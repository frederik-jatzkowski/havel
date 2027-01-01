//go:build gosetta

package variablescope

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
)

// Spec collects the variables. Parameters and locals share a scope and can shadow globals.
func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(ast.Spec())

	return f.Pass(
		f.Declarations(
			f.Declare(ast.Global.UseName, f.VisibleAfter[ast.Global]()),
			f.Declare(ast.Variable.UseName, f.VisibleIn[ast.Function]()),
		),
		f.Scopes(
			f.IndependentScope[ast.Program](),
			f.ShadowingScope[ast.Function](),
		),
	)
}

//go:build gosetta

package blockscope

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
)

// Spec collects the blocks. Each one is visible in its function.
func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(ast.Spec())

	return f.Pass(
		f.Declarations(
			f.Declare(ast.Block.UseName, f.VisibleIn[ast.Function]()),
		),
		f.Scopes(
			f.IndependentScope[ast.Function](),
		),
	)
}

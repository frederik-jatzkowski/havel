//go:build gosetta

package registerscope

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
)

// Spec collects the registers. Each one is visible in its block, after the instruction that defines it.
func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(ast.Spec())

	return f.Pass(
		f.Declarations(
			f.Declare(ast.RegisterWrite.UseName, f.VisibleAfter[ast.Instruction]()),
		),
		f.Scopes(
			f.IndependentScope[ast.Block](),
		),
	)
}

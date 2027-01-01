//go:build gosetta

package scope

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
)

// Spec collects functions, blocks, variables and registers. Each of them has its own namespace.
func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(ast.Spec())

	return f.Pass(
		// A function is visible in the whole program.
		f.Namespace("functions",
			f.Declarations(f.Declare(ast.Function.UseName, f.VisibleIn[ast.Program]())),
			f.Scopes(f.IndependentScope[ast.Program]()),
		),
		// A block is visible in its function.
		f.Namespace("blocks",
			f.Declarations(f.Declare(ast.Block.UseName, f.VisibleIn[ast.Function]())),
			f.Scopes(f.IndependentScope[ast.Function]()),
		),
		// Parameters and locals share a scope and can shadow globals.
		f.Namespace("variables",
			f.Declarations(
				f.Declare(ast.Global.UseName, f.VisibleAfter[ast.Global]()),
				f.Declare(ast.Variable.UseName, f.VisibleIn[ast.Function]()),
			),
			f.Scopes(f.IndependentScope[ast.Program](), f.ShadowingScope[ast.Function]()),
		),
		// A register is visible in its block, after the instruction that defines it.
		f.Namespace("registers",
			f.Declarations(f.Declare(ast.RegisterWrite.UseName, f.VisibleAfter[ast.Instruction]())),
			f.Scopes(f.IndependentScope[ast.Block]()),
		),
	)
}

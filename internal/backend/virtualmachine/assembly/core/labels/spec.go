//go:build gosetta

package labels

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
)

// Spec collects the labels. Each one is visible in the whole program.
func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(ast.Spec())

	return f.Pass(f.Namespace("labels",
		f.Declarations(f.Declare(ast.Label.UseName, f.VisibleIn[ast.Program]())),
		f.Scopes(f.IndependentScope[ast.Program]()),
	))
}

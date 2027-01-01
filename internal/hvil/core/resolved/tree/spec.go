//go:build gosetta

package resolvedtree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/scope/model"
)

// Spec adds the key of the declaration to each declaration and use.
func Spec() *gosetta.AttrTreeSpec[scopemodel.Key] {
	f := gosetta.Attributes().TreeFactory[scopemodel.Key]()

	return f.From(ast.Spec(), "Key",
		f.On[ast.Function](),
		f.On[ast.Block](),
		f.On[ast.Global](),
		f.On[ast.Variable](),
		f.On[ast.RegisterWrite](),
		f.On[ast.CallLocal](),
		f.On[ast.CallPtr](),
		f.On[ast.Label](),
		f.On[ast.VariableWrite](),
		f.On[ast.VariableRead](),
		f.On[ast.MemPtr](),
		f.On[ast.RegisterRead](),
	)
}

//go:build gosetta

package resolvedtree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvsl/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/scope/model"
)

// Spec adds the key of the declaration to each declaration and use.
func Spec() *gosetta.AttrTreeSpec[scopemodel.Key] {
	f := gosetta.Attributes().TreeFactory[scopemodel.Key]()

	return f.From(ast.Spec(), "Key",
		f.On[ast.BuiltinType](),
		f.On[ast.Struct](),
		f.On[ast.Function](),
		f.On[ast.Parameter](),
		f.On[ast.Let](),
		f.On[ast.NamedType](),
		f.On[ast.VariableRead](),
		f.On[ast.VariableName](),
		f.On[ast.CallLocal](),
	)
}

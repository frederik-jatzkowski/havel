//go:build gosetta

package scope

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvsl/ast"
)

// Spec collects all names except fields. Functions, types and variables share one namespace, and inner scopes can
// shadow names of outer ones.
func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(ast.Spec())

	return f.Pass(f.Namespace("names",
		f.Declarations(
			f.Declare(ast.BuiltinType.UseName, f.VisibleIn[ast.Program]()),
			f.Declare(ast.Struct.UseName, f.VisibleIn[ast.Program]()),
			f.Declare(ast.Function.UseName, f.VisibleIn[ast.Program]()),
			f.Declare(ast.Parameter.UseName, f.VisibleAfter[ast.Signature]()),
			f.Declare(ast.Let.UseName, f.VisibleAfter[ast.Let]()),
		),
		f.Scopes(
			f.IndependentScope[ast.Program](),
			f.ShadowingScope[ast.Function](),
			f.ShadowingScope[ast.Body](),
		),
	))
}

//go:build gosetta

package functions

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/functions/tree"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/functionscope"
)

func Spec() *gosetta.AttrSpec {
	table := functionscope.Spec()
	f := gosetta.Attributes().PassFactory(functionstree.Spec(), ast.Spec())

	return f.Pass(f.Rules(
		f.For[ast.Function]().FromDeclaration(table),
		f.For[ast.CallLocal]().FromReference(table, ast.CallLocal.UseFunction),
		f.For[ast.CallPtr]().FromReference(table, ast.CallPtr.UseFunction),
	))
}

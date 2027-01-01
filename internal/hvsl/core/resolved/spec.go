//go:build gosetta

package resolved

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvsl/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved/tree"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/scope"
)

func Spec() *gosetta.AttrSpec {
	table := scope.Spec()
	f := gosetta.Attributes().PassFactory(resolvedtree.Spec(), ast.Spec())

	return f.Pass(f.Rules(
		f.For[ast.BuiltinType]().FromDeclaration(table),
		f.For[ast.Struct]().FromDeclaration(table),
		f.For[ast.Function]().FromDeclaration(table),
		f.For[ast.Parameter]().FromDeclaration(table),
		f.For[ast.Let]().FromDeclaration(table),
		f.For[ast.NamedType]().FromReference(table, "names", ast.NamedType.UseName),
		f.For[ast.VariableRead]().FromReference(table, "names", ast.VariableRead.UseName),
		f.For[ast.VariableName]().FromReference(table, "names", ast.VariableName.UseName),
		f.For[ast.CallLocal]().FromReference(table, "names", ast.CallLocal.UseFunction),
	))
}

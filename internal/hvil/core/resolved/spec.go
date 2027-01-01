//go:build gosetta

package resolved

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/resolved/tree"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/scope"
)

func Spec() *gosetta.AttrSpec {
	table := scope.Spec()
	f := gosetta.Attributes().PassFactory(resolvedtree.Spec(), ast.Spec())

	return f.Pass(f.Rules(
		f.For[ast.Function]().FromDeclaration(table),
		f.For[ast.Block]().FromDeclaration(table),
		f.For[ast.Global]().FromDeclaration(table),
		f.For[ast.Variable]().FromDeclaration(table),
		f.For[ast.RegisterWrite]().FromDeclaration(table),
		f.For[ast.CallLocal]().FromReference(table, "functions", ast.CallLocal.UseFunction),
		f.For[ast.CallPtr]().FromReference(table, "functions", ast.CallPtr.UseFunction),
		f.For[ast.Label]().FromReference(table, "blocks", ast.Label.UseName),
		f.For[ast.VariableWrite]().FromReference(table, "variables", ast.VariableWrite.UseName),
		f.For[ast.VariableRead]().FromReference(table, "variables", ast.VariableRead.UseName),
		f.For[ast.MemPtr]().FromReference(table, "variables", ast.MemPtr.UseVariable),
		f.For[ast.RegisterRead]().FromReference(table, "registers", ast.RegisterRead.UseName),
	))
}

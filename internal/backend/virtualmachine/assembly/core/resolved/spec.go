//go:build gosetta

package resolved

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/labels"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/resolved/tree"
)

func Spec() *gosetta.AttrSpec {
	table := labels.Spec()
	f := gosetta.Attributes().PassFactory(resolvedtree.Spec(), ast.Spec())

	return f.Pass(f.Rules(
		f.For[ast.Label]().FromDeclaration(table),
		f.For[ast.LabelAddress]().FromReference(table, ast.LabelAddress.UseLabel),
		f.For[ast.Jump]().FromReference(table, ast.Jump.UseLabel),
		f.For[ast.JumpIf]().FromReference(table, ast.JumpIf.UseLabel),
		f.For[ast.LoadLabel]().FromReference(table, ast.LoadLabel.UseLabel),
	))
}

//go:build gosetta

package resolvedtree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/labels/model"
)

// Spec adds the key of the label to its definition and to every use.
func Spec() *gosetta.AttrTreeSpec[labelsmodel.Key] {
	f := gosetta.Attributes().TreeFactory[labelsmodel.Key]()

	return f.From(ast.Spec(), "Key",
		f.On[ast.Label](),
		f.On[ast.LabelAddress](),
		f.On[ast.Jump](),
		f.On[ast.JumpIf](),
		f.On[ast.LoadLabel](),
	)
}

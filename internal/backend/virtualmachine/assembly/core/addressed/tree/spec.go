//go:build gosetta

package addressedtree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/resolved/model"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/resolved/tree"
)

// Spec adds the address of each item, counted in instruction words.
func Spec() *gosetta.AttrTreeSpec[uint64] {
	f := gosetta.Attributes().TreeFactory[uint64]()

	return f.From(resolvedtree.Spec(), "Address",
		f.On[resolvedmodel.Label](),
		f.On[resolvedmodel.NoOperands](),
		f.On[resolvedmodel.OneRegister](),
		f.On[resolvedmodel.RegisterImmediate](),
		f.On[resolvedmodel.TwoRegisters](),
		f.On[resolvedmodel.ThreeRegisters](),
		f.On[resolvedmodel.Literal](),
		f.On[resolvedmodel.Jump](),
		f.On[resolvedmodel.JumpIf](),
		f.On[resolvedmodel.LoadLabel](),
		f.On[resolvedmodel.Call](),
	)
}

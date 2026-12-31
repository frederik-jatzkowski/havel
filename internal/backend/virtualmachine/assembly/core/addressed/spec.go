//go:build gosetta

package addressed

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/addressed/counter"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/addressed/tree"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/resolved"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/resolved/model"
)

func Spec() *gosetta.StatefulAttrSpec {
	f := gosetta.Attributes().StatefulPassFactory[uint64](addressedtree.Spec(), resolved.Spec())

	return f.Pass(counter.Start, f.Rules(
		f.For[resolvedmodel.Label]().Compute(counter.Label),
		f.For[resolvedmodel.NoOperands]().Compute(counter.NoOperands),
		f.For[resolvedmodel.OneRegister]().Compute(counter.OneRegister),
		f.For[resolvedmodel.RegisterImmediate]().Compute(counter.RegisterImmediate),
		f.For[resolvedmodel.TwoRegisters]().Compute(counter.TwoRegisters),
		f.For[resolvedmodel.ThreeRegisters]().Compute(counter.ThreeRegisters),
		f.For[resolvedmodel.Literal]().Compute(counter.Literal),
		f.For[resolvedmodel.Jump]().Compute(counter.Jump),
		f.For[resolvedmodel.JumpIf]().Compute(counter.JumpIf),
		f.For[resolvedmodel.LoadLabel]().Compute(counter.LoadLabel),
		f.For[resolvedmodel.Call]().Compute(counter.Call),
	))
}

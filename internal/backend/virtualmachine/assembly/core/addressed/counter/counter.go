// Package counter gives each item its address by adding up the words before it.
package counter

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/addressed/model"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/resolved/model"
	"github.com/frederik-jatzkowski/havel/internal/build"
)

type Step struct{ Attribute, State uint64 }

type outcome = lean.Result[Step, build.Diagnostics]

func Start(_ resolvedmodel.Program) uint64 { return 0 }

func Label(address uint64, _ addressedmodel.Label) outcome { return advance(address, 0) }

func Literal(address uint64, node addressedmodel.Literal) outcome {
	switch node.Size {
	case 4:
		return advance(address, 2)
	case 8:
		return advance(address, 3)
	}

	return advance(address, 1)
}

func LoadLabel(address uint64, _ addressedmodel.LoadLabel) outcome { return advance(address, 3) }

func NoOperands(address uint64, _ addressedmodel.NoOperands) outcome { return advance(address, 1) }

func OneRegister(address uint64, _ addressedmodel.OneRegister) outcome { return advance(address, 1) }

func RegisterImmediate(address uint64, _ addressedmodel.RegisterImmediate) outcome {
	return advance(address, 1)
}

func TwoRegisters(address uint64, _ addressedmodel.TwoRegisters) outcome { return advance(address, 1) }

func ThreeRegisters(address uint64, _ addressedmodel.ThreeRegisters) outcome {
	return advance(address, 1)
}

func Jump(address uint64, _ addressedmodel.Jump) outcome { return advance(address, 1) }

func JumpIf(address uint64, _ addressedmodel.JumpIf) outcome { return advance(address, 1) }

func Call(address uint64, _ addressedmodel.Call) outcome { return advance(address, 1) }

func advance(address, words uint64) outcome {
	return lean.Ok[Step, build.Diagnostics](Step{Attribute: address, State: address + words})
}

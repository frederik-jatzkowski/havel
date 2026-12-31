//go:build gosetta

package checked

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/checked/model"
)

func Spec() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(ast.Spec())

	return f.Pass(
		f.Check(checkedmodel.Number),
		f.Check(checkedmodel.NoOperands),
		f.Check(checkedmodel.OneRegister),
		f.Check(checkedmodel.RegisterImmediate),
		f.Check(checkedmodel.TwoRegisters),
		f.Check(checkedmodel.ThreeRegisters),
		f.Check(checkedmodel.Literal),
		f.Check(checkedmodel.JumpIf),
		f.Check(checkedmodel.LoadLabel),
		f.Check(checkedmodel.Call),
	)
}

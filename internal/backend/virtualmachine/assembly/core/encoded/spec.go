//go:build gosetta

package encoded

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/encoded/model"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/image"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/located"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/located/model"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[encodedmodel.Context](located.Spec(), image.Spec())
	addresses := located.Spec()
	program, address := f.For[locatedmodel.Program](), f.For[locatedmodel.LabelAddress]()
	jump, jumpIf, loadLabel := f.For[locatedmodel.Jump](), f.For[locatedmodel.JumpIf](), f.For[locatedmodel.LoadLabel]()

	return f.Pass(encodedmodel.InitialContext,
		program.Build(image.MakeImage,
			program.Splice[uint8](locatedmodel.Program.UseStatic),
			program.Splice[image.Word](locatedmodel.Program.UseCode)),

		f.For[locatedmodel.Number]().Compute(encodedmodel.Number),
		address.Call(encodedmodel.LabelAddress, address.Field(locatedmodel.LabelAddress.UseKey), address.IndexValue(addresses)),

		f.For[locatedmodel.Label]().Compute(encodedmodel.Label),
		f.For[locatedmodel.NoOperands]().Compute(encodedmodel.NoOperands),
		f.For[locatedmodel.OneRegister]().Compute(encodedmodel.OneRegister),
		f.For[locatedmodel.RegisterImmediate]().Compute(encodedmodel.RegisterImmediate),
		f.For[locatedmodel.TwoRegisters]().Compute(encodedmodel.TwoRegisters),
		f.For[locatedmodel.ThreeRegisters]().Compute(encodedmodel.ThreeRegisters),
		f.For[locatedmodel.Literal]().Compute(encodedmodel.Literal),
		f.For[locatedmodel.Call]().Compute(encodedmodel.Call),
		jump.Call(encodedmodel.Jump, jump.Field(locatedmodel.Jump.UseSpan),
			jump.Field(locatedmodel.Jump.UseAddress), jump.Field(locatedmodel.Jump.UseKey), jump.IndexValue(addresses)),
		jumpIf.Call(encodedmodel.JumpIf, jumpIf.Field(locatedmodel.JumpIf.UseSpan), jumpIf.Field(locatedmodel.JumpIf.UseCondition),
			jumpIf.Field(locatedmodel.JumpIf.UseAddress), jumpIf.Field(locatedmodel.JumpIf.UseKey), jumpIf.IndexValue(addresses)),
		loadLabel.Call(encodedmodel.LoadLabel, loadLabel.Field(locatedmodel.LoadLabel.UseSpan), loadLabel.Field(locatedmodel.LoadLabel.UseRegister),
			loadLabel.Field(locatedmodel.LoadLabel.UseKey), loadLabel.IndexValue(addresses)),
	)
}

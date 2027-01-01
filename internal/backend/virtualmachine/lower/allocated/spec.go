//go:build gosetta

package allocated

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/allocated/model"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/machine"
	"github.com/frederik-jatzkowski/havel/internal/hvil/mir"
)

// Spec chooses the registers, block by block.
func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[allocatedmodel.Context](mir.Spec(), machine.Spec())
	program, global, function, variable := f.For[mir.Program](), f.For[mir.Global](), f.For[mir.Function](), f.For[mir.Variable]()
	number, globalAddress, pointer := f.For[mir.Number](), f.For[mir.GlobalAddress](), f.For[mir.FunctionPointer]()

	return f.Pass(allocatedmodel.InitialContext,
		program.Build(machine.MakeProgram,
			program.Child[lean.List[machine.Global]](mir.Program.UseGlobals),
			program.Child[lean.List[machine.Function]](mir.Program.UseFunctions)),
		global.Build(machine.MakeGlobal, global.Field(mir.Global.UseSpan), global.Field(mir.Global.UseName),
			global.Field(mir.Global.UseSize), global.Child[lean.Option[machine.Constant]](mir.Global.UseInitial)),
		number.Build(machine.MakeNumber, number.Field(mir.Number.UseValue)),
		globalAddress.Build(machine.MakeGlobalAddress, globalAddress.Field(mir.GlobalAddress.UseGlobal)),
		pointer.Build(machine.MakeFunctionPointer, pointer.Field(mir.FunctionPointer.UseFunction)),
		function.Build(machine.MakeFunction, function.Field(mir.Function.UseSpan), function.Field(mir.Function.UseName),
			function.Child[lean.List[machine.Variable]](mir.Function.UseParameters),
			function.Child[lean.List[machine.Variable]](mir.Function.UseLocals),
			function.Child[lean.List[machine.Block]](mir.Function.UseBlocks)),
		variable.Build(machine.MakeVariable, variable.Field(mir.Variable.UseSpan), variable.Field(mir.Variable.UseName), variable.Field(mir.Variable.UseSize)),
		f.For[mir.Block]().Compute(allocatedmodel.Block),
	)
}

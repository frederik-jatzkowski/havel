//go:build gosetta

package expanded

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/core/expanded/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/identified"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/identified/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/mir"
)

// Spec expands each instruction to simple ones that work on registers.
func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[expandedmodel.Context](identified.Spec(), mir.Spec())
	program, global, function := f.For[identifiedmodel.Program](), f.For[identifiedmodel.Global](), f.For[identifiedmodel.Function]()
	variable, block := f.For[identifiedmodel.Variable](), f.For[identifiedmodel.Block]()
	number, globalAddress, pointer := f.For[identifiedmodel.Number](), f.For[identifiedmodel.GlobalAddress](), f.For[identifiedmodel.FunctionPointer]()

	return f.Pass(expandedmodel.InitialContext,
		program.Build(mir.MakeProgram,
			program.Child[lean.List[mir.Global]](identifiedmodel.Program.UseGlobals),
			program.Child[lean.List[mir.Function]](identifiedmodel.Program.UseFunctions)),
		global.Build(mir.MakeGlobal, global.Field(identifiedmodel.Global.UseSpan), global.Field(identifiedmodel.Global.UseName),
			global.Field(identifiedmodel.Global.UseSize), global.Child[lean.Option[mir.Constant]](identifiedmodel.Global.UseInitial)),
		number.Build(mir.MakeNumber, number.Field(identifiedmodel.Number.UseValue)),
		globalAddress.Build(mir.MakeGlobalAddress, globalAddress.Field(identifiedmodel.GlobalAddress.UseGlobal)),
		pointer.Build(mir.MakeFunctionPointer, pointer.Field(identifiedmodel.FunctionPointer.UseFunction)),

		function.Build(mir.MakeFunction, function.Field(identifiedmodel.Function.UseSpan), function.Field(identifiedmodel.Function.UseName),
			function.Child[lean.List[mir.Variable]](identifiedmodel.Function.UseParameters),
			function.Child[lean.List[mir.Variable]](identifiedmodel.Function.UseLocals),
			function.Child[lean.List[mir.Block]](identifiedmodel.Function.UseBlocks)),
		variable.Build(mir.MakeVariable, variable.Field(identifiedmodel.Variable.UseSpan),
			variable.Field(identifiedmodel.Variable.UseName), variable.Field(identifiedmodel.Variable.UseSize)),
		block.Call(expandedmodel.Block, block.Field(identifiedmodel.Block.UseSpan), block.Field(identifiedmodel.Block.UseName),
			block.Splice[mir.Instruction](identifiedmodel.Block.UseInstructions),
			block.Child[expandedmodel.Ending](identifiedmodel.Block.UseTerminator)),

		f.For[identifiedmodel.Literal]().Compute(expandedmodel.Literal),
		f.For[identifiedmodel.Move]().Compute(expandedmodel.Move),
		f.For[identifiedmodel.Binary]().Compute(expandedmodel.Binary),
		f.For[identifiedmodel.Alloc]().Compute(expandedmodel.Alloc),
		f.For[identifiedmodel.Free]().Compute(expandedmodel.Free),
		f.For[identifiedmodel.Load]().Compute(expandedmodel.Load),
		f.For[identifiedmodel.Store]().Compute(expandedmodel.Store),
		f.For[identifiedmodel.Copy]().Compute(expandedmodel.Copy),
		f.For[identifiedmodel.AddressOf]().Compute(expandedmodel.AddressOf),
		f.For[identifiedmodel.FunctionAddress]().Compute(expandedmodel.FunctionAddress),
		f.For[identifiedmodel.ElementAddress]().Compute(expandedmodel.ElementAddress),
		f.For[identifiedmodel.Call]().Compute(expandedmodel.Call),
		f.For[identifiedmodel.Dump]().Compute(expandedmodel.Dump),

		f.For[identifiedmodel.Return]().Compute(expandedmodel.Return),
		f.For[identifiedmodel.Goto]().Compute(expandedmodel.Goto),
		f.For[identifiedmodel.If]().Compute(expandedmodel.If),
	)
}

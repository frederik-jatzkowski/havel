//go:build gosetta

package checked

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/core/checked/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/registers"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/registers/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/typed"
)

// Spec checks all types and translates to the typed tree, which has none.
func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[checkedmodel.Context](registers.Spec(), typed.Spec())
	program, function, block := f.For[registersmodel.Program](), f.For[registersmodel.Function](), f.For[registersmodel.Block]()
	instruction, returns := f.For[registersmodel.Instruction](), f.For[registersmodel.Return]()

	return f.Pass(checkedmodel.InitialContext,
		program.Build(typed.MakeProgram,
			program.Child[lean.List[typed.Global]](registersmodel.Program.UseGlobals),
			program.Child[lean.List[typed.Function]](registersmodel.Program.UseFunctions)),
		f.For[registersmodel.Global]().Compute(checkedmodel.Global),
		function.Build(typed.MakeFunction, function.Field(registersmodel.Function.UseSpan), function.Field(registersmodel.Function.UseName),
			function.Child[lean.List[typed.Variable]](registersmodel.Function.UseParameters),
			function.Child[lean.List[typed.Variable]](registersmodel.Function.UseLocals),
			function.Child[lean.List[typed.Block]](registersmodel.Function.UseBlocks)),
		f.For[registersmodel.Variable]().Compute(checkedmodel.Variable),
		block.Build(typed.MakeBlock, block.Field(registersmodel.Block.UseSpan), block.Field(registersmodel.Block.UseName),
			block.Splice[typed.Instruction](registersmodel.Block.UseInstructions),
			block.Child[typed.Terminator](registersmodel.Block.UseTerminator)),

		instruction.WithContext(
			instruction.Child[lean.List[typed.Instruction]](registersmodel.Instruction.UseOperation),
			checkedmodel.WithTarget),
		f.For[registersmodel.Literal]().Compute(checkedmodel.Literal),
		f.For[registersmodel.AluMove]().Compute(checkedmodel.AluMove),
		f.For[registersmodel.AluAddU]().Compute(checkedmodel.AluAddU),
		f.For[registersmodel.AluSubU]().Compute(checkedmodel.AluSubU),
		f.For[registersmodel.AluMulU]().Compute(checkedmodel.AluMulU),
		f.For[registersmodel.AluDivU]().Compute(checkedmodel.AluDivU),
		f.For[registersmodel.AluModU]().Compute(checkedmodel.AluModU),
		f.For[registersmodel.AluEq]().Compute(checkedmodel.AluEq),
		f.For[registersmodel.AluLtU]().Compute(checkedmodel.AluLtU),
		f.For[registersmodel.MemAlloc]().Compute(checkedmodel.MemAlloc),
		f.For[registersmodel.MemFree]().Compute(checkedmodel.MemFree),
		f.For[registersmodel.MemLoad]().Compute(checkedmodel.MemLoad),
		f.For[registersmodel.MemStore]().Compute(checkedmodel.MemStore),
		f.For[registersmodel.MemCopy]().Compute(checkedmodel.MemCopy),
		f.For[registersmodel.MemPtr]().Compute(checkedmodel.MemPtr),
		f.For[registersmodel.MemSizeof]().Compute(checkedmodel.MemSizeof),
		f.For[registersmodel.MemElementPtr]().Compute(checkedmodel.MemElementPtr),
		f.For[registersmodel.CallLocal]().Compute(checkedmodel.CallLocal),
		f.For[registersmodel.CallDyn]().Compute(checkedmodel.CallDyn),
		f.For[registersmodel.CallPtr]().Compute(checkedmodel.CallPtr),
		f.For[registersmodel.DebugDump]().Compute(checkedmodel.DebugDump),

		returns.Build(typed.MakeReturn, returns.Field(registersmodel.Return.UseSpan)),
		f.For[registersmodel.Goto]().Compute(checkedmodel.Goto),
		f.For[registersmodel.If]().Compute(checkedmodel.If),
	)
}

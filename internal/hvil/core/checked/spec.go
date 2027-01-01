//go:build gosetta

package checked

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/core/checked/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/resolved"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/resolved/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/typed"
)

// Spec checks all types and translates to the typed tree, which has none.
func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[checkedmodel.Context](resolved.Spec(), typed.Spec())
	program, function, block := f.For[resolvedmodel.Program](), f.For[resolvedmodel.Function](), f.For[resolvedmodel.Block]()
	instruction, returns := f.For[resolvedmodel.Instruction](), f.For[resolvedmodel.Return]()

	return f.Pass(checkedmodel.InitialContext,
		program.Build(typed.MakeProgram,
			program.Child[lean.List[typed.Global]](resolvedmodel.Program.UseGlobals),
			program.Child[lean.List[typed.Function]](resolvedmodel.Program.UseFunctions)),
		f.For[resolvedmodel.Global]().Compute(checkedmodel.Global),
		function.Build(typed.MakeFunction, function.Field(resolvedmodel.Function.UseSpan), function.Field(resolvedmodel.Function.UseName),
			function.Child[lean.List[typed.Variable]](resolvedmodel.Function.UseParameters),
			function.Child[lean.List[typed.Variable]](resolvedmodel.Function.UseLocals),
			function.Child[lean.List[typed.Block]](resolvedmodel.Function.UseBlocks)),
		f.For[resolvedmodel.Variable]().Compute(checkedmodel.Variable),
		block.Build(typed.MakeBlock, block.Field(resolvedmodel.Block.UseSpan), block.Field(resolvedmodel.Block.UseName),
			block.Splice[typed.Instruction](resolvedmodel.Block.UseInstructions),
			block.Child[typed.Terminator](resolvedmodel.Block.UseTerminator)),

		instruction.WithContext(
			instruction.Child[lean.List[typed.Instruction]](resolvedmodel.Instruction.UseOperation),
			checkedmodel.WithTarget),
		f.For[resolvedmodel.Literal]().Compute(checkedmodel.Literal),
		f.For[resolvedmodel.AluMove]().Compute(checkedmodel.AluMove),
		f.For[resolvedmodel.AluAddU]().Compute(checkedmodel.AluAddU),
		f.For[resolvedmodel.AluSubU]().Compute(checkedmodel.AluSubU),
		f.For[resolvedmodel.AluMulU]().Compute(checkedmodel.AluMulU),
		f.For[resolvedmodel.AluDivU]().Compute(checkedmodel.AluDivU),
		f.For[resolvedmodel.AluModU]().Compute(checkedmodel.AluModU),
		f.For[resolvedmodel.AluEq]().Compute(checkedmodel.AluEq),
		f.For[resolvedmodel.AluLtU]().Compute(checkedmodel.AluLtU),
		f.For[resolvedmodel.MemAlloc]().Compute(checkedmodel.MemAlloc),
		f.For[resolvedmodel.MemFree]().Compute(checkedmodel.MemFree),
		f.For[resolvedmodel.MemLoad]().Compute(checkedmodel.MemLoad),
		f.For[resolvedmodel.MemStore]().Compute(checkedmodel.MemStore),
		f.For[resolvedmodel.MemCopy]().Compute(checkedmodel.MemCopy),
		f.For[resolvedmodel.MemPtr]().Compute(checkedmodel.MemPtr),
		f.For[resolvedmodel.MemSizeof]().Compute(checkedmodel.MemSizeof),
		f.For[resolvedmodel.MemElementPtr]().Compute(checkedmodel.MemElementPtr),
		f.For[resolvedmodel.CallLocal]().Compute(checkedmodel.CallLocal),
		f.For[resolvedmodel.CallDyn]().Compute(checkedmodel.CallDyn),
		f.For[resolvedmodel.CallPtr]().Compute(checkedmodel.CallPtr),
		f.For[resolvedmodel.DebugDump]().Compute(checkedmodel.DebugDump),

		returns.Build(typed.MakeReturn, returns.Field(resolvedmodel.Return.UseSpan)),
		f.For[resolvedmodel.Goto]().Compute(checkedmodel.Goto),
		f.For[resolvedmodel.If]().Compute(checkedmodel.If),
	)
}

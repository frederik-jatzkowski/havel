//go:build gosetta

package emitted

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/emitted/model"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/framed"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/framed/model"
)

// Spec writes the assembly for each instruction.
func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[emittedmodel.Context](framed.Spec(), ast.Spec())
	program, function, block := f.For[framedmodel.Program](), f.For[framedmodel.Function](), f.For[framedmodel.Block]()

	return f.Pass(emittedmodel.InitialContext,
		program.Call(emittedmodel.Program,
			program.Splice[ast.Datum](framedmodel.Program.UseGlobals),
			program.Splice[ast.Item](framedmodel.Program.UseFunctions)),
		f.For[framedmodel.Global]().Compute(emittedmodel.Global),
		function.WithContext(function.Splice[ast.Item](framedmodel.Function.UseBlocks), emittedmodel.InFunction),
		block.Sequence(
			block.Emit(emittedmodel.Label),
			block.WithContext(block.Splice[ast.Item](framedmodel.Block.UseInstructions), emittedmodel.InBlock),
			block.WithContext(block.Child[lean.List[ast.Item]](framedmodel.Block.UseTerminator), emittedmodel.InBlock)),

		f.For[framedmodel.Literal]().Compute(emittedmodel.Literal),
		f.For[framedmodel.Address]().Compute(emittedmodel.Address),
		f.For[framedmodel.FunctionAddress]().Compute(emittedmodel.FunctionAddress),
		f.For[framedmodel.Move]().Compute(emittedmodel.Move),
		f.For[framedmodel.Binary]().Compute(emittedmodel.Binary),
		f.For[framedmodel.Load]().Compute(emittedmodel.Load),
		f.For[framedmodel.Store]().Compute(emittedmodel.Store),
		f.For[framedmodel.Alloc]().Compute(emittedmodel.Alloc),
		f.For[framedmodel.Free]().Compute(emittedmodel.Free),
		f.For[framedmodel.Copy]().Compute(emittedmodel.Copy),
		f.For[framedmodel.Call]().Compute(emittedmodel.Call),
		f.For[framedmodel.Dump]().Compute(emittedmodel.Dump),

		f.For[framedmodel.Return]().Compute(emittedmodel.Return),
		f.For[framedmodel.Goto]().Compute(emittedmodel.Goto),
		f.For[framedmodel.If]().Compute(emittedmodel.If),
	)
}

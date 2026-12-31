//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend/lowered/model"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend/numbered"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend/numbered/model"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[loweredmodel.Context](numbered.Spec(), ast.Spec())
	program, static := f.For[numberedmodel.ProgramNode](), f.For[numberedmodel.StaticNode]()
	datum, address := f.For[numberedmodel.NumberDatum](), f.For[numberedmodel.LabelDatum]()
	label, instruction := f.For[numberedmodel.LabelLine](), f.For[numberedmodel.InstructionLine]()
	numberOperand, labelOperand := f.For[numberedmodel.NumberOperand](), f.For[numberedmodel.LabelOperand]()

	return f.Pass(loweredmodel.InitialContext,
		program.Call(loweredmodel.Program,
			program.Child[lean.Option[lean.List[ast.Datum]]](numberedmodel.ProgramNode.UseStatic),
			program.Child[lean.List[ast.Item]](numberedmodel.ProgramNode.UseCode)),
		static.Child[lean.List[ast.Datum]](numberedmodel.StaticNode.UseData),

		datum.Build(ast.MakeNumber, datum.Field(numberedmodel.NumberDatum.UseSpan),
			datum.Child[uint64](numberedmodel.NumberDatum.UseSize), datum.Child[uint64](numberedmodel.NumberDatum.UseValue)),
		address.Build(ast.MakeLabelAddress, address.Field(numberedmodel.LabelDatum.UseSpan),
			address.Child[string](numberedmodel.LabelDatum.UseLabel)),

		label.Build(ast.MakeLabel, label.Field(numberedmodel.LabelLine.UseSpan),
			label.Child[string](numberedmodel.LabelLine.UseName)),
		instruction.Call(loweredmodel.Instruction, instruction.Field(numberedmodel.InstructionLine.UseSpan),
			instruction.Child[string](numberedmodel.InstructionLine.UseMnemonic),
			instruction.Child[lean.List[loweredmodel.Operands]](numberedmodel.InstructionLine.UseOperands)),

		f.For[numberedmodel.RegisterOperand]().Compute(loweredmodel.Register),
		numberOperand.Call(loweredmodel.Number, numberOperand.Child[uint64](numberedmodel.NumberOperand.UseValue)),
		labelOperand.Call(loweredmodel.Label, labelOperand.Child[string](numberedmodel.LabelOperand.UseName)),

		f.For[numberedmodel.IdentName]().Field(numberedmodel.IdentName.UseName),
		f.For[numberedmodel.ByteName]().Compute(loweredmodel.ByteName),
		f.For[numberedmodel.NumberNode]().Field(numberedmodel.NumberNode.UseValue),
	)
}

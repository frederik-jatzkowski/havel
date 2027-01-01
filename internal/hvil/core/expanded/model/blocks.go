package expandedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/identified/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/mir"
)

// Ending is a terminator and the instructions that prepare its condition.
type Ending struct {
	Code       lean.List[mir.Instruction]
	Terminator mir.Terminator
}

func Block(
	_ Context,
	span lean.Option[build.SourceSpan],
	name string,
	code lean.List[mir.Instruction],
	ending Ending,
) lean.Result[mir.Block, build.Diagnostics] {
	all := lean.ListFromSlice(append(code.ToSlice(), ending.Code.ToSlice()...))

	return lean.Ok[mir.Block, build.Diagnostics](mir.MakeBlock(span, name, all, ending.Terminator))
}

func Return(_ Context, node identifiedmodel.Return) lean.Result[Ending, build.Diagnostics] {
	return lean.Ok[Ending, build.Diagnostics](Ending{Code: lean.Nil[mir.Instruction](), Terminator: mir.MakeReturn(node.Span)})
}

func Goto(_ Context, node identifiedmodel.Goto) lean.Result[Ending, build.Diagnostics] {
	return lean.Ok[Ending, build.Diagnostics](Ending{Code: lean.Nil[mir.Instruction](), Terminator: mir.MakeGoto(node.Span, node.Block)})
}

func If(_ Context, node identifiedmodel.If) lean.Result[Ending, build.Diagnostics] {
	b := start(node.Span, node.ID)
	condition := b.read(node.Condition, "condition")

	return lean.Ok[Ending, build.Diagnostics](Ending{
		Code: lean.ListFromSlice(b.Code), Terminator: mir.MakeIf(node.Span, condition, node.Then, node.Else),
	})
}

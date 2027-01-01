//go:build gosetta

// Package typed is a program without errors. Names are resolved, field paths are offsets, and only sizes are left of the types.
package typed

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ir"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	program, global, constant := f.Sort("Program"), f.Sort("Global"), f.Sort("Constant")
	function, variable, block := f.Sort("Function"), f.Sort("Variable"), f.Sort("Block")
	instruction, terminator := f.Sort("Instruction"), f.Sort("Terminator")
	place, callee := f.Sort("Place"), f.Sort("Callee")

	span, name, size, value := f.Span(), f.Field[string]("Name"), f.Field[uint64]("Size"), f.Field[uint64]("Value")
	target, pointer, operand := f.SortField("Target", place), f.SortField("Pointer", place), f.SortField("Value", place)

	return f.Spec(program,
		f.Record(program, f.ListField("Globals", global), f.ListField("Functions", function)),
		f.Record(global, span, name, size, f.OptionalField("Initial", constant)),
		f.Enum(constant,
			f.Variant("Number", value),
			f.Variant("GlobalAddress", f.Field[string]("Global")),
			f.Variant("FunctionPointer", f.Field[string]("Function")),
		),
		f.Record(function, span, name, f.ListField("Parameters", variable), f.ListField("Locals", variable), f.ListField("Blocks", block)),
		f.Record(variable, span, name, size),
		f.Record(block, span, name, f.ListField("Instructions", instruction), f.SortField("Terminator", terminator)),

		f.Enum(instruction,
			f.Variant("Literal", span, target, value),
			f.Variant("Move", span, target, operand),
			f.Variant("Binary", span, target, f.Field[ir.Operator]("Operator"), f.SortField("Left", place), f.SortField("Right", place)),
			f.Variant("Alloc", span, target, f.SortField("Bytes", place)),
			f.Variant("Free", span, pointer),
			f.Variant("Load", span, target, pointer),
			f.Variant("Store", span, pointer, operand),
			f.Variant("Copy", span, f.SortField("Destination", place), f.SortField("Source", place), f.SortField("Bytes", place)),
			f.Variant("AddressOf", span, target, f.Field[ir.Variable]("Variable")),
			f.Variant("FunctionAddress", span, target, f.Field[string]("Function")),
			// Target = Pointer + Index * Scale + Offset
			f.Variant("ElementAddress", span, target, pointer, f.OptionalField("Index", place), f.Field[uint64]("Scale"), f.Field[uint64]("Offset")),
			f.Variant("Call", span, f.SortField("Callee", callee), f.ListField("Arguments", place)),
			f.Variant("Dump", span, operand),
		),
		f.Enum(callee,
			f.Variant("DirectCallee", f.Field[string]("Function")),
			f.Variant("PointerCallee", pointer),
		),
		f.Enum(terminator,
			f.Variant("Return", span),
			f.Variant("Goto", span, f.Field[string]("Block")),
			f.Variant("If", span, f.SortField("Condition", place), f.Field[string]("Then"), f.Field[string]("Else")),
		),
		f.Enum(place,
			f.Variant("RegisterPlace", name, size),
			f.Variant("VariablePlace", f.Field[ir.Variable]("Variable"), size),
		),
	)
}

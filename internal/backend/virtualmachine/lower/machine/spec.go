//go:build gosetta

// Package machine is MIR with real registers. Frames and the calling sequence are still missing.
package machine

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/place"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ir"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	program, global, constant := f.Sort("Program"), f.Sort("Global"), f.Sort("Constant")
	function, variable, block := f.Sort("Function"), f.Sort("Variable"), f.Sort("Block")
	instruction, terminator := f.Sort("Instruction"), f.Sort("Terminator")
	callee, argument := f.Sort("Callee"), f.Sort("Argument")

	span, name, size, value := f.Span(), f.Field[string]("Name"), f.Field[uint64]("Size"), f.Field[uint64]("Value")
	result, register := f.Field[place.Place]("Result"), f.Field[place.Place]("Register")
	address, pointer := f.Field[place.Place]("Address"), f.Field[place.Place]("Pointer")
	memory := f.Field[ir.Variable]("Variable")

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
		// Slots is the number of slots that the block needs in the save area.
		f.Record(block, span, name, f.Field[uint64]("Slots"), f.ListField("Instructions", instruction), f.SortField("Terminator", terminator)),

		f.Enum(instruction,
			f.Variant("Literal", span, result, size, value),
			f.Variant("Address", span, result, memory),
			f.Variant("FunctionAddress", span, result, f.Field[string]("Function")),
			f.Variant("Move", span, result, register),
			f.Variant("Binary", span, result, f.Field[ir.Operator]("Operator"), size, f.Field[place.Place]("Left"), f.Field[place.Place]("Right")),
			f.Variant("Load", span, result, size, address),
			f.Variant("Store", span, size, address, register),
			f.Variant("Alloc", span, result, f.Field[place.Place]("Bytes")),
			f.Variant("Free", span, pointer),
			f.Variant("Copy", span, f.Field[place.Place]("Destination"), f.Field[place.Place]("Source"), f.Field[place.Place]("Bytes")),
			f.Variant("Call", span, f.SortField("Callee", callee), f.ListField("Arguments", argument), f.Field[lean.List[place.Save]]("Saved")),
			f.Variant("Dump", span, register),
		),
		f.Enum(callee,
			f.Variant("DirectCallee", f.Field[string]("Function")),
			f.Variant("PointerCallee", pointer),
		),
		f.Enum(argument,
			f.Variant("RegisterArgument", register, size),
			f.Variant("VariableArgument", memory, size),
		),
		f.Enum(terminator,
			f.Variant("Return", span),
			f.Variant("Goto", span, f.Field[string]("Block")),
			f.Variant("If", span, f.Field[place.Place]("Condition"), f.Field[string]("Then"), f.Field[string]("Else")),
		),
	)
}

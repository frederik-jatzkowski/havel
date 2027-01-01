//go:build gosetta

// Package mir is the last representation of HVIL. Every backend has its own lowering from it.
//
// Instructions work on virtual registers and access variables only through addresses. Each register is defined once
// and used only in its block. MIR knows nothing about frames, hardware registers or the calling sequence of a target.
package mir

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
	callee, argument := f.Sort("Callee"), f.Sort("Argument")

	span, name, size, value := f.Span(), f.Field[string]("Name"), f.Field[uint64]("Size"), f.Field[uint64]("Value")
	// Registers are written by name. Names from the source start with $, all others with the ID of an instruction.
	result, register, address, pointer := f.Field[string]("Result"), f.Field[string]("Register"), f.Field[string]("Address"), f.Field[string]("Pointer")
	place := f.Field[ir.Variable]("Variable")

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
			f.Variant("Literal", span, result, size, value),
			f.Variant("Address", span, result, place),
			f.Variant("FunctionAddress", span, result, f.Field[string]("Function")),
			f.Variant("Move", span, result, register),
			// Values smaller than 8 bytes are zero-extended, and arithmetic wraps at the size.
			f.Variant("Binary", span, result, f.Field[ir.Operator]("Operator"), size, f.Field[string]("Left"), f.Field[string]("Right")),
			f.Variant("Load", span, result, size, address),
			f.Variant("Store", span, size, address, register),
			f.Variant("Alloc", span, result, f.Field[string]("Bytes")),
			f.Variant("Free", span, pointer),
			f.Variant("Copy", span, f.Field[string]("Destination"), f.Field[string]("Source"), f.Field[string]("Bytes")),
			f.Variant("Call", span, f.SortField("Callee", callee), f.ListField("Arguments", argument)),
			f.Variant("Dump", span, register),
		),
		f.Enum(callee,
			f.Variant("DirectCallee", f.Field[string]("Function")),
			f.Variant("PointerCallee", pointer),
		),
		// A call copies its arguments directly from where they are, because composites don't fit into registers.
		f.Enum(argument,
			f.Variant("RegisterArgument", register, size),
			f.Variant("VariableArgument", place, size),
		),
		f.Enum(terminator,
			f.Variant("Return", span),
			f.Variant("Goto", span, f.Field[string]("Block")),
			f.Variant("If", span, f.Field[string]("Condition"), f.Field[string]("Then"), f.Field[string]("Else")),
		),
	)
}

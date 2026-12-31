//go:build gosetta

// Package ast is the input of the assembler core. Text and compilers both end here.
package ast

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	program, datum, item := f.Sort("Program"), f.Sort("Datum"), f.Sort("Item")

	return f.Spec(program,
		f.Record(program, f.ListField("Static", datum), f.ListField("Code", item)),
		f.Enum(datum,
			f.Variant("Number", f.Span(), f.Field[uint64]("Size"), f.Field[uint64]("Value")),
			f.Variant("LabelAddress", f.Span(), f.Field[string]("Label")),
		),
		f.Enum(item,
			f.Variant("Label", f.Span(), f.Field[string]("Name")),
			// Instructions that exist in the VM, one variant for each format.
			f.Variant("NoOperands", f.Span(), f.Field[bytecode.OP]("Op")),
			f.Variant("OneRegister", f.Span(), f.Field[bytecode.OP]("Op"), f.Field[bytecode.R]("A")),
			f.Variant("RegisterImmediate", f.Span(), f.Field[bytecode.OP]("Op"), f.Field[bytecode.R]("A"), f.Field[uint64]("Immediate")),
			f.Variant("TwoRegisters", f.Span(), f.Field[bytecode.OP]("Op"), f.Field[bytecode.R]("A"), f.Field[bytecode.R]("B")),
			f.Variant("ThreeRegisters", f.Span(), f.Field[bytecode.OP]("Op"), f.Field[bytecode.R]("A"), f.Field[bytecode.R]("B"), f.Field[bytecode.R]("C")),
			// Symbolic instructions, for which the assembler chooses opcode or operands.
			f.Variant("Literal", f.Span(), f.Field[uint64]("Size"), f.Field[bytecode.R]("Register"), f.Field[uint64]("Value")),
			f.Variant("Jump", f.Span(), f.Field[string]("Label")),
			f.Variant("JumpIf", f.Span(), f.Field[bytecode.R]("Condition"), f.Field[string]("Label")),
			f.Variant("LoadLabel", f.Span(), f.Field[bytecode.R]("Register"), f.Field[string]("Label")),
			f.Variant("Call", f.Span(), f.Field[bytecode.R]("Register"), f.Field[uint64]("FrameSize")),
		),
	)
}

//go:build gosetta

// Package ast is the input of the compiler core. The text of HVIL and other compilers both end here.
package ast

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	program, global, function := f.Sort("Program"), f.Sort("Global"), f.Sort("Function")
	variable, block, instruction := f.Sort("Variable"), f.Sort("Block"), f.Sort("Instruction")
	terminator, label := f.Sort("Terminator"), f.Sort("Label")
	write, read, index, operation := f.Sort("Write"), f.Sort("Read"), f.Sort("Index"), f.Sort("Operation")
	typeSort := f.Sort("Type")

	span, name, typ := f.Span(), f.Field[string]("Name"), f.SortField("Type", typeSort)
	path := f.Field[lean.List[uint64]]("Path")
	left, right := f.SortField("Left", read), f.SortField("Right", read)
	value, pointer, size := f.SortField("Value", read), f.SortField("Pointer", read), f.SortField("Size", read)
	arguments := f.ListField("Arguments", read)

	return f.Spec(program,
		f.Record(program, span, f.ListField("Globals", global), f.ListField("Functions", function)),
		f.Record(global, span, name, typ, f.OptionalField("Initializer", operation)),
		f.Record(function, span, name, f.ListField("Parameters", variable), f.ListField("Locals", variable), f.ListField("Blocks", block)),
		f.Record(variable, span, name, typ),
		f.Record(block, span, name, f.ListField("Instructions", instruction), f.SortField("Terminator", terminator)),
		f.Record(instruction, span, f.OptionalField("Target", write), f.SortField("Operation", operation)),

		f.Enum(terminator,
			f.Variant("Return", span),
			f.Variant("Goto", span, f.SortField("Target", label)),
			f.Variant("If", span, f.SortField("Condition", read), f.SortField("Then", label), f.SortField("Else", label)),
		),
		f.Record(label, span, name),

		f.Enum(write,
			f.Variant("RegisterWrite", span, name, typ),
			f.Variant("VariableWrite", span, name, path),
		),
		f.Enum(read,
			f.Variant("RegisterRead", span, name),
			f.Variant("VariableRead", span, name, path),
		),
		f.Enum(index,
			f.Variant("NumberIndex", span, f.Field[uint64]("Value")),
			f.Variant("ReadIndex", span, value),
		),

		f.Enum(operation,
			f.Variant("Literal", span, f.Field[uint64]("Value")),
			f.Variant("AluMove", span, value),
			f.Variant("AluAddU", span, left, right),
			f.Variant("AluSubU", span, left, right),
			f.Variant("AluMulU", span, left, right),
			f.Variant("AluDivU", span, left, right),
			f.Variant("AluModU", span, left, right),
			f.Variant("AluEq", span, left, right),
			f.Variant("AluLtU", span, left, right),
			f.Variant("MemAlloc", span, size),
			f.Variant("MemFree", span, pointer),
			f.Variant("MemLoad", span, pointer),
			f.Variant("MemStore", span, pointer, value),
			f.Variant("MemCopy", span, f.SortField("Destination", read), f.SortField("Source", read), size),
			f.Variant("MemPtr", span, f.Field[string]("Variable"), path),
			f.Variant("MemSizeof", span, typ),
			f.Variant("MemElementPtr", span, pointer, typ, f.SortField("Index", index), path),
			f.Variant("CallLocal", span, f.Field[string]("Function"), arguments),
			f.Variant("CallDyn", span, pointer, arguments),
			f.Variant("CallPtr", span, f.Field[string]("Function")),
			f.Variant("DebugDump", span, value),
		),

		f.Enum(typeSort,
			// The type of instructions without a result. A program cannot declare anything of this type.
			f.Variant("VoidType", span),
			f.Variant("ScalarType", span, f.Field[uint64]("Size")),
			f.Variant("RefType", span),
			f.Variant("FunctionType", span, f.ListField("Parameters", typeSort)),
			f.Variant("CompositeType", span, f.ListField("Fields", typeSort)),
		),
	)
}

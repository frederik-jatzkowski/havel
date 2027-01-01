//go:build gosetta

// Package typed is a program without errors. Names are unique in the whole program and valid in HVIL, structs are
// composites, and fields are numbers. Casts are gone, because all pointers have the same type.
package typed

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/ir"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	program, function, variable := f.Sort("Program"), f.Sort("Function"), f.Sort("Variable")
	member, expression, typeSort := f.Sort("Member"), f.Sort("Expression"), f.Sort("Type")

	span, name, typ := f.Span(), f.Field[string]("Name"), f.SortField("Type", typeSort)
	value, pointer, condition := f.SortField("Value", expression), f.SortField("Pointer", expression), f.SortField("Condition", expression)
	element := f.SortField("Element", typeSort)

	return f.Spec(program,
		// Main is the name of the function where execution starts.
		f.Record(program, span, f.Field[string]("Main"), f.ListField("Functions", function)),
		f.Record(function, span, name, f.ListField("Parameters", variable), f.OptionalField("Result", typeSort), f.ListField("Members", member)),
		f.Record(variable, span, name, typ),

		f.Enum(member,
			f.Variant("Let", span, name, typ),
			f.Variant("Return", span, f.OptionalField("Value", expression)),
			f.Variant("Discard", span, value),
			f.Variant("Dump", span, value),
			f.Variant("If", span, condition, f.ListField("Then", member), f.ListField("Else", member)),
			f.Variant("For", span, condition, f.ListField("Step", member), f.ListField("Body", member)),
		),
		f.Enum(expression,
			f.Variant("Read", span, typ, f.Field[string]("Variable")),
			f.Variant("Number", span, typ, f.Field[uint64]("Value")),
			f.Variant("Binary", span, typ, f.Field[ir.Operator]("Operator"), f.SortField("Left", expression), f.SortField("Right", expression)),
			f.Variant("Not", span, value),
			f.Variant("Alloc", span, element, f.OptionalField("Count", expression)),
			f.Variant("Free", span, pointer),
			f.Variant("AddressOf", span, f.Field[string]("Variable")),
			f.Variant("ElementAddress", span, pointer, element, f.OptionalField("Index", expression), f.Field[lean.List[uint64]]("Path")),
			f.Variant("Load", span, typ, pointer),
			f.Variant("Store", span, pointer, value),
			f.Variant("Call", span, f.OptionalField("Result", typeSort), f.Field[string]("Function"), f.ListField("Arguments", expression)),
		),
		f.Enum(typeSort,
			f.Variant("ScalarType", f.Field[uint64]("Size")),
			f.Variant("RefType"),
			f.Variant("CompositeType", f.ListField("Fields", typeSort)),
		),
	)
}

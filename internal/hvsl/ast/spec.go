//go:build gosetta

// Package ast describes HVSL programs without their notation. Names are not resolved yet.
package ast

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	program, declaration := f.Sort("Program"), f.Sort("Declaration")
	field, signature, parameter := f.Sort("Field"), f.Sort("Signature"), f.Sort("Parameter")
	body, member := f.Sort("Body"), f.Sort("Member")
	evaluation, expression := f.Sort("Evaluation"), f.Sort("Expression")
	variable, fieldName, typeSort := f.Sort("VariableName"), f.Sort("FieldName"), f.Sort("Type")

	span, name, typ := f.Span(), f.Field[string]("Name"), f.SortField("Type", typeSort)
	members, condition := f.ListField("Members", member), f.SortField("Condition", expression)
	left, right := f.SortField("Left", expression), f.SortField("Right", expression)
	value, pointer := f.SortField("Value", expression), f.SortField("Pointer", expression)

	return f.Spec(program,
		f.Record(program, span, f.ListField("Declarations", declaration)),
		f.Enum(declaration,
			// The types that exist in every program. They come first, so that a program cannot declare their names.
			f.Variant("BuiltinType", name),
			f.Variant("Struct", span, name, f.ListField("Fields", field)),
			// The members of a function share its scope with the parameters. They are therefore not in a Body.
			f.Variant("Function", span, name, f.SortField("Signature", signature), members),
		),
		f.Record(field, span, name, typ),
		// The parameters are visible after the signature, so its types cannot refer to them.
		f.Record(signature, f.ListField("Parameters", parameter), f.OptionalField("Result", typeSort)),
		f.Record(parameter, span, name, typ),

		f.Record(body, span, members),
		f.Enum(member,
			f.Variant("Let", span, name, typ),
			f.Variant("Return", span, f.OptionalField("Value", expression)),
			f.Variant("Evaluate", span, f.SortField("Evaluation", evaluation)),
			// The body of an "else if" contains only the second If, whose span starts at the "else".
			f.Variant("If", span, condition, f.SortField("Then", body), f.OptionalField("Else", body)),
			f.Variant("For", span, condition, f.OptionalField("Step", evaluation), f.SortField("Body", body)),
		),
		f.Enum(evaluation,
			f.Variant("Discard", span, value),
			f.Variant("DebugDump", span, value),
		),

		// The span of an operation starts at its name, such as "add".
		f.Enum(expression,
			f.Variant("VariableRead", span, name),
			f.Variant("LiteralTrue", span),
			f.Variant("LiteralFalse", span),
			f.Variant("LiteralUint", span, f.Field[uint64]("Value"), f.Field[uint64]("Bits")),
			f.Variant("AluAdd", span, left, right),
			f.Variant("AluSub", span, left, right),
			f.Variant("AluMul", span, left, right),
			f.Variant("AluDiv", span, left, right),
			f.Variant("AluMod", span, left, right),
			f.Variant("AluEq", span, left, right),
			f.Variant("AluLt", span, left, right),
			f.Variant("AluLeq", span, left, right),
			f.Variant("AluGt", span, left, right),
			f.Variant("AluGeq", span, left, right),
			f.Variant("AluNot", span, value),
			f.Variant("MemAlloc", span, typ, f.OptionalField("Count", expression)),
			f.Variant("MemFree", span, pointer),
			f.Variant("MemPtr", span, f.SortField("Variable", variable)),
			f.Variant("MemGep", span, pointer, f.OptionalField("Index", expression), f.ListField("Path", fieldName)),
			f.Variant("MemCast", span, pointer, typ),
			f.Variant("MemLoad", span, pointer),
			f.Variant("MemStore", span, pointer, value),
			f.Variant("CallLocal", span, f.Field[string]("Function"), f.ListField("Arguments", expression)),
		),
		f.Record(variable, span, name),
		f.Record(fieldName, span, name),

		f.Enum(typeSort,
			f.Variant("NamedType", span, name),
			f.Variant("PointerType", span, f.SortField("Target", typeSort)),
		),
	)
}

//go:build gosetta

// Package syntax defines the grammar. It doesn't know the instructions, only the form of a line.
package syntax

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend/tokens"
	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Spec() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(build.Types())
	program, static, datum := f.NonTerminal("Program"), f.NonTerminal("StaticSection"), f.NonTerminal("Datum")
	line, operand := f.NonTerminal("Line"), f.NonTerminal("Operand")
	name, number := f.NonTerminal("Name"), f.NonTerminal("Number")
	breaks, optionalBreaks := f.NonTerminal("Breaks"), f.NonTerminal("OptionalBreaks")

	newline, colon := f.Term[tokens.NewlineToken](), f.Term[tokens.ColonToken]()

	return f.Spec(program, f.Productions(
		f.Production(program, "ProgramNode", f.NonTerm(optionalBreaks),
			f.Optional(static, "Static"),
			f.Term[tokens.CodeToken](), f.NonTerm(optionalBreaks),
			f.List(line, "Code").DelimitedBy(f.NonTerm(breaks)).AllowTrailing()),
		f.Production(static, "StaticNode", f.Term[tokens.StaticToken](), f.NonTerm(optionalBreaks),
			f.List(datum, "Data").DelimitedBy(f.NonTerm(breaks)).RequireTrailing()),

		f.Production(datum, "NumberDatum", f.Child(number, "Value"),
			f.Term[tokens.LParenToken](), f.Child(number, "Size"), f.Term[tokens.ByteToken](), f.Term[tokens.RParenToken]()),
		f.Production(datum, "LabelDatum", f.Term[tokens.AmpersandToken](), f.Child(name, "Label")),

		f.Production(line, "LabelLine", f.Child(name, "Name"), colon),
		f.Production(line, "InstructionLine", f.Child(name, "Mnemonic"), f.List(operand, "Operands")),

		f.Production(operand, "RegisterOperand", f.Payload[tokens.RegisterToken]("Name")),
		f.Production(operand, "NumberOperand", f.Child(number, "Value")),
		f.Production(operand, "LabelOperand", f.Child(name, "Name")),

		f.Production(name, "IdentName", f.Payload[tokens.IdentToken]("Name")),
		f.Production(name, "ByteName", f.Term[tokens.ByteToken]()),
		f.Production(number, "NumberNode", f.Payload[tokens.NumberToken]("Text")),

		f.Production(breaks, "OneBreak", newline),
		f.Production(breaks, "MoreBreaks", f.NonTerm(breaks), newline),
		f.Production(optionalBreaks, "NoBreaks"),
		f.Production(optionalBreaks, "SomeBreaks", f.NonTerm(breaks)),
	))
}

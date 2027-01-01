//go:build gosetta

// Package cst defines the grammar. It knows the form of an operation, but not which ones exist.
//
// Which operands fit depends on the operation and is checked later. An error is then reported at the first token that
// does not fit, so every token in question belongs to the start of a node.
package cst

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/frontend/tokens"
)

func Spec() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(build.Types())
	program, declaration := f.NonTerminal("Program"), f.NonTerminal("Declaration")
	field, parameter, result := f.NonTerminal("Field"), f.NonTerminal("Parameter"), f.NonTerminal("Result")
	typ, body, member := f.NonTerminal("Type"), f.NonTerminal("Body"), f.NonTerminal("Member")
	branch, otherwise, evaluation := f.NonTerminal("Branch"), f.NonTerminal("Otherwise"), f.NonTerminal("Evaluation")
	expression, family, name := f.NonTerminal("Expression"), f.NonTerminal("Family"), f.NonTerminal("Name")
	literalOperands, operands := f.NonTerminal("LiteralOperands"), f.NonTerminal("Operands")
	next, end := f.NonTerminal("Next"), f.NonTerminal("End")
	operand, index, selector, number := f.NonTerminal("Operand"), f.NonTerminal("Index"), f.NonTerminal("Selector"), f.NonTerminal("Number")

	lparen, rparen := f.Term[tokens.LParenToken](), f.Term[tokens.RParenToken]()
	lbrace, rbrace := f.Term[tokens.LBraceToken](), f.Term[tokens.RBraceToken]()
	comma, semicolon, dot := f.Term[tokens.CommaToken](), f.Term[tokens.SemicolonToken](), f.Term[tokens.DotToken]()

	return f.Spec(program, f.Productions(
		f.Production(program, "ProgramNode", f.List(declaration, "Declarations")),
		f.Production(declaration, "StructNode", f.Term[tokens.TypeToken](), f.Payload[tokens.IdentToken]("Name"),
			f.Term[tokens.StructToken](), lbrace, f.List(field, "Fields").DelimitedBy(comma), rbrace),
		f.Production(declaration, "FunctionNode", f.Term[tokens.FuncToken](), f.Payload[tokens.IdentToken]("Name"),
			lparen, f.List(parameter, "Parameters").DelimitedBy(comma), rparen, f.Optional(result, "Result"), f.Child(body, "Body")),
		f.Production(field, "FieldNode", f.Payload[tokens.IdentToken]("Name"), f.Child(typ, "Type")),
		f.Production(parameter, "ParameterNode", f.Payload[tokens.IdentToken]("Name"), f.Child(typ, "Type")),
		f.Production(result, "ResultNode", f.Term[tokens.ArrowToken](), f.Child(typ, "Type")),
		f.Production(typ, "NamedType", f.Payload[tokens.IdentToken]("Name")),
		f.Production(typ, "PointerType", f.Term[tokens.StarToken](), f.Child(typ, "Target")),

		f.Production(body, "BodyNode", lbrace, f.List(member, "Members"), rbrace),
		f.Production(member, "Let", f.Term[tokens.LetToken](), f.Payload[tokens.IdentToken]("Name"), f.Child(typ, "Type"), semicolon),
		f.Production(member, "Return", f.Term[tokens.ReturnToken](), f.Optional(expression, "Value"), semicolon),
		f.Production(member, "Evaluate", f.Child(evaluation, "Evaluation"), semicolon),
		f.Production(member, "If", f.Child(branch, "Branch")),
		f.Production(member, "For", f.Term[tokens.ForToken](), f.Child(expression, "Condition"), semicolon,
			f.Optional(evaluation, "Step"), f.Child(body, "Body")),
		f.Production(branch, "BranchNode", f.Term[tokens.IfToken](), f.Child(expression, "Condition"), f.Child(body, "Then"),
			f.Optional(otherwise, "Else")),
		f.Production(otherwise, "ElseBody", f.Term[tokens.ElseToken](), f.Child(body, "Body")),
		f.Production(otherwise, "ElseIf", f.Term[tokens.ElseToken](), f.Child(branch, "Branch")),
		f.Production(evaluation, "Discard", f.Child(expression, "Value")),
		f.Production(evaluation, "DebugOperation", f.Term[tokens.DebugToken](), dot, f.Child(name, "Name"), f.Child(operands, "Operands")),

		f.Production(expression, "VariableRead", f.Payload[tokens.IdentToken]("Name")),
		f.Production(expression, "LiteralOperation", f.Term[tokens.LiteralToken](), dot, f.Child(name, "Name"),
			f.Child(literalOperands, "Operands")),
		f.Production(expression, "Operation", f.Child(family, "Family"), dot, f.Child(name, "Name"), f.Child(operands, "Operands")),
		f.Production(expression, "CallOperation", f.Term[tokens.CallToken](), dot, f.Child(name, "Name"), dot,
			f.Payload[tokens.IdentToken]("Callee"), f.Child(operands, "Operands")),
		f.Production(family, "MemFamily", f.Term[tokens.MemToken]()),
		f.Production(family, "AluFamily", f.Term[tokens.AluToken]()),
		f.Production(name, "NameNode", f.Payload[tokens.IdentToken]("Text")),

		// Without operands, the node starts at the token after the operation.
		f.Production(literalOperands, "NoOperands"),
		f.Production(literalOperands, "GivenOperands", f.Child(operands, "Operands")),
		f.Production(operands, "EmptyOperands", lparen, f.Child(end, "End")),
		f.Production(operands, "FilledOperands", lparen, f.Child(operand, "First"), f.List(next, "Rest"), f.Child(end, "End")),
		f.Production(next, "NextNode", comma, f.Child(operand, "Value")),
		f.Production(end, "EndNode", rparen),

		// The name of a type is parsed as a VariableRead here.
		f.Production(operand, "NumberOperand", f.Child(number, "Value")),
		f.Production(operand, "PointerOperand", f.Term[tokens.StarToken](), f.Child(typ, "Target")),
		f.Production(operand, "ExpressionOperand", f.Child(expression, "Value"), f.Optional(index, "Index"), f.List(selector, "Path")),
		f.Production(index, "IndexNode", f.Term[tokens.LBracketToken](), f.Child(expression, "Value"), f.Term[tokens.RBracketToken]()),
		f.Production(selector, "SelectorNode", dot, f.Child(name, "Field")),
		f.Production(number, "NumberNode", f.Payload[tokens.NumberToken]("Text")),
	))
}

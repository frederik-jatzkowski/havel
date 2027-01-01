//go:build gosetta

// Package cst defines the grammar. It knows the form of an operation, but not which ones exist.
package cst

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/frontend/tokens"
)

func Spec() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(build.Types())
	program, globals, global := f.NonTerminal("Program"), f.NonTerminal("Globals"), f.NonTerminal("Global")
	initializer, function, locals := f.NonTerminal("Initializer"), f.NonTerminal("Function"), f.NonTerminal("Locals")
	variable, block, instruction := f.NonTerminal("Variable"), f.NonTerminal("Block"), f.NonTerminal("Instruction")
	terminator, label := f.NonTerminal("Terminator"), f.NonTerminal("Label")
	write, read, field := f.NonTerminal("Write"), f.NonTerminal("Read"), f.NonTerminal("Field")
	operation, family, name := f.NonTerminal("Operation"), f.NonTerminal("Family"), f.NonTerminal("Name")
	callee, argument := f.NonTerminal("Callee"), f.NonTerminal("Argument")
	typ, number := f.NonTerminal("Type"), f.NonTerminal("Number")

	lparen, rparen := f.Term[tokens.LParenToken](), f.Term[tokens.RParenToken]()
	lbrace, rbrace := f.Term[tokens.LBraceToken](), f.Term[tokens.RBraceToken]()
	colon, comma, semicolon := f.Term[tokens.ColonToken](), f.Term[tokens.CommaToken](), f.Term[tokens.SemicolonToken]()
	declare, assign, dot := f.Term[tokens.DeclareToken](), f.Term[tokens.AssignToken](), f.Term[tokens.DotToken]()

	return f.Spec(program, f.Productions(
		f.Production(program, "ProgramNode", f.Optional(globals, "Globals"), f.NonEmptyList(function, "Functions")),

		f.Production(globals, "GlobalsNode", declare, lparen, f.List(global, "Items").DelimitedBy(comma), rparen, semicolon),
		f.Production(global, "GlobalNode", f.Payload[tokens.IdentToken]("Name"), colon, f.Child(typ, "Type"),
			f.Optional(initializer, "Initializer")),
		f.Production(initializer, "InitializerNode", assign, f.Child(operation, "Value")),

		f.Production(function, "FunctionNode", f.Term[tokens.FuncToken](), f.Payload[tokens.IdentToken]("Name"),
			lparen, f.List(variable, "Parameters").DelimitedBy(comma), rparen,
			lbrace, f.Optional(locals, "Locals"), f.NonEmptyList(block, "Blocks"), rbrace),
		f.Production(locals, "LocalsNode", declare, lparen, f.List(variable, "Items").DelimitedBy(comma), rparen, semicolon),
		f.Production(variable, "VariableNode", f.Payload[tokens.IdentToken]("Name"), colon, f.Child(typ, "Type")),

		f.Production(block, "BlockNode", f.Term[tokens.BlockToken](), f.Payload[tokens.IdentToken]("Name"),
			lbrace, f.List(instruction, "Instructions"), rbrace, f.Child(terminator, "Terminator"), semicolon),
		f.Production(instruction, "InstructionNode", f.Optional(write, "Target"), f.Child(operation, "Operation"), semicolon),

		f.Production(terminator, "Return", f.Term[tokens.ReturnToken]()),
		f.Production(terminator, "Goto", f.Term[tokens.GotoToken](), f.Child(label, "Target")),
		f.Production(terminator, "If", f.Term[tokens.IfToken](), f.Child(read, "Condition"),
			f.Term[tokens.ThenToken](), f.Child(label, "Then"), f.Term[tokens.ElseToken](), f.Child(label, "Else")),
		f.Production(label, "LabelNode", f.Payload[tokens.IdentToken]("Name")),

		f.Production(write, "RegisterWrite", f.Term[tokens.DollarToken](), f.Payload[tokens.IdentToken]("Name"),
			colon, f.Child(typ, "Type"), assign),
		f.Production(write, "VariableWrite", f.Payload[tokens.IdentToken]("Name"), f.List(field, "Path"), assign),
		f.Production(read, "RegisterRead", f.Term[tokens.DollarToken](), f.Payload[tokens.IdentToken]("Name")),
		f.Production(read, "VariableRead", f.Payload[tokens.IdentToken]("Name"), f.List(field, "Path")),
		f.Production(field, "FieldNode", f.Term[tokens.LBracketToken](), f.Child(number, "Value"), f.Term[tokens.RBracketToken]()),

		f.Production(operation, "Literal", f.Child(number, "Value")),
		f.Production(operation, "OperationNode", f.Child(family, "Family"), dot, f.Child(name, "Name"),
			f.Optional(callee, "Callee"), lparen, f.List(argument, "Arguments").DelimitedBy(comma), rparen),
		f.Production(family, "MemFamily", f.Term[tokens.MemToken]()),
		f.Production(family, "AluFamily", f.Term[tokens.AluToken]()),
		f.Production(family, "CallFamily", f.Term[tokens.CallToken]()),
		f.Production(family, "DebugFamily", f.Term[tokens.DebugToken]()),
		f.Production(name, "NameNode", f.Payload[tokens.IdentToken]("Text")),
		f.Production(callee, "CalleeNode", dot, f.Child(read, "Value")),

		f.Production(argument, "ReadArgument", f.Child(read, "Value")),
		f.Production(argument, "TypeArgument", f.Child(typ, "Value")),
		f.Production(argument, "NumberArgument", f.Child(number, "Value")),
		f.Production(argument, "SelfArgument", f.Term[tokens.SelfToken](), f.List(field, "Path")),

		f.Production(typ, "RefType", f.Term[tokens.RefToken]()),
		f.Production(typ, "ByteType", f.Term[tokens.ByteToken]()),
		f.Production(typ, "ScalarType", f.Child(number, "Size"), f.Term[tokens.ByteToken]()),
		f.Production(typ, "FunctionType", f.Term[tokens.FuncToken](), lparen, f.List(typ, "Parameters").DelimitedBy(comma), rparen),
		f.Production(typ, "CompositeType", lbrace, f.List(typ, "Fields").DelimitedBy(comma), rbrace),
		f.Production(number, "NumberNode", f.Payload[tokens.NumberToken]("Text")),
	))
}

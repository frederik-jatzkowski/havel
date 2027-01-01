package loweredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/frontend/numbered/model"
)

// Operands are the operands of an operation whose meaning is not known yet.
type Operands struct {
	// Given is false if there are no parentheses.
	Given bool
	// Start is the opening parenthesis, or the next token if there is none.
	Start Span
	Items lean.List[Operand]
	End   Span
}

// Operand is a number, a type that starts with *, or an expression, possibly with an index and a path.
type Operand struct {
	// Comma is the comma before the operand. The first one has none.
	Comma  Span
	Span   Span
	Kind   Kind
	Number uint64
	Type   ast.Type
	Value  ast.Expression
	Index  lean.Option[Index]
	Path   lean.List[Selector]
}

type Kind string

const (
	Number     Kind = "number"
	Pointer    Kind = "pointer"
	Expression Kind = "expression"
)

// Index is an index in brackets. Its span starts at the bracket.
type Index struct {
	Span  Span
	Value ast.Expression
}

// Selector is the name of a field after a dot. Its span starts at the dot.
type Selector struct {
	Span  Span
	Field Name
}

func NoOperands(_ Context, node numberedmodel.NoOperands) lean.Result[Operands, build.Diagnostics] {
	return ok(Operands{Given: false, Start: node.Span, Items: lean.Nil[Operand](), End: node.Span})
}

func EmptyOperands(_ Context, start, end Span) lean.Result[Operands, build.Diagnostics] {
	return ok(Operands{Given: true, Start: start, Items: lean.Nil[Operand](), End: end})
}

func FilledOperands(_ Context, start Span, first Operand, rest lean.List[Operand], end Span) lean.Result[Operands, build.Diagnostics] {
	return ok(Operands{Given: true, Start: start, Items: lean.Cons(first, rest), End: end})
}

func NextOperand(_ Context, comma Span, operand Operand) lean.Result[Operand, build.Diagnostics] {
	operand.Comma = comma

	return ok(operand)
}

func NumberOperand(_ Context, span Span, value uint64) lean.Result[Operand, build.Diagnostics] {
	return ok(Operand{Span: span, Kind: Number, Number: value})
}

func TypeOperand(_ Context, span Span, target ast.Type) lean.Result[Operand, build.Diagnostics] {
	return ok(Operand{Span: span, Kind: Pointer, Type: ast.MakePointerType(span, target)})
}

func ExpressionOperand(
	_ Context,
	span Span,
	value ast.Expression,
	index lean.Option[Index],
	path lean.List[Selector],
) lean.Result[Operand, build.Diagnostics] {
	return ok(Operand{Span: span, Kind: Expression, Value: value, Index: index, Path: path})
}

func IndexOperand(_ Context, span Span, value ast.Expression) lean.Result[Index, build.Diagnostics] {
	return ok(Index{Span: span, Value: value})
}

func FieldSelector(_ Context, span Span, field Name) lean.Result[Selector, build.Diagnostics] {
	return ok(Selector{Span: span, Field: field})
}

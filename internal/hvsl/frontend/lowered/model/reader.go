package loweredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/ast"
)

// reader takes the operands of an operation one after another, as a parser would do. It keeps the first error,
// which lies at the first token that does not fit.
type reader struct {
	rest    []Operand
	end     Span
	failure lean.Option[build.Diagnostics]
}

func read(operands Operands) *reader {
	return &reader{rest: operands.Items.ToSlice(), end: operands.End, failure: lean.None[build.Diagnostics]()}
}

func (r *reader) fail(span Span, message string) {
	if !r.failure.IsSome() {
		r.failure = lean.Some(build.Failure("operations", "operations.operands", message, span))
	}
}

func (r *reader) hasMore() bool { return len(r.rest) > 0 }

// next returns an empty operand if there is none left.
func (r *reader) next(expected string) (Operand, bool) {
	if !r.hasMore() {
		r.fail(r.end, "missing operand: expected "+expected)

		return Operand{}, false
	}

	operand := r.rest[0]
	r.rest = r.rest[1:]

	return operand, true
}

// take returns the next operand, which must be of the given kind.
func (r *reader) take(wanted Kind, expected string) (Operand, bool) {
	operand, found := r.next(expected)
	if found && operand.Kind != wanted {
		r.fail(operand.Span, "expected "+expected)
	}

	return operand, found && operand.Kind == wanted
}

// plain reports an index or path, which only mem.gep allows.
func (r *reader) plain(operand Operand) {
	if operand.Index.IsSome() {
		r.fail(operand.Index.Get().Span, "an index is only allowed in mem.gep")
	}

	if path := operand.Path.ToSlice(); len(path) > 0 {
		r.fail(path[0].Span, "a field is only allowed in mem.gep")
	}
}

func (r *reader) number() uint64 {
	operand, _ := r.take(Number, "a number")

	return operand.Number
}

func (r *reader) expression() ast.Expression {
	operand, _ := r.take(Expression, "an expression")
	r.plain(operand)

	return operand.Value
}

// name returns an operand that consists only of a name.
func (r *reader) name(expected string) (string, Span) {
	operand, found := r.take(Expression, expected)
	variable, isName := operand.Value.Case().(ast.VariableRead)

	if found && !isName {
		r.fail(operand.Span, "expected "+expected)
	}

	r.plain(operand)

	return variable.Name, operand.Span
}

func (r *reader) variable() ast.VariableName {
	name, span := r.name("the name of a variable")

	return ast.MakeVariableName(span, name)
}

func (r *reader) typ() ast.Type {
	if r.hasMore() && r.rest[0].Kind == Pointer {
		operand, _ := r.next("a type")

		return operand.Type
	}

	name, span := r.name("a type")

	return ast.MakeNamedType(span, name)
}

// element returns the parts of the operand of mem.gep.
func (r *reader) element() (ast.Expression, lean.Option[ast.Expression], lean.List[ast.FieldName]) {
	operand, found := r.take(Expression, "an expression")

	path := []ast.FieldName{}
	for _, selector := range operand.Path.ToSlice() {
		path = append(path, ast.MakeFieldName(selector.Field.Span, selector.Field.Text))
	}

	index := lean.None[ast.Expression]()
	if operand.Index.IsSome() {
		index = lean.Some(operand.Index.Get().Value)
	}

	if found && len(path) == 0 && !index.IsSome() {
		r.fail(r.after(), "mem.gep needs an index or a field")
	}

	return operand.Value, index, lean.ListFromSlice(path)
}

// after returns the token behind the last operand that was taken.
func (r *reader) after() Span {
	if r.hasMore() {
		return r.rest[0].Comma
	}

	return r.end
}

func (r *reader) unary(name Name, construct func(Span, ast.Expression) ast.Expression) lean.Result[ast.Expression, build.Diagnostics] {
	value := r.expression()

	return finish(r, construct(name.Span, value))
}

func (r *reader) binary(
	name Name,
	construct func(span Span, left, right ast.Expression) ast.Expression,
) lean.Result[ast.Expression, build.Diagnostics] {
	left, right := r.expression(), r.expression()

	return finish(r, construct(name.Span, left, right))
}

func (r *reader) result(value ast.Expression) lean.Result[ast.Expression, build.Diagnostics] {
	if r.failure.IsSome() {
		return lean.Err[ast.Expression](r.failure.Get())
	}

	return ok(value)
}

// finish returns the operation if all operands fit and none is left.
func finish[T any](r *reader, value T) lean.Result[T, build.Diagnostics] {
	if r.hasMore() {
		r.fail(r.after(), "too many operands")
	}

	if r.failure.IsSome() {
		return lean.Err[T](r.failure.Get())
	}

	return ok(value)
}

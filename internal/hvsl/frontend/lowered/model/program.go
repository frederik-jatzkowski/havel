package loweredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/frontend/numbered/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/types"
)

type Context struct{}

func InitialContext(_ numberedmodel.Program) Context { return Context{} }

type Span = lean.Option[build.SourceSpan]

func ok[T any](value T) lean.Result[T, build.Diagnostics] {
	return lean.Ok[T, build.Diagnostics](value)
}

// Program declares the built-in types before everything else.
func Program(_ Context, span Span, declarations lean.List[ast.Declaration]) lean.Result[ast.Program, build.Diagnostics] {
	all := []ast.Declaration{}
	for _, name := range types.Builtins() {
		all = append(all, ast.MakeBuiltinType(name))
	}

	return ok(ast.MakeProgram(span, lean.ListFromSlice(append(all, declarations.ToSlice()...))))
}

func Function(
	_ Context,
	span Span,
	name string,
	parameters lean.List[ast.Parameter],
	result lean.Option[ast.Type],
	body ast.Body,
) lean.Result[ast.Declaration, build.Diagnostics] {
	return ok(ast.MakeFunction(span, name, ast.MakeSignature(parameters, result), body.Members))
}

// ElseIf wraps the second If. Errors about its condition are reported at the "else".
func ElseIf(_ Context, span Span, branch ast.Member) lean.Result[ast.Body, build.Diagnostics] {
	second, _ := branch.Case().(ast.If)
	member := ast.MakeIf(span, second.Condition, second.Then, second.Else)

	return ok(ast.MakeBody(span, lean.Cons(member, lean.Nil[ast.Member]())))
}

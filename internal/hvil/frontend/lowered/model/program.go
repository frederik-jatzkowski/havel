package loweredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
)

// Program treats a missing declare block like an empty one.
func Program(
	_ Context,
	span Span,
	globals lean.Option[lean.List[ast.Global]],
	functions lean.List[ast.Function],
) lean.Result[ast.Program, build.Diagnostics] {
	return lean.Ok[ast.Program, build.Diagnostics](ast.MakeProgram(span, globals.Get(), functions))
}

func Function(
	_ Context,
	span Span,
	name string,
	parameters lean.List[ast.Variable],
	locals lean.Option[lean.List[ast.Variable]],
	blocks lean.List[ast.Block],
) lean.Result[ast.Function, build.Diagnostics] {
	return lean.Ok[ast.Function, build.Diagnostics](ast.MakeFunction(span, name, parameters, locals.Get(), blocks))
}

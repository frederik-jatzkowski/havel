package checkedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/scope/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/structure/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/typed"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/types"
)

func Program(c Context, span Span, functions lean.List[typed.Function]) lean.Result[typed.Program, build.Diagnostics] {
	main := ""

	for _, declared := range c.functions {
		if declared.source == structuremodel.MainName {
			main = declared.name
		}
	}

	return result(typed.MakeProgram(span, main, functions))
}

func InFunction(c Context, node resolvedmodel.Function) lean.Result[Context, build.Diagnostics] {
	c.result = c.functions[node.Key.ID].result

	return result(c)
}

func Function(
	c Context,
	span Span,
	key scopemodel.Key,
	parameters lean.List[typed.Variable],
	members lean.List[typed.Member],
) lean.Result[lean.List[typed.Function], build.Diagnostics] {
	declared := c.functions[key.ID]
	function := typed.MakeFunction(span, declared.name, parameters, c.optionalLayout(declared.result), members)

	return result(lean.Cons(function, lean.Nil[typed.Function]()))
}

func Parameter(c Context, node resolvedmodel.Parameter) lean.Result[typed.Variable, build.Diagnostics] {
	declared := c.variables[node.Key.ID]

	return result(typed.MakeVariable(node.Span, declared.name, c.layout(declared.typ)))
}

func Let(c Context, node resolvedmodel.Let) lean.Result[typed.Member, build.Diagnostics] {
	declared := c.variables[node.Key.ID]

	return result(typed.MakeLet(node.Span, declared.name, c.layout(declared.typ)))
}

func Return(c Context, span Span, value lean.Option[Value]) lean.Result[typed.Member, build.Diagnostics] {
	if !value.IsSome() {
		return result(typed.MakeReturn(span, lean.None[typed.Expression]()),
			require(types.IsVoid(c.result), span, "missing result of type "+types.String(c.result)))
	}

	return result(typed.MakeReturn(span, lean.Some(value.Get().Expression)),
		require(!types.IsVoid(c.result), span, "the function has no result"),
		hasType(value.Get(), c.result, span, "result"))
}

func If(_ Context, span Span, condition Value, then, otherwise lean.List[typed.Member]) lean.Result[typed.Member, build.Diagnostics] {
	return result(typed.MakeIf(span, condition.Expression, then, otherwise), hasType(condition, types.Bool(), span, "condition"))
}

func For(
	_ Context,
	span Span,
	condition Value,
	step lean.Option[typed.Member],
	body lean.List[typed.Member],
) lean.Result[typed.Member, build.Diagnostics] {
	steps := lean.Nil[typed.Member]()
	if step.IsSome() {
		steps = lean.Cons(step.Get(), steps)
	}

	return result(typed.MakeFor(span, condition.Expression, steps, body), hasType(condition, types.Bool(), span, "condition"))
}

func Discard(_ Context, span Span, value Value) lean.Result[typed.Member, build.Diagnostics] {
	return result(typed.MakeDiscard(span, value.Expression))
}

func DebugDump(_ Context, span Span, value Value) lean.Result[typed.Member, build.Diagnostics] {
	return result(typed.MakeDump(span, value.Expression),
		require(!types.IsVoid(value.Type) && !types.IsStruct(value.Type), span, "cannot dump "+types.String(value.Type)))
}

package checkedmodel

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/registers/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/typed"
	"github.com/frederik-jatzkowski/havel/internal/hvil/types"
)

func Global(c Context, node registersmodel.Global) lean.Result[typed.Global, build.Diagnostics] {
	t := convert(node.Type)
	global := func(initial lean.Option[typed.Constant]) typed.Global {
		return typed.MakeGlobal(node.Span, node.Name, types.Size(t), initial)
	}

	if !node.Initializer.IsSome() {
		return result(global(lean.None[typed.Constant]()))
	}

	switch initializer := node.Initializer.Get().Case().(type) {
	case registersmodel.Literal:
		return result(global(lean.Some(typed.MakeNumber(initializer.Value))),
			require(types.IsScalar(t), initializer.Span, "expected scalar but got "+types.String(t)),
			fits(initializer.Value, t, initializer.Span))
	case registersmodel.MemPtr:
		return result(global(lean.Some(typed.MakeGlobalAddress(initializer.Variable))),
			require(initializer.Path.IsEmpty(), initializer.Span, "an initializer cannot use the address of a field"),
			require(types.IsRef(t), initializer.Span, types.String(t)+" is not a ref type"))
	case registersmodel.CallPtr:
		return result(global(lean.Some(typed.MakeFunctionPointer(initializer.Function))),
			isSignature(t, c.Functions.Find(initializer.Key.ID).Get(), initializer.Span))
	}

	return result(typed.Global{}, require(false, node.Span, "an initializer can only be a number, mem.ptr or call.ptr"))
}

func Variable(_ Context, node registersmodel.Variable) lean.Result[typed.Variable, build.Diagnostics] {
	return result(typed.MakeVariable(node.Span, node.Name, types.Size(convert(node.Type))))
}

func Goto(_ Context, node registersmodel.Goto) lean.Result[typed.Terminator, build.Diagnostics] {
	return result(typed.MakeGoto(node.Span, node.Target.Name))
}

func If(c Context, node registersmodel.If) lean.Result[typed.Terminator, build.Diagnostics] {
	condition := c.read(node.Condition)

	return result(typed.MakeIf(node.Span, condition.Place, node.Then.Name, node.Else.Name),
		condition.Failure,
		require(types.Equal(condition.Type, types.Byte()), node.Span, "condition must be 1 byte but was "+types.String(condition.Type)))
}

func fits(number uint64, t types.Type, span Span) check {
	return require(types.Fits(number, types.Size(t)), span,
		"cannot assign scalar literal "+strconv.FormatUint(number, 10)+" to "+types.String(t)+": value too big")
}

// isSignature compares the type of a function pointer with a function or with the arguments of a call.
func isSignature(pointer, actual types.Type, span Span) check {
	expected, ok := pointer.Case().(types.FunctionType)
	if !ok {
		return require(false, span, types.String(pointer)+" is not a function type")
	}

	function, _ := actual.Case().(types.FunctionType)
	want, got := expected.Parameters.ToSlice(), function.Parameters.ToSlice()

	if len(want) != len(got) {
		return require(false, span, "function parameter count mismatch: expected "+strconv.Itoa(len(want))+", got "+strconv.Itoa(len(got)))
	}

	for i, t := range want {
		if !types.Equal(t, got[i]) {
			return require(false, span, "function parameter "+strconv.Itoa(i)+" mismatch: expected "+types.String(t)+", got "+types.String(got[i]))
		}
	}

	return passed
}

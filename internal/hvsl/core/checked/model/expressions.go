package checkedmodel

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	hviltypes "github.com/frederik-jatzkowski/havel/internal/hvil/types"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/scope/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/ir"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/typed"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/types"
)

// Value is a checked expression with its type in the source.
type Value struct {
	Type       types.Type
	Expression typed.Expression
}

type checkedValue = lean.Result[Value, build.Diagnostics]

func value(t types.Type, expression typed.Expression, checks ...check) checkedValue {
	return result(Value{Type: t, Expression: expression}, checks...)
}

func VariableRead(c Context, node resolvedmodel.VariableRead) checkedValue {
	declared := c.variables[node.Key.ID]

	return value(declared.typ, typed.MakeRead(node.Span, c.layout(declared.typ), declared.name))
}

func LiteralTrue(c Context, node resolvedmodel.LiteralTrue) checkedValue {
	return value(types.Bool(), typed.MakeNumber(node.Span, c.layout(types.Bool()), 1))
}

func LiteralFalse(c Context, node resolvedmodel.LiteralFalse) checkedValue {
	return value(types.Bool(), typed.MakeNumber(node.Span, c.layout(types.Bool()), 0))
}

func LiteralUint(c Context, node resolvedmodel.LiteralUint) checkedValue {
	t := types.Integer(node.Bits / 8)

	return value(t, typed.MakeNumber(node.Span, c.layout(t), node.Value),
		require(node.Bits == 8 || node.Bits == 16 || node.Bits == 32 || node.Bits == 64, node.Span,
			"an integer cannot have "+strconv.FormatUint(node.Bits, 10)+" bits"),
		require(hviltypes.Fits(node.Value, node.Bits/8), node.Span,
			strconv.FormatUint(node.Value, 10)+" does not fit in "+types.String(t)))
}

func AluAdd(c Context, span Span, left, right Value) checkedValue {
	return c.binary(span, ir.Add, left.Type, left, right, areIntegers(left, right, span))
}

func AluSub(c Context, span Span, left, right Value) checkedValue {
	return c.binary(span, ir.Sub, left.Type, left, right, areIntegers(left, right, span))
}

func AluMul(c Context, span Span, left, right Value) checkedValue {
	return c.binary(span, ir.Mul, left.Type, left, right, areIntegers(left, right, span))
}

func AluDiv(c Context, span Span, left, right Value) checkedValue {
	return c.binary(span, ir.Div, left.Type, left, right, areIntegers(left, right, span))
}

func AluMod(c Context, span Span, left, right Value) checkedValue {
	return c.binary(span, ir.Mod, left.Type, left, right, areIntegers(left, right, span))
}

func AluEq(c Context, span Span, left, right Value) checkedValue {
	comparable := types.IsInteger(left.Type) || types.Equal(left.Type, types.Bool())

	return c.binary(span, ir.Equal, types.Bool(), left, right,
		require(comparable && types.Equal(left.Type, right.Type), span,
			"cannot compare "+types.String(left.Type)+" and "+types.String(right.Type)))
}

func AluLt(c Context, span Span, left, right Value) checkedValue {
	return c.binary(span, ir.LessThan, types.Bool(), left, right, areIntegers(left, right, span))
}

func AluLeq(c Context, span Span, left, right Value) checkedValue {
	return c.binary(span, ir.LessOrEqual, types.Bool(), left, right, areIntegers(left, right, span))
}

func AluGt(c Context, span Span, left, right Value) checkedValue {
	return c.binary(span, ir.GreaterThan, types.Bool(), left, right, areIntegers(left, right, span))
}

func AluGeq(c Context, span Span, left, right Value) checkedValue {
	return c.binary(span, ir.GreaterOrEqual, types.Bool(), left, right, areIntegers(left, right, span))
}

func (c Context) binary(span Span, operator ir.Operator, t types.Type, left, right Value, operands check) checkedValue {
	return value(t, typed.MakeBinary(span, c.layout(t), operator, left.Expression, right.Expression), operands)
}

func areIntegers(left, right Value, span Span) check {
	return require(types.IsInteger(left.Type) && types.Equal(left.Type, right.Type), span,
		"expected two integers of the same type but got "+types.String(left.Type)+" and "+types.String(right.Type))
}

func AluNot(_ Context, span Span, operand Value) checkedValue {
	return value(types.Bool(), typed.MakeNot(span, operand.Expression), hasType(operand, types.Bool(), span, "operand"))
}

func MemAlloc(c Context, span Span, element resolvedmodel.Type, count lean.Option[Value]) checkedValue {
	t := c.convert(element)
	if !count.IsSome() {
		return value(types.Pointer(t), typed.MakeAlloc(span, c.layout(t), lean.None[typed.Expression]()))
	}

	return value(types.Pointer(t), typed.MakeAlloc(span, c.layout(t), lean.Some(count.Get().Expression)),
		hasType(count.Get(), types.Index(), span, "number of elements"))
}

func MemFree(_ Context, span Span, pointer Value) checkedValue {
	return value(types.Void(), typed.MakeFree(span, pointer.Expression), isPointer(pointer, span))
}

func MemPtr(c Context, node resolvedmodel.MemPtr) checkedValue {
	declared := c.variables[node.Variable.Key.ID]

	return value(types.Pointer(declared.typ), typed.MakeAddressOf(node.Span, declared.name))
}

func MemGep(c Context, span Span, pointer Value, index lean.Option[Value], path lean.List[resolvedmodel.FieldName]) checkedValue {
	element := types.Target(pointer.Type)
	if !element.IsSome() {
		return value(types.Void(), typed.Expression{}, isPointer(pointer, span))
	}

	position, inRange := lean.None[typed.Expression](), require(true, span, "")
	if index.IsSome() {
		position, inRange = lean.Some(index.Get().Expression), hasType(index.Get(), types.Index(), span, "index")
	}

	selected, numbers := element.Get(), []uint64{}

	for _, name := range path.ToSlice() {
		number, t, found := c.field(selected, name.Name)
		if !found {
			return value(types.Void(), typed.Expression{}, inRange,
				require(false, name.Span, types.String(selected)+" has no field "+name.Name))
		}

		selected, numbers = t, append(numbers, number)
	}

	return value(types.Pointer(selected),
		typed.MakeElementAddress(span, pointer.Expression, c.layout(element.Get()), position, lean.ListFromSlice(numbers)), inRange)
}

// field returns the number and type of a field.
func (c Context) field(t types.Type, name string) (uint64, types.Type, bool) {
	structure, _ := t.Case().(types.StructType)

	for i, field := range c.structs[structure.ID].fields {
		if types.IsStruct(t) && field.name == name {
			return uint64(i), field.typ, true
		}
	}

	return 0, types.Void(), false
}

// MemCast only changes the type in the source.
func MemCast(c Context, span Span, pointer Value, target resolvedmodel.Type) checkedValue {
	return value(types.Pointer(c.convert(target)), pointer.Expression, isPointer(pointer, span))
}

func MemLoad(c Context, span Span, pointer Value) checkedValue {
	t := types.Target(pointer.Type).UnwrapOr(types.Void())

	return value(t, typed.MakeLoad(span, c.layout(t), pointer.Expression), isPointer(pointer, span))
}

func MemStore(_ Context, span Span, pointer, operand Value) checkedValue {
	return value(types.Void(), typed.MakeStore(span, pointer.Expression, operand.Expression),
		isPointer(pointer, span),
		hasType(operand, types.Target(pointer.Type).UnwrapOr(types.Void()), span, "value"))
}

func CallLocal(c Context, span Span, key scopemodel.Key, arguments lean.List[Value]) checkedValue {
	callee, values, expressions := c.functions[key.ID], arguments.ToSlice(), []typed.Expression{}
	checks := []check{require(len(values) == len(callee.parameters), span,
		callee.source+" needs "+strconv.Itoa(len(callee.parameters))+" arguments but got "+strconv.Itoa(len(values)))}

	for i, argument := range values {
		expressions = append(expressions, argument.Expression)

		if i < len(callee.parameters) {
			checks = append(checks, hasType(argument, callee.parameters[i], span, "argument "+strconv.Itoa(i+1)))
		}
	}

	return value(callee.result, typed.MakeCall(span, c.optionalLayout(callee.result), callee.name, lean.ListFromSlice(expressions)), checks...)
}

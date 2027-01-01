package generatedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/ir"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/lower/identified/model"
)

type value = lean.Result[Value, build.Diagnostics]

func variableRead(span Span, name string) ast.Read {
	return ast.MakeVariableRead(span, name, lean.Nil[uint64]())
}

// Read copies the variable, because a later operand may change it.
func Read(_ Context, span Span, id uint64, t ast.Type, variable string) value {
	b := start(span, id)
	if !isComposite(t) {
		return b.value(t, b.define("", t, ast.MakeAluMove(span, variableRead(span, variable))))
	}

	result := b.temporary(t)
	b.copy(b.addressOf(result, "target"), b.addressOf(variable, "source"), t)

	return b.value(t, variableRead(span, result))
}

func Number(_ Context, span Span, id uint64, t ast.Type, number uint64) value {
	b := start(span, id)

	return b.value(t, b.define("", t, ast.MakeLiteral(span, number)))
}

func Binary(_ Context, span Span, id uint64, t ast.Type, operator ir.Operator, leftValue, rightValue Value) value {
	b := start(span, id)
	left, right := b.use(leftValue), b.use(rightValue)

	switch operator {
	case ir.Add:
		return b.value(t, b.define("", t, ast.MakeAluAddU(span, left, right)))
	case ir.Sub:
		return b.value(t, b.define("", t, ast.MakeAluSubU(span, left, right)))
	case ir.Mul:
		return b.value(t, b.define("", t, ast.MakeAluMulU(span, left, right)))
	case ir.Div:
		return b.value(t, b.define("", t, ast.MakeAluDivU(span, left, right)))
	case ir.Mod:
		return b.value(t, b.define("", t, ast.MakeAluModU(span, left, right)))
	case ir.Equal:
		return b.value(t, b.define("", t, ast.MakeAluEq(span, left, right)))
	case ir.LessThan:
		return b.value(t, b.define("", t, ast.MakeAluLtU(span, left, right)))
	case ir.GreaterThan:
		return b.value(t, b.define("", t, ast.MakeAluLtU(span, right, left)))
	case ir.LessOrEqual:
		return b.value(t, b.not(b.define("greater", t, ast.MakeAluLtU(span, right, left))))
	case ir.GreaterOrEqual:
		return b.value(t, b.not(b.define("less", t, ast.MakeAluLtU(span, left, right))))
	}

	return lean.Err[Value](build.Failure("generated", "generated.operator", "unknown operator "+string(operator), span))
}

func Not(_ Context, span Span, id uint64, operand Value) value {
	b := start(span, id)

	return b.value(boolean(), b.not(b.use(operand)))
}

func (b *builder) not(operand ast.Read) ast.Read {
	zero := b.define("zero", boolean(), ast.MakeLiteral(b.span, 0))

	return b.define("", boolean(), ast.MakeAluEq(b.span, operand, zero))
}

func Alloc(_ Context, span Span, id uint64, element ast.Type, count lean.Option[Value]) value {
	b := start(span, id)

	if !count.IsSome() {
		return b.value(ref(), b.define("", ref(), ast.MakeMemAlloc(span, b.sizeOf(element))))
	}

	number := b.use(count.Get())
	bytes := b.define("bytes", index(), ast.MakeAluMulU(span, number, b.sizeOf(element)))

	return b.value(ref(), b.define("", ref(), ast.MakeMemAlloc(span, bytes)))
}

func Free(_ Context, span Span, pointer Value) value {
	b := start(span, 0)
	b.emit(ast.MakeMemFree(span, b.use(pointer)))

	return b.void()
}

func AddressOf(_ Context, node identifiedmodel.AddressOf) value {
	b := start(node.Span, node.ID)

	return b.value(ref(), b.addressOf(node.Variable, ""))
}

func ElementAddress(
	_ Context,
	span Span,
	id uint64,
	pointerValue Value,
	element ast.Type,
	position lean.Option[Value],
	path lean.List[uint64],
) value {
	b := start(span, id)
	pointer, selected := b.use(pointerValue), ast.MakeNumberIndex(span, 0)

	if position.IsSome() {
		selected = ast.MakeReadIndex(span, b.use(position.Get()))
	}

	return b.value(ref(), b.define("", ref(), ast.MakeMemElementPtr(span, pointer, element, selected, path)))
}

func Load(_ Context, span Span, id uint64, t ast.Type, pointerValue Value) value {
	b := start(span, id)
	pointer := b.use(pointerValue)

	if !isComposite(t) {
		return b.value(t, b.define("", t, ast.MakeMemLoad(span, pointer)))
	}

	result := b.temporary(t)
	b.copy(b.addressOf(result, "target"), pointer, t)

	return b.value(t, variableRead(span, result))
}

func Store(_ Context, span Span, id uint64, pointerValue, operand Value) value {
	b := start(span, id)
	pointer := b.use(pointerValue)
	b.use(operand)
	b.storeTo(pointer, operand)

	return b.void()
}

// Call passes the address of a temporary variable for the result as the first argument.
func Call(_ Context, span Span, id uint64, result lean.Option[ast.Type], function string, arguments lean.List[Value]) value {
	b, reads := start(span, id), []ast.Read{}
	for _, argument := range arguments.ToSlice() {
		reads = append(reads, b.use(argument))
	}

	if !result.IsSome() {
		b.emit(ast.MakeCallLocal(span, function, lean.ListFromSlice(reads)))

		return b.void()
	}

	t, target := result.Get(), b.temporary(result.Get())
	address := b.addressOf(target, "target")
	b.emit(ast.MakeCallLocal(span, function, lean.Cons(address, lean.ListFromSlice(reads))))

	if isComposite(t) {
		return b.value(t, variableRead(span, target))
	}

	return b.value(t, b.define("", t, ast.MakeAluMove(span, variableRead(span, target))))
}

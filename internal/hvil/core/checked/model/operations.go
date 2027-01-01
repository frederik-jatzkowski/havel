package checkedmodel

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/registers/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ir"
	"github.com/frederik-jatzkowski/havel/internal/hvil/typed"
	"github.com/frederik-jatzkowski/havel/internal/hvil/types"
)

// Instructions is the result of an operation. It is empty if the operation has no effect.
type Instructions = lean.Result[lean.List[typed.Instruction], build.Diagnostics]

func emit(instruction typed.Instruction, checks ...check) Instructions {
	return result(lean.Cons(instruction, lean.Nil[typed.Instruction]()), checks...)
}

// emitResult emits nothing if the program discards the result.
func (c Context) emitResult(instruction typed.Instruction, checks ...check) Instructions {
	if types.IsVoid(c.Target.Type) {
		return result(lean.Nil[typed.Instruction](), checks...)
	}

	return emit(instruction, checks...)
}

func Literal(c Context, node registersmodel.Literal) Instructions {
	t := c.Target.Type

	return emit(typed.MakeLiteral(node.Span, c.Target.Place, node.Value),
		require(types.IsScalar(t) || types.IsRef(t), node.Span, "cannot assign scalar literal to "+types.String(t)),
		fits(node.Value, t, node.Span))
}

func AluMove(c Context, node registersmodel.AluMove) Instructions {
	operand := c.read(node.Value)

	return emit(typed.MakeMove(node.Span, c.Target.Place, operand.Place),
		operand.Failure, notComposite(operand),
		require(types.Equal(operand.Type, c.Target.Type), node.Span, "cannot assign "+types.String(operand.Type)+" to "+types.String(c.Target.Type)))
}

func AluAddU(c Context, node registersmodel.AluAddU) Instructions {
	return c.arithmetic(node.Span, ir.Add, node.Left, node.Right)
}

func AluSubU(c Context, node registersmodel.AluSubU) Instructions {
	return c.arithmetic(node.Span, ir.Sub, node.Left, node.Right)
}

func AluMulU(c Context, node registersmodel.AluMulU) Instructions {
	return c.arithmetic(node.Span, ir.Mul, node.Left, node.Right)
}

func AluDivU(c Context, node registersmodel.AluDivU) Instructions {
	return c.arithmetic(node.Span, ir.Div, node.Left, node.Right)
}

func AluModU(c Context, node registersmodel.AluModU) Instructions {
	return c.arithmetic(node.Span, ir.Mod, node.Left, node.Right)
}

// arithmetic compares only the size of the target, so that the result can be a pointer.
func (c Context) arithmetic(span Span, operator ir.Operator, leftRead, rightRead registersmodel.Read) Instructions {
	left, right := c.read(leftRead), c.read(rightRead)

	return emit(typed.MakeBinary(span, c.Target.Place, operator, left.Place, right.Place),
		left.Failure, right.Failure, scalar(left), scalar(right), equalSizes(left, right, span),
		require(types.Size(c.Target.Type) == types.Size(left.Type), span,
			"cannot assign "+types.String(left.Type)+" to "+types.String(c.Target.Type)))
}

func AluEq(c Context, node registersmodel.AluEq) Instructions {
	left, right := c.read(node.Left), c.read(node.Right)

	return emit(typed.MakeBinary(node.Span, c.Target.Place, ir.Equal, left.Place, right.Place),
		left.Failure, right.Failure, notComposite(left), notComposite(right), c.toByte(node.Span), equalSizes(left, right, node.Span))
}

func AluLtU(c Context, node registersmodel.AluLtU) Instructions {
	left, right := c.read(node.Left), c.read(node.Right)

	return emit(typed.MakeBinary(node.Span, c.Target.Place, ir.LessThan, left.Place, right.Place),
		left.Failure, right.Failure, scalar(left), scalar(right), c.toByte(node.Span), equalSizes(left, right, node.Span))
}

func MemAlloc(c Context, node registersmodel.MemAlloc) Instructions {
	size := c.read(node.Size)

	return emit(typed.MakeAlloc(node.Span, c.Target.Place, size.Place),
		size.Failure,
		require(types.IsRef(c.Target.Type), node.Span, types.String(c.Target.Type)+" is not a ref type"),
		require(types.IsScalar(size.Type), size.Span, types.String(size.Type)+" is not a scalar type"))
}

func MemFree(c Context, node registersmodel.MemFree) Instructions {
	pointer := c.read(node.Pointer)

	return emit(typed.MakeFree(node.Span, pointer.Place), pointer.Failure, c.noTarget(node.Span), isRef(pointer, node.Span))
}

func MemLoad(c Context, node registersmodel.MemLoad) Instructions {
	pointer := c.read(node.Pointer)

	return c.emitResult(typed.MakeLoad(node.Span, c.Target.Place, pointer.Place), pointer.Failure, isRef(pointer, node.Span))
}

func MemStore(c Context, node registersmodel.MemStore) Instructions {
	pointer, operand := c.read(node.Pointer), c.read(node.Value)

	return emit(typed.MakeStore(node.Span, pointer.Place, operand.Place),
		pointer.Failure, operand.Failure, c.noTarget(node.Span), isRef(pointer, node.Span), notComposite(operand))
}

func MemCopy(c Context, node registersmodel.MemCopy) Instructions {
	destination, source, size := c.read(node.Destination), c.read(node.Source), c.read(node.Size)

	return emit(typed.MakeCopy(node.Span, destination.Place, source.Place, size.Place),
		destination.Failure, source.Failure, size.Failure, c.noTarget(node.Span),
		isRef(destination, node.Span), isRef(source, node.Span),
		require(types.Equal(size.Type, types.Index()), size.Span, "size must be 8 byte but was "+types.String(size.Type)))
}

func MemPtr(c Context, node registersmodel.MemPtr) Instructions {
	selected := c.variable(node.Span, node.Key.ID, node.Variable, node.Path)
	place, _ := selected.Place.Case().(typed.VariablePlace)

	return c.emitResult(typed.MakeAddressOf(node.Span, c.Target.Place, place.Variable), selected.Failure, c.toRef(node.Span))
}

func MemSizeof(c Context, node registersmodel.MemSizeof) Instructions {
	size, t := types.Size(convert(node.Type)), c.Target.Type

	return c.emitResult(typed.MakeLiteral(node.Span, c.Target.Place, size),
		require(types.IsScalar(t) || types.IsVoid(t), node.Span, "cannot assign size to "+types.String(t)),
		require(types.IsVoid(t) || types.Fits(size, types.Size(t)), node.Span,
			"cannot assign size "+strconv.FormatUint(size, 10)+" to "+types.String(t)+": value too big"))
}

func MemElementPtr(c Context, node registersmodel.MemElementPtr) Instructions {
	pointer, element := c.read(node.Pointer), convert(node.Type)
	selected, size := types.Select(element, node.Path), types.Size(element)
	failure := require(selected.Error == "", node.Span, selected.Error)

	if read, ok := node.Index.Case().(registersmodel.ReadIndex); ok {
		index := c.read(read.Value)

		return c.emitResult(
			typed.MakeElementAddress(node.Span, c.Target.Place, pointer.Place, lean.Some(index.Place), size, selected.Offset),
			pointer.Failure, index.Failure, isRef(pointer, pointer.Span), failure,
			require(types.Equal(index.Type, types.Index()), index.Span, "index must be 8 byte but was "+types.String(index.Type)),
			c.toRef(node.Span))
	}

	number, _ := node.Index.Case().(registersmodel.NumberIndex)

	return c.emitResult(
		typed.MakeElementAddress(node.Span, c.Target.Place, pointer.Place, lean.None[typed.Place](), size, number.Value*size+selected.Offset),
		pointer.Failure, isRef(pointer, pointer.Span), failure, c.toRef(node.Span))
}

func CallLocal(c Context, node registersmodel.CallLocal) Instructions {
	arguments := c.arguments(node.Arguments)

	return emit(typed.MakeCall(node.Span, typed.MakeDirectCallee(node.Function), arguments.Places),
		arguments.Failure, c.noTarget(node.Span),
		isSignature(c.Functions.Find(node.Key.ID).Get(), arguments.Signature, node.Span))
}

func CallDyn(c Context, node registersmodel.CallDyn) Instructions {
	pointer, arguments := c.read(node.Pointer), c.arguments(node.Arguments)

	return emit(typed.MakeCall(node.Span, typed.MakePointerCallee(pointer.Place), arguments.Places),
		pointer.Failure, arguments.Failure, c.noTarget(node.Span),
		isSignature(pointer.Type, arguments.Signature, node.Span))
}

func CallPtr(c Context, node registersmodel.CallPtr) Instructions {
	return emit(typed.MakeFunctionAddress(node.Span, c.Target.Place, node.Function),
		isSignature(c.Target.Type, c.Functions.Find(node.Key.ID).Get(), node.Span))
}

func DebugDump(c Context, node registersmodel.DebugDump) Instructions {
	operand := c.read(node.Value)

	return emit(typed.MakeDump(node.Span, operand.Place), operand.Failure, c.noTarget(node.Span), notComposite(operand))
}

// arguments describes the arguments of a call like the parameters of a function.
type arguments struct {
	Places    lean.List[typed.Place]
	Signature types.Type
	Failure   check
}

func (c Context) arguments(reads lean.List[registersmodel.Read]) arguments {
	places, parameters, failure := []typed.Place{}, []types.Type{}, passed

	for _, read := range reads.ToSlice() {
		argument := c.read(read)
		places, parameters = append(places, argument.Place), append(parameters, argument.Type)

		if !failure.IsSome() {
			failure = argument.Failure
		}
	}

	return arguments{
		Places:    lean.ListFromSlice(places),
		Signature: types.NewTypeFunctionType(types.FunctionType{Parameters: lean.ListFromSlice(parameters)}),
		Failure:   failure,
	}
}

func (c Context) noTarget(span Span) check {
	return require(types.IsVoid(c.Target.Type), span, "cannot assign void to "+types.String(c.Target.Type))
}

func (c Context) toRef(span Span) check {
	return require(types.IsRef(c.Target.Type) || types.IsVoid(c.Target.Type), span, "cannot assign ref to "+types.String(c.Target.Type))
}

func (c Context) toByte(span Span) check {
	return require(types.Equal(c.Target.Type, types.Byte()), span,
		"invalid target type: wants to assign 1 byte to "+types.String(c.Target.Type))
}

func isRef(operand value, span Span) check {
	return require(types.IsRef(operand.Type), span, types.String(operand.Type)+" is not a ref type")
}

func scalar(operand value) check {
	return require(types.IsScalar(operand.Type), operand.Span, "cannot perform alu operations on "+types.String(operand.Type))
}

func notComposite(operand value) check {
	return require(!types.IsComposite(operand.Type), operand.Span, "cannot use composite type "+types.String(operand.Type)+" as a value")
}

func equalSizes(left, right value, span Span) check {
	return require(types.Size(left.Type) == types.Size(right.Type), span,
		"unequally sized parameters "+types.String(left.Type)+" and "+types.String(right.Type))
}

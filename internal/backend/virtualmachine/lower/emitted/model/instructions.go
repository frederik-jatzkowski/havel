package emittedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/framed/layout"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/framed/model"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/place"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ir"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

func Literal(c Context, node framedmodel.Literal) Code {
	b := c.start(node.Span)
	b.write(node.Result, func(result bytecode.R) { b.literal(node.Size, result, node.Value) })

	return b.done()
}

func Address(c Context, node framedmodel.Address) Code {
	b := c.start(node.Span)
	b.write(node.Result, func(result bytecode.R) { b.variable(result, node.Variable) })

	return b.done()
}

func FunctionAddress(c Context, node framedmodel.FunctionAddress) Code {
	b := c.start(node.Span)
	b.write(node.Result, func(result bytecode.R) {
		b.add(ast.MakeLoadLabel(b.Span, result, label(node.Function, entryBlock)))
	})

	return b.done()
}

func Move(c Context, node framedmodel.Move) Code {
	b := c.start(node.Span)
	value := b.read(node.Register, first)
	b.write(node.Result, func(result bytecode.R) { b.two(bytecode.OPAluMove, result, value) })

	return b.done()
}

func Binary(c Context, node framedmodel.Binary) Code {
	b := c.start(node.Span)
	left, right := b.read(node.Left, first), b.read(node.Right, second)
	b.write(node.Result, func(result bytecode.R) { b.three(opcode(node.Operator, node.Size), result, left, right) })

	return b.done()
}

func opcode(operator ir.Operator, size uint64) bytecode.OP {
	switch operator {
	case ir.Add:
		return sized(bytecode.OPAluAddU8, size)
	case ir.Sub:
		return sized(bytecode.OPAluSubU8, size)
	case ir.Mul:
		return sized(bytecode.OPAluMulU8, size)
	case ir.Div:
		return sized(bytecode.OPAluDivU8, size)
	case ir.Mod:
		return sized(bytecode.OPAluModU8, size)
	case ir.Equal:
		return bytecode.OPAluEq
	case ir.LessThan:
		return bytecode.OPAluLtU
	}

	return bytecode.OPUnknown
}

func Load(c Context, node framedmodel.Load) Code {
	b := c.start(node.Span)
	address := b.read(node.Address, first)
	b.write(node.Result, func(result bytecode.R) { b.two(sized(bytecode.OPLoad8, node.Size), result, address) })

	return b.done()
}

func Store(c Context, node framedmodel.Store) Code {
	b := c.start(node.Span)
	address, value := b.read(node.Address, first), b.read(node.Register, second)
	b.two(sized(bytecode.OPStore8, node.Size), address, value)

	return b.done()
}

func Alloc(c Context, node framedmodel.Alloc) Code {
	b := c.start(node.Span)
	bytes := b.read(node.Bytes, first)
	b.write(node.Result, func(result bytecode.R) { b.two(bytecode.OPAlloc, result, bytes) })

	return b.done()
}

func Free(c Context, node framedmodel.Free) Code {
	b := c.start(node.Span)
	b.one(bytecode.OPFree, b.read(node.Pointer, first))

	return b.done()
}

func Copy(c Context, node framedmodel.Copy) Code {
	b := c.start(node.Span)
	destination, source, bytes := b.read(node.Destination, first), b.read(node.Source, second), b.read(node.Bytes, third)
	b.three(bytecode.OPCopy, destination, source, bytes)

	return b.done()
}

func Dump(c Context, node framedmodel.Dump) Code {
	b := c.start(node.Span)
	b.one(bytecode.OPDebugDump, b.read(node.Register, first))

	return b.done()
}

// Call follows the calling sequence of the assembly specification.
func Call(c Context, node framedmodel.Call) Code {
	b := c.start(node.Span)
	b.add(ast.MakeNoOperands(b.Span, bytecode.OPDebugStackPush))
	lean.FoldList(node.Saved, b, func(next place.Save, b *builder) *builder {
		b.saveSlot(next.Slot, next.Register)

		return b
	})
	lean.FoldList(node.Arguments, c.FrameSize+layout.Header, b.argument)

	b.add(ast.MakeCall(b.Span, b.callee(node.Callee), c.FrameSize))
	b.address(bytecode.OPStackPtr, pointer, 8)
	b.two(bytecode.OPLoad64, bytecode.SP, pointer)

	lean.FoldList(node.Saved, b, func(next place.Save, b *builder) *builder {
		b.loadSlot(next.Slot, next.Register)

		return b
	})
	b.add(ast.MakeNoOperands(b.Span, bytecode.OPDebugStackPop))

	return b.done()
}

func (b *builder) callee(callee framedmodel.Callee) bytecode.R {
	switch node := callee.Case().(type) {
	case framedmodel.DirectCallee:
		b.add(ast.MakeLoadLabel(b.Span, pointer, label(node.Function, entryBlock)))
	case framedmodel.PointerCallee:
		return b.read(node.Pointer, first)
	}

	return pointer
}

// argument copies an argument to an offset and returns the offset of the next one.
func (b *builder) argument(argument framedmodel.Argument, offset uint64) uint64 {
	switch node := argument.Case().(type) {
	case framedmodel.RegisterArgument:
		value := b.read(node.Register, first)
		b.address(bytecode.OPStackPtr, second, offset)
		b.two(sized(bytecode.OPStore8, node.Size), second, value)

		return offset + node.Size
	case framedmodel.VariableArgument:
		b.copyVariable(node, offset)

		return offset + node.Size
	}

	return offset
}

func (b *builder) copyVariable(node framedmodel.VariableArgument, offset uint64) {
	switch node.Size {
	case 0:
		return
	case 1, 2, 4, 8:
		b.variable(first, node.Variable)
		b.two(sized(bytecode.OPLoad8, node.Size), first, first)
		b.address(bytecode.OPStackPtr, second, offset)
		b.two(sized(bytecode.OPStore8, node.Size), second, first)
	default:
		b.variable(first, node.Variable)
		b.address(bytecode.OPStackPtr, second, offset)
		b.literal(8, third, node.Size)
		b.three(bytecode.OPCopy, second, first, third)
	}
}

// Return ends the program if the function is main, even if the program itself called it.
func Return(c Context, node framedmodel.Return) Code {
	b := c.start(node.Span)

	if c.Function == mainFunction {
		b.literal(1, first, 0)
		b.one(bytecode.OPExit, first)
	} else {
		b.address(bytecode.OPStackPtr, pointer, 0)
		b.two(bytecode.OPLoad64, bytecode.PC, pointer)
	}

	return b.done()
}

func Goto(c Context, node framedmodel.Goto) Code {
	b := c.start(node.Span)
	b.add(ast.MakeJump(b.Span, label(c.Function, node.Block)))

	return b.done()
}

func If(c Context, node framedmodel.If) Code {
	b := c.start(node.Span)
	b.add(ast.MakeJumpIf(b.Span, b.read(node.Condition, first), label(c.Function, node.Then)))
	b.add(ast.MakeJump(b.Span, label(c.Function, node.Else)))

	return b.done()
}

package expandedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/hvil/core/identified/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ir"
	"github.com/frederik-jatzkowski/havel/internal/hvil/mir"
)

func Literal(_ Context, node identifiedmodel.Literal) Code {
	b := start(node.Span, node.ID)
	b.write(node.Target, func(result string) { b.add(mir.MakeLiteral(b.Span, result, sizeOf(node.Target), node.Value)) })

	return b.done()
}

func Move(_ Context, node identifiedmodel.Move) Code {
	b := start(node.Span, node.ID)
	value := b.read(node.Value, "value")
	b.write(node.Target, func(result string) { b.add(mir.MakeMove(b.Span, result, value)) })

	return b.done()
}

func Binary(_ Context, node identifiedmodel.Binary) Code {
	b := start(node.Span, node.ID)
	left, right := b.read(node.Left, "left"), b.read(node.Right, "right")
	b.write(node.Target, func(result string) {
		b.add(mir.MakeBinary(b.Span, result, node.Operator, sizeOf(node.Left), left, right))
	})

	return b.done()
}

func Alloc(_ Context, node identifiedmodel.Alloc) Code {
	b := start(node.Span, node.ID)
	bytes := b.read(node.Bytes, "bytes")
	b.write(node.Target, func(result string) { b.add(mir.MakeAlloc(b.Span, result, bytes)) })

	return b.done()
}

func Free(_ Context, node identifiedmodel.Free) Code {
	b := start(node.Span, node.ID)
	b.add(mir.MakeFree(b.Span, b.read(node.Pointer, "pointer")))

	return b.done()
}

func Load(_ Context, node identifiedmodel.Load) Code {
	b := start(node.Span, node.ID)
	pointer := b.read(node.Pointer, "pointer")
	b.write(node.Target, func(result string) { b.add(mir.MakeLoad(b.Span, result, sizeOf(node.Target), pointer)) })

	return b.done()
}

func Store(_ Context, node identifiedmodel.Store) Code {
	b := start(node.Span, node.ID)
	pointer, value := b.read(node.Pointer, "pointer"), b.read(node.Value, "value")
	b.add(mir.MakeStore(b.Span, sizeOf(node.Value), pointer, value))

	return b.done()
}

func Copy(_ Context, node identifiedmodel.Copy) Code {
	b := start(node.Span, node.ID)
	destination, source, bytes := b.read(node.Destination, "destination"), b.read(node.Source, "source"), b.read(node.Bytes, "bytes")
	b.add(mir.MakeCopy(b.Span, destination, source, bytes))

	return b.done()
}

func AddressOf(_ Context, node identifiedmodel.AddressOf) Code {
	b := start(node.Span, node.ID)
	b.write(node.Target, func(result string) { b.add(mir.MakeAddress(b.Span, result, node.Variable)) })

	return b.done()
}

func FunctionAddress(_ Context, node identifiedmodel.FunctionAddress) Code {
	b := start(node.Span, node.ID)
	b.write(node.Target, func(result string) { b.add(mir.MakeFunctionAddress(b.Span, result, node.Function)) })

	return b.done()
}

// ElementAddress calculates pointer + index * scale + offset.
func ElementAddress(_ Context, node identifiedmodel.ElementAddress) Code {
	b := start(node.Span, node.ID)
	address := b.read(node.Pointer, "pointer")

	if node.Index.IsSome() {
		index, scale := b.read(node.Index.Get(), "index"), b.literal(node.Scale, "scale")
		distance, element := b.fresh("distance"), b.fresh("element")
		b.add(mir.MakeBinary(b.Span, distance, ir.Mul, ir.PointerSize, index, scale))
		b.add(mir.MakeBinary(b.Span, element, ir.Add, ir.PointerSize, address, distance))
		address = element
	}

	offset := b.literal(node.Offset, "offset")
	b.write(node.Target, func(result string) {
		b.add(mir.MakeBinary(b.Span, result, ir.Add, ir.PointerSize, address, offset))
	})

	return b.done()
}

func Call(_ Context, node identifiedmodel.Call) Code {
	b := start(node.Span, node.ID)
	arguments := lean.FoldList(node.Arguments, nil, func(next identifiedmodel.Place, all []mir.Argument) []mir.Argument {
		return append(all, argument(next))
	})
	b.add(mir.MakeCall(b.Span, b.callee(node.Callee), lean.ListFromSlice(arguments)))

	return b.done()
}

func (b *builder) callee(callee identifiedmodel.Callee) mir.Callee {
	switch node := callee.Case().(type) {
	case identifiedmodel.DirectCallee:
		return mir.MakeDirectCallee(node.Function)
	case identifiedmodel.PointerCallee:
		return mir.MakePointerCallee(b.read(node.Pointer, "callee"))
	}

	return mir.Callee{}
}

func argument(place identifiedmodel.Place) mir.Argument {
	switch node := place.Case().(type) {
	case identifiedmodel.RegisterPlace:
		return mir.MakeRegisterArgument(named(node.Name), node.Size)
	case identifiedmodel.VariablePlace:
		return mir.MakeVariableArgument(node.Variable, node.Size)
	}

	return mir.Argument{}
}

func Dump(_ Context, node identifiedmodel.Dump) Code {
	b := start(node.Span, node.ID)
	b.add(mir.MakeDump(b.Span, b.read(node.Value, "value")))

	return b.done()
}

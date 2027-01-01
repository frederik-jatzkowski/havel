package checkedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/registers/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ir"
	"github.com/frederik-jatzkowski/havel/internal/hvil/typed"
	"github.com/frederik-jatzkowski/havel/internal/hvil/types"
)

type Span = lean.Option[build.SourceSpan]

// Context contains the types of all declarations by the ID of their keys.
type Context struct {
	Functions lean.OrderedMap[uint32, types.Type]
	Variables lean.OrderedMap[uint32, variable]
	Registers lean.OrderedMap[uint32, types.Type]
	// Target is where the current operation writes its result.
	Target target
}

type variable struct {
	Global bool
	Type   types.Type
}

// target has type void if there is no target.
type target struct {
	Type  types.Type
	Place typed.Place
}

func InitialContext(program registersmodel.Program) Context {
	globals := lean.FoldList(program.Globals, Context{}, addGlobal)

	return lean.FoldList(program.Functions, globals, addFunction)
}

func addGlobal(node registersmodel.Global, c Context) Context {
	c.Variables = c.Variables.Insert(node.Key.ID, variable{Global: true, Type: convert(node.Type)})

	return c
}

func addVariable(node registersmodel.Variable, c Context) Context {
	c.Variables = c.Variables.Insert(node.Key.ID, variable{Global: false, Type: convert(node.Type)})

	return c
}

func addFunction(node registersmodel.Function, c Context) Context {
	c.Functions = c.Functions.Insert(node.Key.ID, signature(node))
	c = lean.FoldList(node.Parameters, c, addVariable)
	c = lean.FoldList(node.Locals, c, addVariable)

	return lean.FoldList(node.Blocks, c, addBlock)
}

func addBlock(node registersmodel.Block, c Context) Context {
	return lean.FoldList(node.Instructions, c, addInstruction)
}

func addInstruction(node registersmodel.Instruction, c Context) Context {
	if register, ok := node.Target.Get().Case().(registersmodel.RegisterWrite); ok && node.Target.IsSome() {
		c.Registers = c.Registers.Insert(register.Key.ID, convert(register.Type))
	}

	return c
}

func signature(node registersmodel.Function) types.Type {
	parameters := lean.FoldList(node.Parameters, nil, func(next registersmodel.Variable, all []types.Type) []types.Type {
		return append(all, convert(next.Type))
	})

	return types.NewTypeFunctionType(types.FunctionType{Parameters: lean.ListFromSlice(parameters)})
}

func convert(t registersmodel.Type) types.Type {
	switch node := t.Case().(type) {
	case registersmodel.ScalarType:
		return types.Scalar(node.Size)
	case registersmodel.RefType:
		return types.Pointer()
	case registersmodel.FunctionType:
		return types.NewTypeFunctionType(types.FunctionType{Parameters: convertAll(node.Parameters)})
	case registersmodel.CompositeType:
		return types.NewTypeCompositeType(types.CompositeType{Fields: convertAll(node.Fields)})
	}

	return types.Type{}
}

func convertAll(list lean.List[registersmodel.Type]) lean.List[types.Type] {
	return lean.ListFromSlice(lean.FoldList(list, nil, func(next registersmodel.Type, all []types.Type) []types.Type {
		return append(all, convert(next))
	}))
}

// value is an operand or target with its type. Failure is set if the program uses it in a wrong way.
type value struct {
	Place   typed.Place
	Type    types.Type
	Span    Span
	Failure check
}

func (c Context) read(read registersmodel.Read) value {
	switch node := read.Case().(type) {
	case registersmodel.RegisterRead:
		t := c.Registers.Find(node.Key.ID).Get()

		return value{Place: typed.MakeRegisterPlace(node.Name, types.Size(t)), Type: t, Span: node.Span, Failure: passed}
	case registersmodel.VariableRead:
		return c.variable(node.Span, node.Key.ID, node.Name, node.Path)
	}

	return value{}
}

func (c Context) variable(span Span, key uint32, name string, path lean.List[uint64]) value {
	declared := c.Variables.Find(key).Get()
	selected := types.Select(declared.Type, path)
	place := ir.Variable{Global: declared.Global, Name: name, Offset: selected.Offset}

	return value{
		Place:   typed.MakeVariablePlace(place, types.Size(selected.Type)),
		Type:    selected.Type,
		Span:    span,
		Failure: require(selected.Error == "", span, selected.Error),
	}
}

// WithTarget checks the target of an instruction and makes it available to the operation.
func WithTarget(c Context, node registersmodel.Instruction) lean.Result[Context, build.Diagnostics] {
	if !node.Target.IsSome() {
		c.Target = target{}

		return lean.Ok[Context, build.Diagnostics](c)
	}

	written := value{}

	switch write := node.Target.Get().Case().(type) {
	case registersmodel.RegisterWrite:
		t := convert(write.Type)
		written = value{Place: typed.MakeRegisterPlace(write.Name, types.Size(t)), Type: t, Span: write.Span, Failure: passed}
	case registersmodel.VariableWrite:
		written = c.variable(write.Span, write.Key.ID, write.Name, write.Path)
	}

	c.Target = target{Type: written.Type, Place: written.Place}

	return result(c, written.Failure, require(!types.IsComposite(written.Type), written.Span,
		"cannot have composite type "+types.String(written.Type)+" in register"))
}

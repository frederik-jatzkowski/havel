package allocatedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/machine"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/mir"
)

type Context struct{}

func InitialContext(_ mir.Program) Context { return Context{} }

// Block replaces the virtual registers of a block with their places.
func Block(_ Context, node mir.Block) lean.Result[machine.Block, build.Diagnostics] {
	a := allocate(node)
	code := make([]machine.Instruction, 0, len(a.intervals))

	for position, instruction := range node.Instructions.ToSlice() {
		code = append(code, a.instruction(position, instruction))
	}

	return lean.Ok[machine.Block, build.Diagnostics](
		machine.MakeBlock(node.Span, node.Name, a.slots, lean.ListFromSlice(code), a.terminator(node.Terminator)))
}

func (a *allocation) instruction(position int, instruction mir.Instruction) machine.Instruction {
	switch node := instruction.Case().(type) {
	case mir.Literal:
		return machine.MakeLiteral(node.Span, a.of(node.Result), node.Size, node.Value)
	case mir.Address:
		return machine.MakeAddress(node.Span, a.of(node.Result), node.Variable)
	case mir.FunctionAddress:
		return machine.MakeFunctionAddress(node.Span, a.of(node.Result), node.Function)
	case mir.Move:
		return machine.MakeMove(node.Span, a.of(node.Result), a.of(node.Register))
	case mir.Binary:
		return machine.MakeBinary(node.Span, a.of(node.Result), node.Operator, node.Size, a.of(node.Left), a.of(node.Right))
	case mir.Load:
		return machine.MakeLoad(node.Span, a.of(node.Result), node.Size, a.of(node.Address))
	case mir.Store:
		return machine.MakeStore(node.Span, node.Size, a.of(node.Address), a.of(node.Register))
	case mir.Alloc:
		return machine.MakeAlloc(node.Span, a.of(node.Result), a.of(node.Bytes))
	case mir.Free:
		return machine.MakeFree(node.Span, a.of(node.Pointer))
	case mir.Copy:
		return machine.MakeCopy(node.Span, a.of(node.Destination), a.of(node.Source), a.of(node.Bytes))
	case mir.Call:
		return machine.MakeCall(node.Span, a.callee(node.Callee), a.arguments(node.Arguments), a.saved(position))
	case mir.Dump:
		return machine.MakeDump(node.Span, a.of(node.Register))
	}

	return machine.Instruction{}
}

func (a *allocation) callee(callee mir.Callee) machine.Callee {
	switch node := callee.Case().(type) {
	case mir.DirectCallee:
		return machine.MakeDirectCallee(node.Function)
	case mir.PointerCallee:
		return machine.MakePointerCallee(a.of(node.Pointer))
	}

	return machine.Callee{}
}

func (a *allocation) arguments(list lean.List[mir.Argument]) lean.List[machine.Argument] {
	var arguments []machine.Argument

	for _, argument := range list.ToSlice() {
		switch node := argument.Case().(type) {
		case mir.RegisterArgument:
			arguments = append(arguments, machine.MakeRegisterArgument(a.of(node.Register), node.Size))
		case mir.VariableArgument:
			arguments = append(arguments, machine.MakeVariableArgument(node.Variable, node.Size))
		}
	}

	return lean.ListFromSlice(arguments)
}

func (a *allocation) terminator(terminator mir.Terminator) machine.Terminator {
	switch node := terminator.Case().(type) {
	case mir.Return:
		return machine.MakeReturn(node.Span)
	case mir.Goto:
		return machine.MakeGoto(node.Span, node.Block)
	case mir.If:
		return machine.MakeIf(node.Span, a.of(node.Condition), node.Then, node.Else)
	}

	return machine.Terminator{}
}

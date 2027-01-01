package allocatedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/hvil/mir"
)

// defined returns the register that an instruction defines, or nothing.
func defined(instruction mir.Instruction) string {
	switch node := instruction.Case().(type) {
	case mir.Literal:
		return node.Result
	case mir.Address:
		return node.Result
	case mir.FunctionAddress:
		return node.Result
	case mir.Move:
		return node.Result
	case mir.Binary:
		return node.Result
	case mir.Load:
		return node.Result
	case mir.Alloc:
		return node.Result
	}

	return ""
}

// used returns the registers that an instruction reads.
func used(instruction mir.Instruction) []string {
	switch node := instruction.Case().(type) {
	case mir.Move:
		return []string{node.Register}
	case mir.Binary:
		return []string{node.Left, node.Right}
	case mir.Load:
		return []string{node.Address}
	case mir.Store:
		return []string{node.Address, node.Register}
	case mir.Alloc:
		return []string{node.Bytes}
	case mir.Free:
		return []string{node.Pointer}
	case mir.Copy:
		return []string{node.Destination, node.Source, node.Bytes}
	case mir.Dump:
		return []string{node.Register}
	case mir.Call:
		registers := lean.FoldList(node.Arguments, nil, appendArgument)
		if callee, ok := node.Callee.Case().(mir.PointerCallee); ok {
			registers = append(registers, callee.Pointer)
		}

		return registers
	}

	return nil
}

func appendArgument(next mir.Argument, registers []string) []string {
	if argument, ok := next.Case().(mir.RegisterArgument); ok {
		return append(registers, argument.Register)
	}

	return registers
}

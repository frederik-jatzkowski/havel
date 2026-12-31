// Package formats lists the operands of each VM instruction. A new opcode needs an entry here.
package formats

import "github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"

// Format names the operands in the order in which they are written.
type Format string

const (
	Unknown           Format = "unknown"
	NoOperands        Format = ""
	OneRegister       Format = "register"
	RegisterImmediate Format = "register number"
	TwoRegisters      Format = "register register"
	ThreeRegisters    Format = "register register register"
)

// Of returns Unknown for opcodes that can only be written as a symbolic instruction, such as jumps.
func Of(op bytecode.OP) Format {
	switch op {
	case bytecode.OPDebugStackPush, bytecode.OPDebugStackPop:
		return NoOperands
	case bytecode.OPExit, bytecode.OPDebugDump, bytecode.OPFree:
		return OneRegister
	case bytecode.OPStaticPtr, bytecode.OPStackPtr:
		return RegisterImmediate
	case bytecode.OPAluMove, bytecode.OPAlloc,
		bytecode.OPStore8, bytecode.OPStore16, bytecode.OPStore32, bytecode.OPStore64,
		bytecode.OPLoad8, bytecode.OPLoad16, bytecode.OPLoad32, bytecode.OPLoad64:
		return TwoRegisters
	case bytecode.OPAluAddU8, bytecode.OPAluAddU16, bytecode.OPAluAddU32, bytecode.OPAluAddU64,
		bytecode.OPAluSubU8, bytecode.OPAluSubU16, bytecode.OPAluSubU32, bytecode.OPAluSubU64,
		bytecode.OPAluMulU8, bytecode.OPAluMulU16, bytecode.OPAluMulU32, bytecode.OPAluMulU64,
		bytecode.OPAluDivU8, bytecode.OPAluDivU16, bytecode.OPAluDivU32, bytecode.OPAluDivU64,
		bytecode.OPAluModU8, bytecode.OPAluModU16, bytecode.OPAluModU32, bytecode.OPAluModU64,
		bytecode.OPAluLtU, bytecode.OPAluEq, bytecode.OPCopy:
		return ThreeRegisters
	}

	return Unknown
}

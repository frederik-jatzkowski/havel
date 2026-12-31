// Package checkedmodel rejects items that cannot be encoded. Text and compilers get the same checks.
package checkedmodel

import (
	"math"
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/formats"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

type valid struct{}

type outcome = lean.Result[valid, build.Diagnostics]

func Number(node ast.Number) outcome { return literal(node.Size, node.Value, node.Span) }

func NoOperands(node ast.NoOperands) outcome {
	return format(node.Op, formats.NoOperands, true, node.Span)
}

func OneRegister(node ast.OneRegister) outcome {
	return format(node.Op, formats.OneRegister, exists(node.A), node.Span)
}

func RegisterImmediate(node ast.RegisterImmediate) outcome {
	if node.Immediate > math.MaxUint16 {
		return invalid("range", "offset "+decimal(node.Immediate)+" is out of range, the maximum is 65535", node.Span)
	}

	return format(node.Op, formats.RegisterImmediate, exists(node.A), node.Span)
}

func TwoRegisters(node ast.TwoRegisters) outcome {
	return format(node.Op, formats.TwoRegisters, exists(node.A) && exists(node.B), node.Span)
}

func ThreeRegisters(node ast.ThreeRegisters) outcome {
	return format(node.Op, formats.ThreeRegisters, exists(node.A) && exists(node.B) && exists(node.C), node.Span)
}

func Literal(node ast.Literal) outcome {
	if !exists(node.Register) {
		return missingRegister(node.Span)
	}

	return literal(node.Size, node.Value, node.Span)
}

func JumpIf(node ast.JumpIf) outcome { return register(node.Condition, node.Span) }

func LoadLabel(node ast.LoadLabel) outcome { return register(node.Register, node.Span) }

func Call(node ast.Call) outcome {
	if node.FrameSize > math.MaxUint16 {
		return invalid("range", "frame size "+decimal(node.FrameSize)+" is out of range, the maximum is 65535", node.Span)
	}

	return register(node.Register, node.Span)
}

func format(op bytecode.OP, expected formats.Format, registersExist bool, span lean.Option[build.SourceSpan]) outcome {
	if formats.Of(op) != expected {
		return invalid("format", "instruction "+op.String()+" does not have this form", span)
	}

	if !registersExist {
		return missingRegister(span)
	}

	return lean.Ok[valid, build.Diagnostics](valid{})
}

func literal(size, value uint64, span lean.Option[build.SourceSpan]) outcome {
	switch size {
	case 1, 2, 4:
		if value>>(8*size) != 0 {
			return invalid("range", "value "+decimal(value)+" does not fit in "+decimal(size)+" byte", span)
		}
	case 8:
	default:
		return invalid("size", "invalid size of "+decimal(size)+" byte, expected 1, 2, 4 or 8", span)
	}

	return lean.Ok[valid, build.Diagnostics](valid{})
}

func register(r bytecode.R, span lean.Option[build.SourceSpan]) outcome {
	if !exists(r) {
		return missingRegister(span)
	}

	return lean.Ok[valid, build.Diagnostics](valid{})
}

func exists(r bytecode.R) bool { return r < 32 }

func missingRegister(span lean.Option[build.SourceSpan]) outcome {
	return invalid("register", "register does not exist, the last one is r31", span)
}

func invalid(code, message string, span lean.Option[build.SourceSpan]) outcome {
	return lean.Err[valid](build.Failure("checks", "checks."+code, message, span))
}

func decimal(value uint64) string { return strconv.FormatUint(value, 10) }

// Package encodedmodel encodes items as instruction words. See section 4 of the VM specification.
package encodedmodel

import (
	"math"
	"math/bits"
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/image"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/labels/model"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/located/model"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

type Context struct{}

func InitialContext(_ locatedmodel.Program) Context { return Context{} }

type span = lean.Option[build.SourceSpan]

type words = lean.Result[lean.List[image.Word], build.Diagnostics]

type data = lean.Result[lean.List[uint8], build.Diagnostics]

func Number(_ Context, node locatedmodel.Number) data {
	return lean.Ok[lean.List[uint8], build.Diagnostics](littleEndian(node.Value, node.Size))
}

func LabelAddress(_ Context, key labelsmodel.Key, addresses locatedmodel.AttributeIndex) data {
	return lean.Ok[lean.List[uint8], build.Diagnostics](littleEndian(addresses.Lookup(key).Get(), 8))
}

func Label(_ Context, _ locatedmodel.Label) words {
	return lean.Ok[lean.List[image.Word], build.Diagnostics](lean.List[image.Word]{})
}

func NoOperands(_ Context, node locatedmodel.NoOperands) words {
	return one(node.Span, registers(node.Op, 0, 0, 0))
}

func OneRegister(_ Context, node locatedmodel.OneRegister) words {
	return one(node.Span, registers(node.Op, node.A, 0, 0))
}

func RegisterImmediate(_ Context, node locatedmodel.RegisterImmediate) words {
	return one(node.Span, immediate(node.Op, node.A, uint16(node.Immediate)))
}

func TwoRegisters(_ Context, node locatedmodel.TwoRegisters) words {
	return one(node.Span, registers(node.Op, node.A, node.B, 0))
}

func ThreeRegisters(_ Context, node locatedmodel.ThreeRegisters) words {
	return one(node.Span, registers(node.Op, node.A, node.B, node.C))
}

func Literal(_ Context, node locatedmodel.Literal) words {
	switch node.Size {
	case 1:
		return one(node.Span, immediate(bytecode.OPLit8, node.Register, uint16(node.Value)))
	case 2: // the only format with the high byte first
		return one(node.Span, immediate(bytecode.OPLit16, node.Register, bits.ReverseBytes16(uint16(node.Value))))
	case 4:
		return ok(word(node.Span, registers(bytecode.OPLit32, node.Register, 0, 0),
			word(node.Span, uint32(node.Value), lean.List[image.Word]{})))
	}

	return literal64(node.Span, node.Register, node.Value)
}

func Jump(_ Context, at span, address uint64, key labelsmodel.Key, addresses locatedmodel.AttributeIndex) words {
	return jump(at, bytecode.OPJumpRelative, 0, address, addresses.Lookup(key).Get())
}

func JumpIf(
	_ Context, at span, condition bytecode.R, address uint64, key labelsmodel.Key, addresses locatedmodel.AttributeIndex,
) words {
	return jump(at, bytecode.OPJumpRelativeIf, condition, address, addresses.Lookup(key).Get())
}

func LoadLabel(_ Context, at span, register bytecode.R, key labelsmodel.Key, addresses locatedmodel.AttributeIndex) words {
	return literal64(at, register, addresses.Lookup(key).Get())
}

func Call(_ Context, node locatedmodel.Call) words {
	return one(node.Span, immediate(bytecode.OPCall, node.Register, uint16(node.FrameSize)))
}

func jump(at span, op bytecode.OP, condition bytecode.R, from, to uint64) words {
	distance := int64(to) - int64(from)
	if distance < math.MinInt16 || distance > math.MaxInt16 {
		return lean.Err[lean.List[image.Word]](build.Failure("encoding", "encoding.jump_distance",
			"jump of "+strconv.FormatInt(distance, 10)+" words is out of range, the limits are -32768 and 32767", at))
	}

	return one(at, immediate(op, condition, uint16(distance)))
}

func literal64(at span, register bytecode.R, value uint64) words {
	return ok(word(at, registers(bytecode.OPLit64, register, 0, 0),
		word(at, uint32(value), word(at, uint32(value>>32), lean.List[image.Word]{}))))
}

// registers and immediate put the opcode into the lowest byte.
func registers(op bytecode.OP, a, b, c bytecode.R) uint32 {
	return uint32(op) | uint32(a)<<8 | uint32(b)<<16 | uint32(c)<<24
}

func immediate(op bytecode.OP, a bytecode.R, value uint16) uint32 {
	return uint32(op) | uint32(a)<<8 | uint32(value)<<16
}

func word(at span, value uint32, rest lean.List[image.Word]) lean.List[image.Word] {
	return lean.Cons(image.MakeWord(at, value), rest)
}

func one(at span, value uint32) words { return ok(word(at, value, lean.List[image.Word]{})) }

func ok(list lean.List[image.Word]) words {
	return lean.Ok[lean.List[image.Word], build.Diagnostics](list)
}

func littleEndian(value, size uint64) lean.List[uint8] {
	if size == 0 {
		return lean.List[uint8]{}
	}

	return lean.Cons(uint8(value), littleEndian(value>>8, size-1))
}

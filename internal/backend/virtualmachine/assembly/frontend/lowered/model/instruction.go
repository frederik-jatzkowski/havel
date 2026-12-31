package loweredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/formats"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

// Instruction chooses the instruction for a mnemonic and checks its operands.
func Instruction(
	_ Context,
	span lean.Option[build.SourceSpan],
	mnemonic string,
	list lean.List[Operands],
) lean.Result[ast.Item, build.Diagnostics] {
	operands := lean.FoldList(list, Operands{}, merge)
	line := line{Span: span, Mnemonic: mnemonic, Operands: operands}

	switch mnemonic {
	case "jump_to_label":
		return line.expect("label", ast.MakeJump(span, operands.Label))
	case "jump_to_label_if":
		return line.expect("register label", ast.MakeJumpIf(span, operands.A, operands.Label))
	case "load_label":
		return line.expect("register label", ast.MakeLoadLabel(span, operands.A, operands.Label))
	case "call":
		return line.expect("register number", ast.MakeCall(span, operands.A, operands.Number))
	case "lit8":
		return line.literal(1)
	case "lit16":
		return line.literal(2)
	case "lit32":
		return line.literal(4)
	case "lit64":
		return line.literal(8)
	}

	return line.direct()
}

type line struct {
	Span     lean.Option[build.SourceSpan]
	Mnemonic string
	Operands Operands
}

func (l line) literal(size uint64) lean.Result[ast.Item, build.Diagnostics] {
	return l.expect("register number", ast.MakeLiteral(l.Span, size, l.Operands.A, l.Operands.Number))
}

// direct builds an instruction that has the name of its opcode.
func (l line) direct() lean.Result[ast.Item, build.Diagnostics] {
	op, err := bytecode.ParseOP(l.Mnemonic)
	if err != nil {
		return l.unknown()
	}

	format, operands := formats.Of(op), l.Operands

	switch format {
	case formats.NoOperands:
		return l.expect(format, ast.MakeNoOperands(l.Span, op))
	case formats.OneRegister:
		return l.expect(format, ast.MakeOneRegister(l.Span, op, operands.A))
	case formats.RegisterImmediate:
		return l.expect(format, ast.MakeRegisterImmediate(l.Span, op, operands.A, operands.Number))
	case formats.TwoRegisters:
		return l.expect(format, ast.MakeTwoRegisters(l.Span, op, operands.A, operands.B))
	case formats.ThreeRegisters:
		return l.expect(format, ast.MakeThreeRegisters(l.Span, op, operands.A, operands.B, operands.C))
	}

	return l.unknown()
}

func (l line) unknown() lean.Result[ast.Item, build.Diagnostics] {
	return lean.Err[ast.Item](failure("unknown", "unknown instruction "+l.Mnemonic, l.Span))
}

func (l line) expect(format formats.Format, item ast.Item) lean.Result[ast.Item, build.Diagnostics] {
	if l.Operands.Format != format {
		return lean.Err[ast.Item](failure("operands",
			"wrong operands for "+l.Mnemonic+": expected "+describe(format)+" but got "+describe(l.Operands.Format), l.Span))
	}

	return lean.Ok[ast.Item, build.Diagnostics](item)
}

func describe(format formats.Format) string {
	if format == formats.NoOperands {
		return "none"
	}

	return "\"" + string(format) + "\""
}

// Program treats a missing static section like an empty one.
func Program(
	_ Context,
	static lean.Option[lean.List[ast.Datum]],
	code lean.List[ast.Item],
) lean.Result[ast.Program, build.Diagnostics] {
	return lean.Ok[ast.Program, build.Diagnostics](ast.MakeProgram(static.Get(), code))
}

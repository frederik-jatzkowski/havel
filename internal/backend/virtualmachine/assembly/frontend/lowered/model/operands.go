package loweredmodel

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/formats"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend/numbered/model"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

type Context struct{}

func InitialContext(_ numberedmodel.Program) Context { return Context{} }

// Operands collects the operands of a line. Format tells which fields are set.
// No instruction has more than three registers, one number and one label.
type Operands struct {
	Format  formats.Format
	A, B, C bytecode.R
	Number  uint64
	Label   string
}

// Register converts a register operand.
func Register(_ Context, node numberedmodel.RegisterOperand) lean.Result[Operands, build.Diagnostics] {
	switch node.Name {
	case "pc":
		return lean.Ok[Operands, build.Diagnostics](Operands{Format: "register", A: bytecode.PC})
	case "sp":
		return lean.Ok[Operands, build.Diagnostics](Operands{Format: "register", A: bytecode.SP})
	}

	number, err := strconv.ParseUint(node.Name[1:], 10, 8)
	if err != nil || number < 2 || number > 31 {
		return lean.Err[Operands](failure("register", "unknown register "+node.Name+", expected pc, sp or r2 to r31", node.Span))
	}

	return lean.Ok[Operands, build.Diagnostics](Operands{Format: "register", A: bytecode.R(number)})
}

func Number(_ Context, value uint64) lean.Result[Operands, build.Diagnostics] {
	return lean.Ok[Operands, build.Diagnostics](Operands{Format: "number", Number: value})
}

func Label(_ Context, name string) lean.Result[Operands, build.Diagnostics] {
	return lean.Ok[Operands, build.Diagnostics](Operands{Format: "label", Label: name})
}

func ByteName(_ Context, _ numberedmodel.ByteName) lean.Result[string, build.Diagnostics] {
	return lean.Ok[string, build.Diagnostics]("byte")
}

// merge appends one operand to the ones before it.
func merge(next, all Operands) Operands {
	if all.Format == formats.NoOperands {
		return next
	}

	merged := all
	merged.Format = all.Format + " " + next.Format

	switch {
	case next.Format == "number":
		merged.Number = next.Number
	case next.Format == "label":
		merged.Label = next.Label
	case all.Format == formats.OneRegister:
		merged.B = next.A
	case all.Format == formats.TwoRegisters:
		merged.C = next.A
	}

	return merged
}

func failure(code, message string, span lean.Option[build.SourceSpan]) build.Diagnostics {
	return build.Failure("instructions", "instructions."+code, message, span)
}

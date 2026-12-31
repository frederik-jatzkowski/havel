package assembly

import (
	"fmt"
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
)

// Print writes a program in the text form that Assemble reads.
func Print(program ast.Program) string {
	out := &strings.Builder{}

	if !program.Static.IsEmpty() {
		out.WriteString(".static\n")
		lean.FoldList(program.Static, out, printDatum)
		out.WriteByte('\n')
	}

	out.WriteString(".code\n")
	lean.FoldList(program.Code, out, printItem)

	return out.String()
}

func printDatum(datum ast.Datum, out *strings.Builder) *strings.Builder {
	switch node := datum.Case().(type) {
	case ast.Number:
		fmt.Fprintf(out, "  %d (%d byte)\n", node.Value, node.Size)
	case ast.LabelAddress:
		fmt.Fprintf(out, "  &%s\n", node.Label)
	}

	return out
}

func printItem(item ast.Item, out *strings.Builder) *strings.Builder {
	switch node := item.Case().(type) {
	case ast.Label:
		fmt.Fprintf(out, "%s:\n", node.Name)
	case ast.NoOperands:
		fmt.Fprintf(out, "  %s\n", node.Op)
	case ast.OneRegister:
		fmt.Fprintf(out, "  %s %s\n", node.Op, node.A)
	case ast.RegisterImmediate:
		fmt.Fprintf(out, "  %s %s %d\n", node.Op, node.A, node.Immediate)
	case ast.TwoRegisters:
		fmt.Fprintf(out, "  %s %s %s\n", node.Op, node.A, node.B)
	case ast.ThreeRegisters:
		fmt.Fprintf(out, "  %s %s %s %s\n", node.Op, node.A, node.B, node.C)
	case ast.Literal:
		fmt.Fprintf(out, "  lit%d %s %d\n", node.Size*8, node.Register, node.Value)
	case ast.Jump:
		fmt.Fprintf(out, "  jump_to_label %s\n", node.Label)
	case ast.JumpIf:
		fmt.Fprintf(out, "  jump_to_label_if %s %s\n", node.Condition, node.Label)
	case ast.LoadLabel:
		fmt.Fprintf(out, "  load_label %s %s\n", node.Register, node.Label)
	case ast.Call:
		fmt.Fprintf(out, "  call %s %d\n", node.Register, node.FrameSize)
	}

	return out
}

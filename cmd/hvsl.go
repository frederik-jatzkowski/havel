package cmd

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/inspect"
	"github.com/spf13/cobra"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
	"github.com/frederik-jatzkowski/havel/internal/compiler/hvslvm"
	"github.com/frederik-jatzkowski/havel/internal/hvil/print"
)

func NewHvslCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hvsl",
		Short: "Contains all commands for working with HVSL, the level above HVIL.",
	}

	cmd.AddCommand(NewHvslAsmCmd())
	cmd.AddCommand(NewHvslHvilCmd())
	cmd.AddCommand(NewHvslInspectCmd())
	cmd.AddCommand(NewHvslRunCmd())

	return cmd
}

func NewHvslAsmCmd() *cobra.Command {
	return newPrintCmd("asm <file.hvsl>", "Compiles a file and prints its assembly.", hvslvm.Assembly, assembly.Print)
}

func NewHvslHvilCmd() *cobra.Command {
	return newPrintCmd("hvil <file.hvsl>", "Compiles a file and prints its HVIL.", hvslvm.HVIL, print.Program)
}

func NewHvslInspectCmd() *cobra.Command {
	return newInspectCmd("<file.hvsl>", "Compiles", func(path string, source []byte, observe inspect.Observer) {
		// The recording contains the errors.
		_, _ = hvslvm.Inspect(path, source, observe)
	})
}

func NewHvslRunCmd() *cobra.Command {
	return newRunCmd("<file.hvsl>", "Compiles", hvslvm.Compile)
}

package cmd

import (
	"github.com/spf13/cobra"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
	"github.com/frederik-jatzkowski/havel/internal/compiler/hvilvm"
)

func NewHvilAsmCmd() *cobra.Command {
	return newPrintCmd("asm <file.hvil>", "Compiles a file and prints its assembly.", hvilvm.Assembly, assembly.Print)
}

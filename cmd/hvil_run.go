package cmd

import (
	"github.com/spf13/cobra"

	"github.com/frederik-jatzkowski/havel/internal/compiler/hvilvm"
)

func NewHvilRunCmd() *cobra.Command {
	return newRunCmd("<file.hvil>", "Compiles", hvilvm.Compile)
}

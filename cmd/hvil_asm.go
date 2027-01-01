package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
	"github.com/frederik-jatzkowski/havel/internal/compiler/hvilvm"
)

func NewHvilAsmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "asm <file.hvil>",
		Short: "Compiles a file and prints its assembly.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			cmd.SilenceErrors = true

			source, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}

			program, err := hvilvm.Assembly(args[0], source)
			if err != nil {
				return err
			}

			_, err = fmt.Fprint(cmd.OutOrStdout(), assembly.Print(program))

			return err
		},
	}
}

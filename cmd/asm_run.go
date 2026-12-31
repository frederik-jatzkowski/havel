package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine"
)

func NewAsmRunCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "run <file.hasm>",
		Short: "Assembles a file, executes it and exits with the exit code of the program.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			cmd.SilenceErrors = true

			source, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}

			program, err := assembly.Assemble(args[0], source)
			if err != nil {
				return err
			}

			vm := virtualmachine.New(1024*1024, os.Stdin, os.Stdout, os.Stderr)
			if err := vm.Execute(program); err != nil {
				return err
			}

			os.Exit(vm.ExitCode())

			return nil
		},
	}
}

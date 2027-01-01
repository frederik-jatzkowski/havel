package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

// newRunCmd creates a command that executes a file. The verb says what the compiler does to it before.
func newRunCmd(file, verb string, compile func(path string, source []byte) (*bytecode.P, error)) *cobra.Command {
	return &cobra.Command{
		Use:   "run " + file,
		Short: verb + " a file, executes it and exits with the exit code of the program.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			cmd.SilenceErrors = true

			source, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}

			program, err := compile(args[0], source)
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

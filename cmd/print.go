package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// newPrintCmd creates a command that compiles a file to another language and prints the result.
func newPrintCmd[Program any](
	use, short string,
	compile func(path string, source []byte) (Program, error),
	print func(Program) string,
) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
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

			_, err = fmt.Fprint(cmd.OutOrStdout(), print(program))

			return err
		},
	}
}

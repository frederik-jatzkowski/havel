package cmd

import "github.com/spf13/cobra"

func NewAsmCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "asm",
		Short: "Contains all commands for working with Havel assembly.",
	}

	cmd.AddCommand(NewAsmRunCmd())

	return cmd
}

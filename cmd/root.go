package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func Execute() {
	cmd := &cobra.Command{
		Use: "havel",
	}

	cmd.AddCommand(NewAsmCmd())
	cmd.AddCommand(NewHvilCmd())
	cmd.AddCommand(NewHvslCmd())

	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

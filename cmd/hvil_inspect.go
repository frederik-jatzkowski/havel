package cmd

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/inspect"
	"github.com/spf13/cobra"

	"github.com/frederik-jatzkowski/havel/internal/compiler/hvilvm"
)

func NewHvilInspectCmd() *cobra.Command {
	return newInspectCmd("<file.hvil>", "Compiles", func(path string, source []byte, observe inspect.Observer) {
		// The recording contains the errors.
		_, _ = hvilvm.Inspect(path, source, observe)
	})
}

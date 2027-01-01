package cmd

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/inspect"
	"github.com/spf13/cobra"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
)

func NewAsmInspectCmd() *cobra.Command {
	return newInspectCmd("<file.hasm>", "Assembles", func(path string, source []byte, observe inspect.Observer) {
		// The recording contains the errors.
		_, _ = assembly.Inspect(path, source, observe)
	})
}

package cmd

import (
	"github.com/spf13/cobra"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
)

func NewAsmRunCmd() *cobra.Command {
	return newRunCmd("<file.hasm>", "Assembles", assembly.Assemble)
}

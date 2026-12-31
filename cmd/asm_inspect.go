package cmd

import (
	"errors"
	"os"
	"os/signal"

	"github.com/frederik-jatzkowski/gosetta/pkg/inspect"
	"github.com/spf13/cobra"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
)

func NewAsmInspectCmd() *cobra.Command {
	var (
		step    int
		diff    bool
		trace   bool
		serve   bool
		address string
	)

	cmd := &cobra.Command{
		Use:   "inspect <file.hasm>",
		Short: "Assembles a file and shows what each pass did.",
		Long: "Assembles a file and shows what each pass did.\n\n" +
			"Without flags, it lists all steps. Use --trace to see what every pass did, --step to read the\n" +
			"result of one step, or --serve to browse them. Every line of --trace and --step contains the step,\n" +
			"the path of a node and its source position, so the output can be searched with grep.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if diff && step == 0 {
				return errors.New("--diff needs --step")
			}

			cmd.SilenceUsage = true
			cmd.SilenceErrors = true

			source, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}

			recording := inspect.Record(args[0], func(observe inspect.Observer) {
				// The recording contains the errors.
				_, _ = assembly.Inspect(args[0], source, observe)
			})

			switch {
			case serve:
				ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
				defer stop()

				return recording.Serve(ctx, address)
			case trace:
				return recording.WriteTrace(cmd.OutOrStdout())
			case diff:
				return recording.WriteDiff(cmd.OutOrStdout(), step)
			case step != 0:
				return recording.WriteStep(cmd.OutOrStdout(), step)
			default:
				return recording.WriteSteps(cmd.OutOrStdout())
			}
		},
	}

	cmd.Flags().IntVar(&step, "step", 0, "show the result of the step with this number")
	cmd.Flags().BoolVar(&diff, "diff", false, "show only what the step changed")
	cmd.Flags().BoolVar(&trace, "trace", false, "show what every pass did")
	cmd.Flags().BoolVar(&serve, "serve", false, "show all steps on a web page")
	cmd.Flags().StringVar(&address, "address", "localhost:7777", "address of the web page")
	cmd.MarkFlagsMutuallyExclusive("serve", "step", "trace")

	return cmd
}

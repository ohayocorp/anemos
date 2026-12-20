package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func getCompileCommand(program *AnemosProgram) *cobra.Command {
	return &cobra.Command{
		Use:   "compile [directory]",
		Short: "Compiles a TypeScript project.",
		Long:  "Compiles a TypeScript project into dist using the same temporary configuration as build. Run this before packaging or publishing a TypeScript package.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			directory := "."
			if len(args) > 0 {
				directory = args[0]
			}

			directory, err := filepath.Abs(directory)
			if err != nil {
				return fmt.Errorf("failed to get absolute project directory: %w", err)
			}

			info, err := os.Stat(directory)
			if err != nil {
				return fmt.Errorf("failed to read project directory: %w", err)
			}
			if !info.IsDir() {
				return fmt.Errorf("expected a project directory: %s", directory)
			}

			return compileTypeScriptSources(program, directory, filepath.Join(directory, "**", "*.ts"))
		},
	}
}

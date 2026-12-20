package cmd

import (
	"io/fs"
	"log/slog"
	"os"

	"github.com/go-logr/logr"
	"github.com/ohayocorp/anemos/pkg/js"
	"github.com/ohayocorp/anemos/pkg/util"
	"github.com/spf13/cobra"
	ctrl "sigs.k8s.io/controller-runtime"
)

type AnemosProgram struct {
	RootCommand               *cobra.Command
	RegisterRuntimeCallback   func(runtime *js.JsRuntime) error
	InitializeRuntimeCallback func(runtime *js.JsRuntime) error
	ExtraJsDeclarations       []fs.FS
	AllowedReadDirectories    []string
	AllowedWriteDirectories   []string
	permissionsFilePath       string
}

func Run(program *AnemosProgram) error {
	rootCmd := program.RootCommand
	rootCmd.Version = util.AppVersion
	rootCmd.SetVersionTemplate("{{.Version}}")

	logLevelVar := &slog.LevelVar{}
	logHandlerOptions := &slog.HandlerOptions{
		Level: logLevelVar,
	}

	slog.SetDefault(slog.New(NewCliSlogHandler(os.Stdout, logHandlerOptions)))
	ctrl.SetLogger(logr.FromSlogHandler(slog.Default().Handler()))

	var isVerbose bool
	var permissionsFile string

	rootCmd.PersistentFlags().BoolVarP(&isVerbose, "verbose", "v", false, "enable verbose logging")
	rootCmd.PersistentFlags().StringArrayVar(&program.AllowedReadDirectories, "allow-read", program.AllowedReadDirectories, "Additional directory scripts may read (relative to the working directory; repeatable)")
	rootCmd.PersistentFlags().StringArrayVar(&program.AllowedWriteDirectories, "allow-write", program.AllowedWriteDirectories, "Additional directory scripts may write (relative to the working directory; repeatable)")
	rootCmd.PersistentFlags().StringVar(&permissionsFile, "permissions-file", "", "JSON permissions file (default: anemos.permissions.json beside the build file; directories are relative to the file)")
	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		rootCmd.SilenceUsage = true
		rootCmd.SilenceErrors = true

		if isVerbose {
			logLevelVar.Set(slog.LevelDebug)
		}

		if cmd.Flags().Changed("permissions-file") {
			program.permissionsFilePath = permissionsFile
			directories, err := loadReadPermissions(permissionsFile, program.AllowedReadDirectories)
			if err != nil {
				return err
			}
			program.AllowedReadDirectories = directories
		} else if cmd.Name() == "build" && len(args) > 0 {
			directories, err := loadDefaultReadPermissions(args[0], program.AllowedReadDirectories)
			if err != nil {
				return err
			}
			program.AllowedReadDirectories = directories
		}

		return nil
	}

	rootCmd.AddCommand(
		getNewProjectCommand(program),
		getWriteDeclarationsCommand(program),
		getBuildCommand(program),
		getCompileCommand(program),
		getPackageCommand(),
		getApplyCommand(program),
		getDeleteCommand(program),
		getListCommand(program),
	)

	return rootCmd.Execute()
}

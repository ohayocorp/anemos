package cmd

import (
	"os"

	"github.com/ohayocorp/anemos/pkg/js"
	"github.com/spf13/cobra"
)

type packageCommand struct {
}

func getPackageCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "package",
		Short: "Manages NPM packages.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	p := &packageCommand{}

	command.AddCommand(
		p.getRunCommand(),
		p.getInstallCommand(),
		p.getAddCommand(),
		p.getUpdateCommand(),
		p.getRemoveCommand(),
		p.getPackCommand(),
		p.getPublishCommand(),
		p.getLoginCommand(),
		p.getConfigCommand(),
		getPackageRegistryCommand(),
		p.getLinkCommand(),
		p.getUnlinkCommand(),
	)

	return command
}

func (p *packageCommand) getRunCommand() *cobra.Command {
	return &cobra.Command{
		Use:                "run",
		Short:              "Runs a package.json script",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return js.RunBunCommand(js.BunCommand{
				Description: "Running script",
				Args:        append([]string{"run"}, args...),
				Stdout:      os.Stdout,
				Stderr:      os.Stderr,
				Stdin:       os.Stdin,
			})
		},
	}
}

func (p *packageCommand) getPackCommand() *cobra.Command {
	return &cobra.Command{
		Use:                "pack",
		Short:              "Packages the application for distribution",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := preparePackageResources(args, false); err != nil {
				return err
			}
			return js.RunBunCommand(js.BunCommand{
				Description: "Packaging application",
				Args:        append([]string{"pm", "pack"}, args...),
				Stdout:      os.Stdout,
				Stderr:      os.Stderr,
				Stdin:       os.Stdin,
			})
		},
	}
}

func (p *packageCommand) getPublishCommand() *cobra.Command {
	return &cobra.Command{
		Use:                "publish",
		Short:              "Publish the package to the registry",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := preparePackageResources(args, true); err != nil {
				return err
			}
			return js.RunBunCommand(js.BunCommand{
				Description: "Publishing application",
				Args:        append([]string{"publish"}, args...),
				Stdout:      os.Stdout,
				Stderr:      os.Stderr,
				Stdin:       os.Stdin,
			})
		},
	}
}

func (p *packageCommand) getLoginCommand() *cobra.Command {
	return &cobra.Command{
		Use:                "login",
		Short:              "Log in to the package registry",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return js.RunBunCommand(js.BunCommand{
				Description: "Logging in to the package registry",
				Args:        append([]string{"x", "npm", "login"}, args...),
				Stdout:      os.Stdout,
				Stderr:      os.Stderr,
				Stdin:       os.Stdin,
			})
		},
	}
}

func (p *packageCommand) getConfigCommand() *cobra.Command {
	return &cobra.Command{
		Use:                "config",
		Short:              "Manage NPM configuration",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return js.RunBunCommand(js.BunCommand{
				Description: "Managing NPM configuration",
				Args:        append([]string{"x", "npm", "config"}, args...),
				Stdout:      os.Stdout,
				Stderr:      os.Stderr,
				Stdin:       os.Stdin,
			})
		},
	}
}

func (p *packageCommand) getInstallCommand() *cobra.Command {
	return &cobra.Command{
		Use:                "install",
		Short:              "Installs the dependencies defined in the package.json",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return js.RunBunCommand(js.BunCommand{
				Description: "Installing dependencies",
				Args:        append([]string{"install"}, args...),
				Stdout:      os.Stdout,
				Stderr:      os.Stderr,
				Stdin:       os.Stdin,
			})
		},
	}
}

func (p *packageCommand) getAddCommand() *cobra.Command {
	return &cobra.Command{
		Use:                "add",
		Short:              "Add a dependency to package.json",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return js.RunBunCommand(js.BunCommand{
				Description: "Adding dependencies",
				Args:        append([]string{"add"}, args...),
				Stdout:      os.Stdout,
				Stderr:      os.Stderr,
				Stdin:       os.Stdin,
			})
		},
	}
}

func (p *packageCommand) getUpdateCommand() *cobra.Command {
	return &cobra.Command{
		Use:                "update",
		Short:              "Update dependencies in package.json",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return js.RunBunCommand(js.BunCommand{
				Description: "Updating dependencies",
				Args:        append([]string{"update"}, args...),
				Stdout:      os.Stdout,
				Stderr:      os.Stderr,
				Stdin:       os.Stdin,
			})
		},
	}
}

func (p *packageCommand) getRemoveCommand() *cobra.Command {
	return &cobra.Command{
		Use:                "remove",
		Short:              "Remove a dependency from package.json",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return js.RunBunCommand(js.BunCommand{
				Description: "Removing dependencies",
				Args:        append([]string{"remove"}, args...),
				Stdout:      os.Stdout,
				Stderr:      os.Stderr,
				Stdin:       os.Stdin,
			})
		},
	}
}

func (p *packageCommand) getLinkCommand() *cobra.Command {
	return &cobra.Command{
		Use:                "link",
		Short:              "Link a local package",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return js.RunBunCommand(js.BunCommand{
				Description: "Linking dependencies",
				Args:        append([]string{"link"}, args...),
				Stdout:      os.Stdout,
				Stderr:      os.Stderr,
				Stdin:       os.Stdin,
			})
		},
	}
}

func (p *packageCommand) getUnlinkCommand() *cobra.Command {
	return &cobra.Command{
		Use:                "unlink",
		Short:              "Unlink a local package",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return js.RunBunCommand(js.BunCommand{
				Description: "Unlinking dependencies",
				Args:        append([]string{"unlink"}, args...),
				Stdout:      os.Stdout,
				Stderr:      os.Stderr,
				Stdin:       os.Stdin,
			})
		},
	}
}

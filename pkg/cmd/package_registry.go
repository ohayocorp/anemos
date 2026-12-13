package cmd

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type registryAuthOptions struct {
	authType   string
	tokenEnv   string
	tokenStdin bool
}

func getPackageRegistryCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "registry",
		Short: "Manage scoped npm registries and credentials",
	}
	command.AddCommand(
		getRegistryAddCommand(),
		getRegistryLoginCommand(),
		getRegistryListCommand(),
		getRegistryRemoveCommand(),
	)
	return command
}

func (options *registryAuthOptions) addFlags(command *cobra.Command) {
	command.Flags().StringVar(&options.authType, "auth-type", "token", "Authentication type: token, basic (including Nexus user tokens), or none")
	command.Flags().StringVar(&options.tokenEnv, "token-env", "", "Save a reference to this environment variable instead of prompting for a token")
	command.Flags().BoolVar(&options.tokenStdin, "token-stdin", false, "Read a bearer token (or base64 user:password for basic auth) from standard input")
	command.MarkFlagsMutuallyExclusive("token-env", "token-stdin")
}

func getRegistryAddCommand() *cobra.Command {
	options := &registryAuthOptions{}
	command := &cobra.Command{
		Use:   "add [scope] [url]",
		Short: "Add a registry mapping to the project's .npmrc",
		Example: `  anemos package registry add
  anemos package registry add @customer https://npm.customer.example/
  anemos package registry add @customer https://npm.customer.example/ --auth-type none`,
		Args: cobra.MaximumNArgs(2),
		RunE: func(command *cobra.Command, args []string) error {
			project, user, err := readRegistryConfigs()
			if err != nil {
				return err
			}

			input := bufio.NewReader(command.InOrStdin())

			var scope, registryURL string
			if len(args) > 0 {
				scope = args[0]
			} else if scope, err = registryPrompt(command, input, "Package scope: "); err != nil {
				return err
			}

			if len(args) > 1 {
				registryURL = args[1]
			} else if registryURL, err = registryPrompt(command, input, "Registry URL: "); err != nil {
				return err
			}

			scope, err = normalizeNpmScope(scope)
			if err != nil {
				return err
			}

			registryURL, err = normalizeRegistryURL(registryURL)
			if err != nil {
				return err
			}

			credentials, err := options.credentials(command, input)
			if err != nil {
				return err
			}

			if err := saveRegistryCredentials(project, user, registryURL, credentials); err != nil {
				return err
			}

			if err := project.write(map[string]string{scope + ":registry": registryURL}, nil, false); err != nil {
				return err
			}

			fmt.Fprintf(command.OutOrStdout(), "Registry mapping for %s saved to %s.\n", scope, project.path)
			if len(credentials) > 0 {
				fmt.Fprintf(command.OutOrStdout(), "Credentials saved to %s.\n", user.path)
			}

			return nil
		},
	}

	options.addFlags(command)

	return command
}

func getRegistryLoginCommand() *cobra.Command {
	options := &registryAuthOptions{}
	command := &cobra.Command{
		Use:   "login [scope]",
		Short: "Save credentials for a configured registry in your user .npmrc",
		Example: `  anemos package registry login
  anemos package registry login @customer
  anemos package registry login @customer --token-env CUSTOMER_NPM_TOKEN`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			project, user, err := readRegistryConfigs()
			if err != nil {
				return err
			}

			input := bufio.NewReader(command.InOrStdin())

			registry, err := selectPackageRegistry(command, input, configuredPackageRegistries(project, user), args)
			if err != nil {
				return err
			}

			registryURL, err := normalizeRegistryURL(expandNpmrcEnvironment(registry.url))
			if err != nil {
				return fmt.Errorf("invalid registry URL for %s: %w", registry.scope, err)
			}

			credentials, err := options.credentials(command, input)
			if err != nil {
				return err
			}

			if len(credentials) == 0 {
				return fmt.Errorf("no credentials supplied; nothing was changed")
			}

			if err := saveRegistryCredentials(project, user, registryURL, credentials); err != nil {
				return err
			}

			fmt.Fprintf(command.OutOrStdout(), "Credentials for %s saved to %s.\n", registry.scope, user.path)
			return nil
		},
	}

	options.addFlags(command)

	return command
}

func getRegistryListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List scoped registries without displaying credentials",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, args []string) error {
			project, user, err := readRegistryConfigs()
			if err != nil {
				return err
			}

			registries := configuredPackageRegistries(project, user)
			if len(registries) == 0 {
				fmt.Fprintln(command.OutOrStdout(), "No scoped registries configured. Use 'anemos package registry add' to add one.")
				return nil
			}

			output := tabwriter.NewWriter(command.OutOrStdout(), 0, 4, 2, ' ', 0)
			fmt.Fprintln(output, "SCOPE\tREGISTRY\tLOCATION")

			for _, registry := range registries {
				fmt.Fprintf(output, "%s\t%s\t%s\n", registry.scope, displayRegistryURL(registry.url), registry.location)
			}

			return output.Flush()
		},
	}
}

func getRegistryRemoveCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "remove [scope]",
		Short: "Remove a project registry mapping, keeping user credentials",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			project, user, err := readRegistryConfigs()
			if err != nil {
				return err
			}

			var registries []packageRegistry
			for _, registry := range configuredPackageRegistries(project, user) {
				if registry.location == "project" {
					registries = append(registries, registry)
				}
			}

			registry, err := selectPackageRegistry(command, bufio.NewReader(command.InOrStdin()), registries, args)
			if err != nil {
				return err
			}

			if err := project.write(nil, []string{registry.scope + ":registry"}, false); err != nil {
				return err
			}

			fmt.Fprintf(command.OutOrStdout(), "Registry mapping for %s removed from %s. User credentials were kept.\n", registry.scope, project.path)
			return nil
		},
	}
}

func registryPrompt(command *cobra.Command, input *bufio.Reader, label string) (string, error) {
	fmt.Fprint(command.ErrOrStderr(), label)

	value, err := input.ReadString('\n')
	if err != nil && !(err == io.EOF && len(value) > 0) {
		return "", fmt.Errorf("cannot read input; supply command arguments for non-interactive use")
	}

	return strings.TrimSpace(value), nil
}

func registrySecret(command *cobra.Command, label string) (string, error) {
	file, ok := command.InOrStdin().(*os.File)
	if !ok || !term.IsTerminal(int(file.Fd())) {
		return "", fmt.Errorf("a terminal is required for hidden credential input; use --token-env, --token-stdin, or --auth-type none")
	}

	fmt.Fprint(command.ErrOrStderr(), label)
	value, err := term.ReadPassword(int(file.Fd()))
	fmt.Fprintln(command.ErrOrStderr())

	if err != nil {
		return "", fmt.Errorf("cannot read credential: %w", err)
	}

	return string(value), nil
}

func (options *registryAuthOptions) credentials(command *cobra.Command, input *bufio.Reader) (map[string]string, error) {
	authType := options.authType
	if !command.Flags().Changed("auth-type") && options.tokenEnv == "" && !options.tokenStdin {
		answer, err := registryPrompt(command, input, "Authentication [token/basic/none] (token): ")
		if err != nil {
			return nil, err
		}

		if answer != "" {
			authType = answer
		}
	}

	if authType != "token" && authType != "basic" && authType != "none" {
		return nil, fmt.Errorf("--auth-type must be token, basic, or none")
	}

	if authType == "none" {
		if options.tokenEnv != "" || options.tokenStdin {
			return nil, fmt.Errorf("--auth-type none cannot be combined with --token-env or --token-stdin")
		}
		return nil, nil
	}

	key := "_authToken"
	if authType == "basic" {
		key = "_auth"
	}

	var value string
	if options.tokenEnv != "" {
		if !npmTokenEnvPattern.MatchString(options.tokenEnv) {
			return nil, fmt.Errorf("--token-env must name an environment variable, such as CUSTOMER_NPM_TOKEN")
		}

		value = "${" + options.tokenEnv + "}"
	} else if options.tokenStdin {
		contents, err := io.ReadAll(io.LimitReader(input, 64*1024+1))
		if err != nil {
			return nil, fmt.Errorf("cannot read credential from standard input")
		}

		if len(contents) > 64*1024 {
			return nil, fmt.Errorf("credential exceeds 64 KiB")
		}

		value = strings.TrimRight(string(contents), "\r\n")
		if value == "" {
			return nil, fmt.Errorf("no credential received on standard input")
		}

		if authType == "basic" {
			decoded, err := base64.StdEncoding.DecodeString(value)
			if err != nil || !strings.Contains(string(decoded), ":") {
				return nil, fmt.Errorf("basic authentication requires base64-encoded username:password on standard input")
			}
		}
	} else if authType == "basic" {
		username, err := registryPrompt(command, input, "Username / Nexus user token name: ")
		if err != nil {
			return nil, err
		}

		if username == "" || strings.ContainsAny(username, ":\r\n") {
			return nil, fmt.Errorf("username must be nonempty and must not contain a colon or newline")
		}

		password, err := registrySecret(command, "Password / Nexus user token passcode: ")
		if err != nil {
			return nil, err
		}

		if password == "" {
			return nil, fmt.Errorf("password must not be empty")
		}

		value = base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
	} else {
		var err error
		value, err = registrySecret(command, "Token (leave empty to skip authentication): ")
		if err != nil {
			return nil, err
		}

		if value == "" {
			return nil, nil
		}
	}

	if strings.ContainsAny(value, "\r\n\x00") || strings.TrimSpace(value) != value {
		return nil, fmt.Errorf("credential must not contain newlines, NUL, or surrounding whitespace")
	}

	if options.tokenEnv == "" && strings.Contains(value, "${") {
		return nil, fmt.Errorf("use --token-env to save an environment-variable reference")
	}

	return map[string]string{key: value}, nil
}

func saveRegistryCredentials(project, user *npmrcFile, registryURL string, credentials map[string]string) error {
	if len(credentials) == 0 {
		return nil
	}

	if sameNpmrcFile(project, user) {
		return fmt.Errorf("user and project .npmrc must be separate files to keep credentials out of the project")
	}

	prefix := registryAuthPrefix(registryURL)
	updates := make(map[string]string)

	for key, value := range credentials {
		updates[prefix+key] = value
	}

	// Clear obsolete authentication methods for this exact registry path.
	var removals []string
	projectValues := project.values()
	for _, key := range []string{"_authToken", "_auth", "username", "_password"} {
		removals = append(removals, prefix+key)

		if _, ok := projectValues[prefix+key]; ok {
			return fmt.Errorf("project .npmrc already defines authentication for this registry; remove that entry before saving user credentials")
		}
	}

	return user.write(updates, removals, true)
}

func selectPackageRegistry(command *cobra.Command, input *bufio.Reader, registries []packageRegistry, args []string) (packageRegistry, error) {
	if len(args) > 0 {
		scope, err := normalizeNpmScope(args[0])
		if err != nil {
			return packageRegistry{}, err
		}

		for _, registry := range registries {
			if registry.scope == scope {
				return registry, nil
			}
		}

		return packageRegistry{}, fmt.Errorf("no registry mapping found for %s; use 'anemos package registry add' to configure one", scope)
	}

	if len(registries) == 0 {
		return packageRegistry{}, fmt.Errorf("no registry mappings found; use 'anemos package registry add' to configure one")
	}

	for i, registry := range registries {
		fmt.Fprintf(command.ErrOrStderr(), "%d. %s (%s)\n", i+1, registry.scope, displayRegistryURL(registry.url))
	}

	answer, err := registryPrompt(command, input, "Select a registry by number or scope: ")
	if err != nil {
		return packageRegistry{}, err
	}

	if index, err := strconv.Atoi(answer); err == nil && index > 0 && index <= len(registries) {
		return registries[index-1], nil
	}

	return selectPackageRegistry(command, input, registries, []string{answer})
}

func displayRegistryURL(value string) string {
	// Never echo credentials embedded in a hand-written registry URL.
	registryURL, err := normalizeRegistryURL(value)
	if err != nil {
		return "(invalid registry URL; check .npmrc)"
	}

	return registryURL
}

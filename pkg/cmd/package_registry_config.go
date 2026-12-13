package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

var npmScopePattern = regexp.MustCompile(`^@[a-z0-9][a-z0-9._-]*$`)
var npmTokenEnvPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
var npmEnvReferencePattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

type npmrcFile struct {
	path    string
	lines   []string
	newline string
	mode    os.FileMode
}

type packageRegistry struct {
	scope    string
	url      string
	location string
}

// Keep unrelated configuration and comments intact when editing npmrc files.
func readNpmrc(path string) (*npmrcFile, error) {
	file := &npmrcFile{path: path, newline: "\n", mode: 0644}

	resolved, err := filepath.EvalSymlinks(path)
	if err == nil {
		file.path = resolved
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	contents, err := os.ReadFile(file.path)
	if os.IsNotExist(err) {
		return file, nil
	} else if err != nil {
		return nil, fmt.Errorf("cannot read npm configuration %s: %w", path, err)
	}

	info, err := os.Stat(file.path)
	if err != nil {
		return nil, err
	}

	file.mode = info.Mode().Perm()
	text := strings.TrimPrefix(string(contents), "\ufeff")
	if strings.Contains(text, "\r\n") {
		file.newline = "\r\n"
	}

	file.lines = strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")

	return file, nil
}

func npmrcEntry(line string) (string, string, bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
		return "", "", false
	}

	key, value, found := strings.Cut(line, "=")
	if !found {
		return "", "", false
	}

	key = strings.TrimSpace(key)
	value = strings.TrimSpace(value)

	var quote rune
	escaped := false

	for i, char := range value {
		if escaped {
			escaped = false
			continue
		}

		if char == '\\' {
			escaped = true
			continue
		}

		if quote != 0 {
			if char == quote {
				quote = 0
			}
		} else if char == '"' || char == '\'' {
			quote = char
		} else if char == '#' || char == ';' {
			value = strings.TrimSpace(value[:i])
			break
		}
	}

	if unquoted, err := strconv.Unquote(value); err == nil && strings.HasPrefix(value, `"`) {
		value = unquoted
	} else if len(value) >= 2 && value[0] == '\'' && value[len(value)-1] == '\'' {
		value = value[1 : len(value)-1]
	} else {
		value = strings.NewReplacer(`\#`, "#", `\;`, ";", `\\`, `\`).Replace(value)
	}

	return key, value, key != ""
}

func (file *npmrcFile) values() map[string]string {
	values := make(map[string]string)

	for _, line := range file.lines {
		if key, value, ok := npmrcEntry(line); ok {
			values[key] = value
		}
	}

	return values
}

func npmrcValue(value string) string {
	if strings.ContainsAny(value, "#;\\\"' \t") {
		return strconv.Quote(value)
	}

	return value
}

func (file *npmrcFile) write(updates map[string]string, removals []string, private bool) error {
	remove := make(map[string]bool)
	for _, key := range removals {
		remove[key] = true
	}

	seen := make(map[string]bool)
	lines := make([]string, 0, len(file.lines)+len(updates))

	for _, line := range file.lines {
		key, _, ok := npmrcEntry(line)
		if value, changed := updates[key]; ok && changed {
			if !seen[key] {
				lines = append(lines, key+"="+npmrcValue(value))
				seen[key] = true
			}
		} else if !ok || !remove[key] {
			lines = append(lines, line)
		}
	}

	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}

	keys := make([]string, 0, len(updates))
	for key := range updates {
		if !seen[key] {
			keys = append(keys, key)
		}
	}

	sort.Strings(keys)

	for _, key := range keys {
		lines = append(lines, key+"="+npmrcValue(updates[key]))
	}

	contents := strings.Join(lines, file.newline)
	if contents != "" {
		contents += file.newline
	}

	mode := file.mode
	if private {
		mode = 0600
	}

	if err := os.MkdirAll(filepath.Dir(file.path), 0700); err != nil {
		return err
	}

	// Replace the file only after the complete configuration is written.
	temporary, err := os.CreateTemp(filepath.Dir(file.path), ".npmrc-*")
	if err != nil {
		return err
	}

	defer os.Remove(temporary.Name())
	defer temporary.Close()

	if _, err := temporary.WriteString(contents); err != nil {
		return err
	}

	if err := temporary.Chmod(mode); err != nil {
		return err
	}

	if err := temporary.Close(); err != nil {
		return err
	}

	if err := os.Rename(temporary.Name(), file.path); err != nil {
		return fmt.Errorf("cannot save npm configuration %s: %w", file.path, err)
	}

	return nil
}

func projectNpmrcPath() (string, error) {
	directory, err := os.Getwd()
	if err != nil {
		return "", err
	}

	workingDirectory := directory
	var project string

	for {
		contents, err := os.ReadFile(filepath.Join(directory, "package.json"))
		if err == nil {
			var manifest struct {
				Workspaces json.RawMessage `json:"workspaces"`
			}

			if err := json.Unmarshal(contents, &manifest); err != nil {
				return "", fmt.Errorf("cannot read package.json in %s: %w", directory, err)
			}

			if project == "" || len(manifest.Workspaces) > 0 && string(manifest.Workspaces) != "null" {
				project = directory
			}
		} else if !os.IsNotExist(err) {
			return "", err
		}

		if _, err := os.Stat(filepath.Join(directory, ".git")); err == nil {
			break
		}

		parent := filepath.Dir(directory)
		if parent == directory {
			break
		}

		directory = parent
	}

	if project == "" {
		// Registry setup can precede package initialization.
		project = workingDirectory
	}

	return filepath.Join(project, ".npmrc"), nil
}

func userNpmrcPath() (string, error) {
	// Match the embedded Bun 1.2.18, which does not read NPM_CONFIG_USERCONFIG
	// and uses XDG_CONFIG_HOME even when its npmrc file does not exist yet.
	if directory := os.Getenv("XDG_CONFIG_HOME"); directory != "" {
		return filepath.Abs(filepath.Join(directory, ".npmrc"))
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".npmrc"), nil
}

func readRegistryConfigs() (*npmrcFile, *npmrcFile, error) {
	projectPath, err := projectNpmrcPath()
	if err != nil {
		return nil, nil, err
	}

	userPath, err := userNpmrcPath()
	if err != nil {
		return nil, nil, err
	}

	project, err := readNpmrc(projectPath)
	if err != nil {
		return nil, nil, err
	}

	user, err := readNpmrc(userPath)
	if err != nil {
		return nil, nil, err
	}

	return project, user, nil
}

func sameNpmrcFile(first, second *npmrcFile) bool {
	if firstInfo, err := os.Stat(first.path); err == nil {
		if secondInfo, err := os.Stat(second.path); err == nil && os.SameFile(firstInfo, secondInfo) {
			return true
		}
	}

	firstPath, _ := filepath.Abs(first.path)
	secondPath, _ := filepath.Abs(second.path)

	if runtime.GOOS == "windows" {
		return strings.EqualFold(firstPath, secondPath)
	}

	return firstPath == secondPath
}

func configuredPackageRegistries(project, user *npmrcFile) []packageRegistry {
	registries := make(map[string]packageRegistry)
	for _, location := range []struct {
		name string
		file *npmrcFile
	}{{"user", user}, {"project", project}} {
		for key, value := range location.file.values() {
			if scope, ok := strings.CutSuffix(key, ":registry"); ok && npmScopePattern.MatchString(scope) {
				registries[scope] = packageRegistry{scope: scope, url: value, location: location.name}
			}
		}
	}

	result := make([]packageRegistry, 0, len(registries))
	for _, registry := range registries {
		result = append(result, registry)
	}

	sort.Slice(result, func(i, j int) bool { return result[i].scope < result[j].scope })

	return result
}

func normalizeNpmScope(scope string) (string, error) {
	scope = "@" + strings.TrimPrefix(strings.TrimSpace(scope), "@")
	if !npmScopePattern.MatchString(scope) {
		return "", fmt.Errorf("scope must be a lowercase npm scope such as @customer")
	}

	return scope, nil
}

func normalizeRegistryURL(value string) (string, error) {
	registry, err := url.Parse(value)
	if err != nil || registry == nil || (registry.Scheme != "https" && registry.Scheme != "http") || registry.Hostname() == "" || registry.Opaque != "" {
		return "", fmt.Errorf("registry must be an absolute http or https URL")
	}

	if registry.User != nil || registry.RawQuery != "" || registry.ForceQuery || registry.Fragment != "" || strings.ContainsAny(value, "\r\n\t") {
		return "", fmt.Errorf("registry URL must not contain credentials, query parameters, fragments, or control characters")
	}

	registry.Host = strings.ToLower(registry.Host)
	if !strings.HasSuffix(registry.Path, "/") {
		registry.Path += "/"
		if registry.RawPath != "" {
			registry.RawPath += "/"
		}
	}

	return registry.String(), nil
}

func expandNpmrcEnvironment(value string) string {
	return npmEnvReferencePattern.ReplaceAllStringFunc(value, func(reference string) string {
		if replacement, ok := os.LookupEnv(reference[2 : len(reference)-1]); ok {
			return replacement
		}
		return reference
	})
}

func registryAuthPrefix(registryURL string) string {
	return "//" + strings.SplitN(registryURL, "://", 2)[1] + ":"
}

// apply installs in a temporary project, outside Bun's normal config discovery.
// Copy project configuration there while leaving user credentials in user npmrc.
func prepareApplyPackageConfig(directory string) error {
	if err := os.WriteFile(filepath.Join(directory, "package.json"), []byte("{\"private\":true}\n"), 0600); err != nil {
		return err
	}

	path, err := projectNpmrcPath()
	if err != nil {
		return err
	}

	config, err := readNpmrc(path)
	if err != nil {
		return err
	}

	if len(config.lines) == 0 {
		return nil
	}

	updates := make(map[string]string)
	// npm resolves these relative paths beside the original npmrc file.
	for _, key := range []string{"cache", "cafile"} {
		value, ok := config.values()[key]
		if !ok {
			continue
		}
		value = expandNpmrcEnvironment(value)
		if value != "" && value != "false" && !filepath.IsAbs(value) && !strings.HasPrefix(value, "~/") && !strings.HasPrefix(value, `~\`) {
			updates[key] = filepath.Join(filepath.Dir(path), value)
		}
	}

	config.path = filepath.Join(directory, ".npmrc")

	return config.write(updates, nil, true)
}

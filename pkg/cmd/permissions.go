package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ohayocorp/anemos/pkg/js"
)

const defaultPermissionsFileName = "anemos.permissions.json"

// loadDefaultReadPermissions looks beside the original build script, before any
// TypeScript compilation. A missing default file leaves CLI grants unchanged.
func loadDefaultReadPermissions(scriptPath string, cliDirectories []string) ([]string, error) {
	scriptPath, err := js.ResolvePath(scriptPath, true)
	if err != nil {
		return nil, err
	}

	permissionsPath := filepath.Join(filepath.Dir(scriptPath), defaultPermissionsFileName)
	if _, err := os.Stat(permissionsPath); os.IsNotExist(err) {
		return cliDirectories, nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to inspect permissions file %q: %w", permissionsPath, err)
	}

	return loadReadPermissions(permissionsPath, cliDirectories)
}

// loadReadPermissions resolves relative entries against the file's location;
// CLI grants retain their working-directory semantics.
func loadReadPermissions(filePath string, cliDirectories []string) ([]string, error) {
	if strings.TrimSpace(filePath) == "" {
		return nil, fmt.Errorf("--permissions-file path cannot be empty")
	}
	absolutePath, err := filepath.Abs(filePath)
	if err != nil {
		return nil, fmt.Errorf("invalid --permissions-file path %q: %w", filePath, err)
	}

	contents, err := os.ReadFile(absolutePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read permissions file %q: %w", filePath, err)
	}

	var properties map[string]json.RawMessage
	if err := json.Unmarshal(contents, &properties); err != nil {
		return nil, fmt.Errorf("invalid permissions file %q: %w", filePath, err)
	}

	if properties == nil {
		return nil, fmt.Errorf("invalid permissions file %q: expected an object", filePath)
	}

	directories := append([]string(nil), cliDirectories...)
	for name, value := range properties {
		if name != "allowReadDirectories" {
			return nil, fmt.Errorf("invalid permissions file %q: unknown property %q", filePath, name)
		}
		var entries []*string
		if err := json.Unmarshal(value, &entries); err != nil || strings.TrimSpace(string(value)) == "null" {
			return nil, fmt.Errorf("invalid permissions file %q: allowReadDirectories must be an array of non-empty strings", filePath)
		}
		for i, entry := range entries {
			if entry == nil || strings.TrimSpace(*entry) == "" {
				return nil, fmt.Errorf("invalid permissions file %q: allowReadDirectories[%d] must be a non-empty string", filePath, i)
			}
			directory := *entry
			if !filepath.IsAbs(directory) {
				directory = filepath.Join(filepath.Dir(absolutePath), directory)
			}
			directories = append(directories, directory)
		}
	}

	resolved := make([]string, 0, len(directories))
	seen := make(map[string]bool)

	for _, directory := range directories {
		path, err := js.ResolvePath(directory, false)
		if err != nil {
			return nil, fmt.Errorf("invalid read directory %q with permissions file %q: %w", directory, filePath, err)
		}

		info, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf("invalid read directory %q: %w", directory, err)
		}

		if !info.IsDir() {
			return nil, fmt.Errorf("invalid read directory %q: not a directory", directory)
		}

		key := path
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}

		if !seen[key] {
			seen[key] = true
			resolved = append(resolved, path)
		}
	}

	return resolved, nil
}

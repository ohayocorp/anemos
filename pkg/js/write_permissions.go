package js

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// resolveWritePath resolves existing ancestors even when the destination does
// not exist yet. Dangling symlinks are rejected rather than treated as absent.
func resolveWritePath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("path cannot be empty")
	}

	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	current := absolute

	var missing []string
	for {
		_, err := os.Lstat(current)
		if err == nil {
			resolved, err := filepath.EvalSymlinks(current)
			if err != nil {
				return "", err
			}
			for i := len(missing) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, missing[i])
			}
			return resolved, nil
		}
		if !os.IsNotExist(err) {
			return "", err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", err
		}
		missing = append(missing, filepath.Base(current))
		current = parent
	}
}

// DefaultOutputDirectory is always output beside the original main script.
func (jsRuntime *JsRuntime) DefaultOutputDirectory() string {
	return filepath.Join(filepath.Dir(jsRuntime.MainScriptPath), "output")
}

// SetAllowedWriteDirectories grants writes explicitly requested by the caller.
// Missing directories are allowed; their existing ancestors are resolved now.
func (jsRuntime *JsRuntime) SetAllowedWriteDirectories(directories []string) error {
	resolved := make([]string, 0, len(directories))
	for _, directory := range directories {
		if strings.TrimSpace(directory) == "" {
			return fmt.Errorf("--allow-write directory cannot be empty")
		}

		path, err := resolveWritePath(directory)
		if err != nil {
			return fmt.Errorf("invalid --allow-write directory %q: %w", directory, err)
		}

		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return fmt.Errorf("invalid --allow-write directory %q: not a directory", directory)
		} else if err != nil && !os.IsNotExist(err) {
			return err
		}

		resolved = append(resolved, path)
	}

	jsRuntime.allowedWriteDirectories = resolved
	return nil
}

// ProtectWritePath prevents writes to a policy file even under an explicit grant.
func (jsRuntime *JsRuntime) ProtectWritePath(path string) error {
	resolved, err := resolveWritePath(path)
	if err != nil {
		return err
	}

	jsRuntime.protectedWritePaths = append(jsRuntime.protectedWritePaths, resolved)
	return nil
}

// CheckWritablePath checks both lexical and resolved destinations. Builder
// options cannot expand the write boundary, including through existing symlinks.
func (jsRuntime *JsRuntime) CheckWritablePath(path string) error {
	if jsRuntime.MainScriptPath == "" {
		return fmt.Errorf("no main script for write permission check")
	}

	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	if runtime.GOOS == "windows" {
		// Reject alternate streams, device names, and trailing-dot/space aliases.
		local := strings.TrimLeft(strings.TrimPrefix(absolute, filepath.VolumeName(absolute)), `\/`)
		if !filepath.IsLocal(local) {
			return fmt.Errorf("invalid Windows write path %q", path)
		}
		for _, part := range strings.FieldsFunc(local, func(r rune) bool { return r == '\\' || r == '/' }) {
			if part != strings.TrimRight(part, " .") {
				return fmt.Errorf("invalid Windows write path %q", path)
			}
		}
	}

	resolved, err := resolveWritePath(path)
	if err != nil {
		return fmt.Errorf("invalid write path %q: %w", path, err)
	}

	protected := append([]string{jsRuntime.MainScriptPath, filepath.Join(filepath.Dir(jsRuntime.MainScriptPath), "anemos.permissions.json")}, jsRuntime.protectedWritePaths...)
	defaultOutput := jsRuntime.DefaultOutputDirectory()

	for _, file := range append([]string(nil), protected...) {
		canonical, err := resolveWritePath(file)
		if err != nil {
			return fmt.Errorf("invalid protected path %q: %w", file, err)
		}
		protected = append(protected, canonical)
	}

	for _, file := range protected {
		if isPathInsideDirectory(defaultOutput, file) {
			return fmt.Errorf("output directory must not contain the main script or permissions file")
		}
	}

	if info, err := os.Stat(resolved); err == nil && !info.IsDir() {
		for _, file := range protected {
			if protectedInfo, err := os.Stat(file); err == nil && os.SameFile(info, protectedInfo) {
				return fmt.Errorf("write path %s aliases a protected script or permissions file", path)
			}
		}
	}

	for _, target := range []string{absolute, resolved} {
		if strings.EqualFold(filepath.Base(target), "anemos.permissions.json") {
			return fmt.Errorf("cannot write permissions file %s", path)
		}
		for _, file := range protected {
			if isPathInsideDirectory(target, file) {
				return fmt.Errorf("write path %s contains a protected script or permissions file", path)
			}
		}
	}

	roots := append([]string{defaultOutput}, jsRuntime.allowedWriteDirectories...)
	for _, root := range roots {
		if isPathInsideDirectory(root, absolute) && isPathInsideDirectory(root, resolved) {
			return nil
		}
	}

	return fmt.Errorf("write path %s is outside the output directory and allowed write directories; use --allow-write <directory> to allow writing it", path)
}

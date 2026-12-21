package cmd

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Prepare resources before invoking Bun, leaving file selection, lifecycle
// scripts, archive creation, and publishing to the package manager.
func preparePackageResources(args []string, publish bool) error {
	directory, err := os.Getwd()
	if err != nil {
		return err
	}
	workingDirectory := directory
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--help" || arg == "-h" {
			return nil
		}
		if publish && !strings.HasPrefix(arg, "-") && (strings.HasSuffix(arg, ".tgz") || strings.HasSuffix(arg, ".tar.gz")) {
			// Publishing a prebuilt archive does not prepare project files.
			return nil
		}
		if value, ok := strings.CutPrefix(arg, "--cwd="); ok {
			workingDirectory = value
		} else if arg == "--cwd" {
			i++
			if i == len(args) {
				return fmt.Errorf("--cwd requires a directory")
			}
			workingDirectory = args[i]
		}
	}
	if !filepath.IsAbs(workingDirectory) {
		workingDirectory = filepath.Join(directory, workingDirectory)
	}
	info, err := os.Stat(workingDirectory)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("package working directory %s is not a directory", workingDirectory)
	}
	// Walk the real package directory even when --cwd names a symbolic link.
	directory, err = filepath.EvalSymlinks(workingDirectory)
	if err != nil {
		return err
	}
	for {
		if _, err := os.Stat(filepath.Join(directory, "package.json")); err == nil {
			break
		} else if !os.IsNotExist(err) {
			return err
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			// Let Bun report a missing package.json using its normal diagnostics.
			return nil
		}
		directory = parent
	}

	return syncEmbeddedResources(directory)
}

// syncEmbeddedResources refreshes resource folders in an existing dist directory.
func syncEmbeddedResources(directory string) error {
	outputDirectory := filepath.Join(directory, "dist")
	if info, err := os.Lstat(outputDirectory); os.IsNotExist(err) {
		// JavaScript packages use resources in place; they do not need dist.
		return nil
	} else if err != nil {
		return err
	} else if !info.IsDir() {
		return fmt.Errorf("package output %s must be a directory, not a file or symbolic link", outputDirectory)
	}

	sources, err := findEmbeddedResourceDirectories(directory)
	if err != nil {
		return err
	}
	targets, err := findEmbeddedResourceDirectories(outputDirectory)
	if err != nil {
		return err
	}
	// Remove only generated resource folders, so deleted source resources do
	// not survive subsequent packages. WalkDir never follows symbolic links.
	for _, relativePath := range targets {
		if err := os.RemoveAll(filepath.Join(outputDirectory, relativePath)); err != nil {
			return fmt.Errorf("failed to remove old package resources: %w", err)
		}
	}
	for _, relativePath := range sources {
		target := filepath.Join(outputDirectory, relativePath)
		if err := checkResourceTargetParents(outputDirectory, filepath.Dir(relativePath)); err != nil {
			return err
		}
		// A symbolic link at the target itself is removed without following it.
		if err := os.RemoveAll(target); err != nil {
			return fmt.Errorf("failed to replace package resources: %w", err)
		}
		if err := os.CopyFS(target, os.DirFS(filepath.Join(directory, relativePath))); err != nil {
			return fmt.Errorf("failed to copy %s into dist: %w", relativePath, err)
		}
	}
	return nil
}

func findEmbeddedResourceDirectories(directory string) ([]string, error) {
	var directories []string
	err := filepath.WalkDir(directory, func(filePath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() || filePath == directory {
			return nil
		}
		switch entry.Name() {
		case "dist", "node_modules", ".git", ".anemos":
			return filepath.SkipDir
		case "embeddedResources":
			relativePath, err := filepath.Rel(directory, filePath)
			if err != nil {
				return err
			}
			directories = append(directories, relativePath)
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find embeddedResources folders: %w", err)
	}
	return directories, nil
}

func checkResourceTargetParents(outputDirectory, relativeDirectory string) error {
	directory := outputDirectory
	for _, part := range strings.Split(relativeDirectory, string(filepath.Separator)) {
		directory = filepath.Join(directory, part)
		info, err := os.Lstat(directory)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("resource parent %s must be a directory, not a file or symbolic link", directory)
		}
	}
	return nil
}

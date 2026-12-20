package compareoutput

import (
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/hexops/gotextdiff"
	"github.com/hexops/gotextdiff/myers"
	"github.com/hexops/gotextdiff/span"
	"github.com/ohayocorp/anemos/pkg/core"
	"github.com/ohayocorp/anemos/pkg/js"
)

const componentType = "compare-output"

type replacement struct {
	pattern *regexp.Regexp
	value   string
}

type component struct {
	*core.Component
	options      *Options
	outputPath   string
	expectedPath string
	replacements []replacement
}

func NewComponent(options *Options) *core.Component {
	component := &component{
		Component: core.NewComponent(),
		options:   options,
	}

	component.AddAction(core.StepSanitize, component.sanitize)
	component.AddAction(core.NewStep("Compare outputs", 99, 1), component.compare)
	component.SetComponentType(componentType)
	component.SetIdentifier(componentType)

	return component.Component
}

func (component *component) sanitize(context *core.BuildContext) {
	if component.options == nil || component.options.ExpectedPath == "" {
		js.Throw(fmt.Errorf("compareOutput requires expectedPath"))
	}

	component.outputPath = checkedPath(context, context.BuilderOptions.OutputConfiguration.OutputPath)
	component.expectedPath = checkedPath(context, component.options.ExpectedPath)

	if inside(component.outputPath, component.expectedPath) || inside(component.expectedPath, component.outputPath) {
		js.Throw(fmt.Errorf("compareOutput expectedPath and outputPath must not overlap"))
	}

	component.replacements = nil

	for _, option := range component.options.Replacements {
		pattern, err := regexp.Compile(option.Pattern)
		if err != nil {
			js.Throw(fmt.Errorf("invalid compareOutput replacement pattern %q: %w", option.Pattern, err))
		}

		component.replacements = append(component.replacements, replacement{pattern, option.Replacement})
	}
}

func checkedPath(context *core.BuildContext, value string) string {
	absolute, err := filepath.Abs(value)
	if err != nil {
		js.Throw(err)
	}

	core.CheckPathInsideMainScriptDirectory(context.JsRuntime, absolute)

	// Check existing ancestors too: a missing directory can still sit below a symlink.
	for current := absolute; ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err != nil && !os.IsNotExist(err) {
			js.Throw(err)
		}

		if err == nil && info.Mode()&os.ModeSymlink != 0 {
			js.Throw(fmt.Errorf("compareOutput does not follow symlinks: %s", current))
		}

		if filepath.Dir(current) == current {
			break
		}
	}

	return absolute
}

func inside(parent, child string) bool {
	relative, err := filepath.Rel(parent, child)
	return err == nil && filepath.IsLocal(relative)
}

func (component *component) normalize(value string) string {
	for _, replacement := range component.replacements {
		value = replacement.pattern.ReplaceAllString(value, replacement.value)
	}

	return value
}

func readFiles(directory string, normalize func(string) string) (map[string]string, error) {
	files := map[string]string{}

	err := filepath.WalkDir(directory, func(filePath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("compareOutput does not follow symlinks: %s", filePath)
		}

		if entry.IsDir() {
			return nil
		}

		if !entry.Type().IsRegular() {
			return fmt.Errorf("compareOutput requires regular files: %s", filePath)
		}

		relative, err := filepath.Rel(directory, filePath)
		if err != nil {
			return err
		}

		content, err := os.ReadFile(filePath)
		if err != nil {
			return err
		}

		name := filepath.ToSlash(relative)
		text := string(content)

		if normalize != nil {
			name = normalize(name)
			text = normalize(text)
		}

		if name == "." || path.Clean(name) != name || strings.Contains(name, "\\") || !filepath.IsLocal(filepath.FromSlash(name)) {
			return fmt.Errorf("invalid normalized output path: %q", name)
		}

		if _, exists := files[name]; exists {
			return fmt.Errorf("normalized output paths collide: %s", name)
		}

		files[name] = text

		return nil
	})

	return files, err
}

func sortedNames(files map[string]string) []string {
	names := make([]string, 0, len(files))

	for name := range files {
		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

func (component *component) compare(context *core.BuildContext) {
	// Recheck before reading or updating in case earlier build actions changed the paths.
	checkedPath(context, component.outputPath)
	checkedPath(context, component.expectedPath)

	actual, err := readFiles(component.outputPath, component.normalize)
	if err != nil {
		js.Throw(fmt.Errorf("can't read output: %w", err))
	}

	_, err = os.Stat(component.expectedPath)
	missing := os.IsNotExist(err)

	if err != nil && !missing {
		js.Throw(err)
	}

	if missing && !component.options.UpdateExpected {
		js.Throw(fmt.Errorf("expected output directory is missing: %s; set updateExpected explicitly to create it", component.expectedPath))
	}

	expected := map[string]string{}

	if !missing {
		expected, err = readFiles(component.expectedPath, nil)
		if err != nil {
			js.Throw(fmt.Errorf("can't read expected output: %w", err))
		}
	}

	if component.options.UpdateExpected {
		core.CheckWritablePath(context.JsRuntime, component.expectedPath)
		for name := range actual {
			core.CheckWritablePath(context.JsRuntime, filepath.Join(component.expectedPath, filepath.FromSlash(name)))
		}
		for name := range expected {
			core.CheckWritablePath(context.JsRuntime, filepath.Join(component.expectedPath, filepath.FromSlash(name)))
		}
		if err := writeExpected(component.expectedPath, actual, expected); err != nil {
			js.Throw(fmt.Errorf("can't update expected output: %w", err))
		}

		slog.Info("Updated expected output", slog.String("path", component.expectedPath), slog.Int("files", len(actual)))

		return
	}

	all := map[string]string{}

	for name := range actual {
		all[name] = ""
	}

	for name := range expected {
		all[name] = ""
	}

	var differences strings.Builder
	count := 0

	for _, name := range sortedNames(all) {
		want, had := expected[name]
		got, has := actual[name]

		if had && has && want == got {
			continue
		}

		count++

		switch {
		case !had:
			fmt.Fprintf(&differences, "Added: %s\n", name)
		case !has:
			fmt.Fprintf(&differences, "Removed: %s\n", name)
		default:
			fmt.Fprintf(&differences, "Changed: %s\n", name)
		}

		if !utf8.ValidString(want) || !utf8.ValidString(got) || strings.ContainsRune(want+got, 0) {
			differences.WriteString("Binary contents differ\n")

			continue
		}

		edits := myers.ComputeEdits(span.URIFromPath(name), want, got)
		edits = gotextdiff.LineEdits(want, edits)
		unified := gotextdiff.ToUnified("expected/"+name, "output/"+name, want, edits)
		differences.WriteString(fmt.Sprint(unified))
	}

	if count > 0 {
		js.Throw(fmt.Errorf("output differs from expected (%d files):\n%s", count, differences.String()))
	}

	slog.Info("Output matches expected", slog.String("path", component.expectedPath), slog.Int("files", len(actual)))
}

func writeExpected(directory string, actual, expected map[string]string) error {
	// Only remove files that were read and validated from the explicit baseline directory.
	for _, name := range sortedNames(expected) {
		if err := os.Remove(filepath.Join(directory, filepath.FromSlash(name))); err != nil {
			return err
		}
	}

	// Remove empty subdirectories so a former directory can become a file.
	directories := []string{}

	if _, err := os.Stat(directory); err == nil {
		err = filepath.WalkDir(directory, func(filePath string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if entry.IsDir() && filePath != directory {
				directories = append(directories, filePath)
			}

			return nil
		})

		if err != nil {
			return err
		}
	}

	sort.Sort(sort.Reverse(sort.StringSlice(directories)))

	for _, child := range directories {
		if err := os.Remove(child); err != nil {
			return err
		}
	}

	if err := os.MkdirAll(directory, 0755); err != nil {
		return err
	}

	for _, name := range sortedNames(actual) {
		filePath := filepath.Join(directory, filepath.FromSlash(name))

		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			return err
		}

		if err := os.WriteFile(filePath, []byte(actual[name]), 0644); err != nil {
			return err
		}
	}

	return nil
}

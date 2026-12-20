package cmd

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ohayocorp/anemos/pkg/js"
	"github.com/spf13/cobra"
)

func writePermissions(t *testing.T, directory, contents string) string {
	t.Helper()
	path := filepath.Join(directory, "permissions.json")
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPermissionsFileMergesAndResolvesDirectories(t *testing.T) {
	base := t.TempDir()
	config := filepath.Join(base, "config")
	shared := filepath.Join(base, "shared")
	cli := filepath.Join(base, "cli")
	for _, directory := range []string{config, shared, cli} {
		if err := os.Mkdir(directory, 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(base)
	contents, err := json.Marshal(map[string]any{"allowReadDirectories": []string{"../shared", shared, "../cli"}})
	if err != nil {
		t.Fatal(err)
	}
	path := writePermissions(t, config, string(contents))
	got, err := loadReadPermissions(path, []string{"./cli"})
	if err != nil {
		t.Fatal(err)
	}
	resolvedCLI, err := js.ResolvePath(cli, false)
	if err != nil {
		t.Fatal(err)
	}
	resolvedShared, err := js.ResolvePath(shared, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{resolvedCLI, resolvedShared}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	runtime := js.NewJsRuntime()
	runtime.MainScriptPath = filepath.Join(config, "index.js")
	if err := runtime.SetAllowedReadDirectories(got); err != nil {
		t.Fatal(err)
	}
	allowedFile := filepath.Join(shared, "data.txt")
	if err := os.WriteFile(allowedFile, []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := runtime.CheckReadablePath(allowedFile); err != nil {
		t.Fatal(err)
	}
	deniedFile := filepath.Join(base, "private.txt")
	if err := os.WriteFile(deniedFile, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := runtime.CheckReadablePath(deniedFile); err == nil {
		t.Fatal("ungranted sibling should be denied")
	}
}

func TestPermissionsFileValidation(t *testing.T) {
	for _, contents := range []string{
		"", "{", "null", "[]", "{} {}",
		`{"unknown": []}`, `{"AllowReadDirectories": []}`,
		`{"allowReadDirectories": null}`, `{"allowReadDirectories": "path"}`,
		`{"allowReadDirectories": [null]}`, `{"allowReadDirectories": [42]}`,
		`{"allowReadDirectories": [""]}`, `{"allowReadDirectories": ["  "]}`,
		`{"allowReadDirectories": ["missing-directory"]}`,
		`{"allowReadDirectories": ["permissions.json"]}`,
	} {
		t.Run(contents, func(t *testing.T) {
			path := writePermissions(t, t.TempDir(), contents)
			if _, err := loadReadPermissions(path, nil); err == nil {
				t.Fatal("expected error")
			}
		})
	}
	for _, contents := range []string{`{}`, `{"allowReadDirectories": []}`} {
		path := writePermissions(t, t.TempDir(), contents)
		if got, err := loadReadPermissions(path, nil); err != nil || len(got) != 0 {
			t.Fatalf("got %v, %v", got, err)
		}
	}
	for _, path := range []string{"", filepath.Join(t.TempDir(), "missing.json")} {
		if _, err := loadReadPermissions(path, nil); err == nil {
			t.Fatal("expected error")
		}
	}
}

func TestPermissionsFileCLI(t *testing.T) {
	for _, selected := range []bool{false, true} {
		t.Run(map[bool]string{false: "not selected", true: "selected"}[selected], func(t *testing.T) {
			base := t.TempDir()
			t.Chdir(base)
			writePermissions(t, base, `{"unknown": []}`)
			ran := false
			root := &cobra.Command{Use: "anemos"}
			root.SetOut(io.Discard)
			root.SetErr(io.Discard)
			root.AddCommand(&cobra.Command{Use: "probe", Run: func(cmd *cobra.Command, args []string) { ran = true }})
			args := []string{"probe"}
			if selected {
				args = append(args, "--permissions-file", "permissions.json")
			}
			root.SetArgs(args)
			err := Run(&AnemosProgram{RootCommand: root})
			if selected {
				if err == nil || !strings.Contains(err.Error(), "unknown property") || ran {
					t.Fatalf("invalid permissions must stop command: ran=%v, err=%v", ran, err)
				}
			} else if err != nil || !ran {
				t.Fatalf("unselected file must be ignored: ran=%v, err=%v", ran, err)
			}
		})
	}
}

func TestPermissionsFileCLICombinesGrants(t *testing.T) {
	base := t.TempDir()
	t.Chdir(base)
	for _, directory := range []string{"config", "shared", "cli", "default"} {
		if err := os.Mkdir(directory, 0700); err != nil {
			t.Fatal(err)
		}
	}
	writePermissions(t, "config", `{"allowReadDirectories": ["../shared", "../cli"]}`)
	root := &cobra.Command{Use: "anemos"}
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	program := &AnemosProgram{RootCommand: root, AllowedReadDirectories: []string{"./default"}}
	ran := false
	root.AddCommand(&cobra.Command{Use: "probe", RunE: func(cmd *cobra.Command, args []string) error {
		ran = true
		var want []string
		for _, directory := range []string{"default", "cli", "shared"} {
			resolved, err := js.ResolvePath(directory, false)
			if err != nil {
				return err
			}
			want = append(want, resolved)
		}
		if !reflect.DeepEqual(program.AllowedReadDirectories, want) {
			t.Fatalf("got %v, want %v", program.AllowedReadDirectories, want)
		}
		return nil
	}})
	root.SetArgs([]string{"--permissions-file", "config/permissions.json", "probe", "--allow-read", "./default", "--allow-read", "./cli"})
	if err := Run(program); err != nil {
		t.Fatal(err)
	}
	if !ran {
		t.Fatal("command did not run")
	}
}

func TestBuildDefaultPermissionsFile(t *testing.T) {
	for _, test := range []struct {
		name      string
		script    string
		contents  string
		override  string
		wantError string
		wantGrant bool
	}{
		{name: "missing default", script: "index.js"},
		{name: "automatic JS", script: "index.js", contents: `{"allowReadDirectories": ["../shared"]}`, wantGrant: true},
		{name: "invalid default", script: "index.js", contents: `{"unknown": []}`, wantError: "unknown property"},
		{name: "invalid TS default before compilation", script: "index.ts", contents: `{"unknown": []}`, wantError: "unknown property"},
		{name: "invalid directory", script: "index.js", contents: `{"allowReadDirectories": ["missing"]}`, wantError: "invalid read directory"},
		{name: "explicit overrides invalid default", script: "index.js", contents: `{"unknown": []}`, override: "custom.json", wantGrant: true},
		{name: "missing explicit does not fall back", script: "index.js", contents: `{}`, override: "missing.json", wantError: "failed to read permissions file"},
	} {
		t.Run(test.name, func(t *testing.T) {
			base := t.TempDir()
			t.Chdir(base)
			for _, directory := range []string{"project", "shared", "cli"} {
				if err := os.Mkdir(directory, 0700); err != nil {
					t.Fatal(err)
				}
			}
			// Working-directory permissions must never be discovered for a nested script.
			if err := os.WriteFile(defaultPermissionsFileName, []byte(`{"unknown": []}`), 0600); err != nil {
				t.Fatal(err)
			}
			if test.contents != "" {
				if err := os.WriteFile(filepath.Join("project", defaultPermissionsFileName), []byte(test.contents), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join("project", test.script), []byte("void 0;"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile("custom.json", []byte(`{"allowReadDirectories": ["./shared"]}`), 0600); err != nil {
				t.Fatal(err)
			}
			root := &cobra.Command{Use: "anemos"}
			root.SetOut(io.Discard)
			root.SetErr(io.Discard)
			args := []string{"build", filepath.Join("project", test.script), "--allow-read", "./cli"}
			if test.override != "" {
				args = append(args, "--permissions-file", test.override)
			}
			root.SetArgs(args)
			program := &AnemosProgram{RootCommand: root}
			err := Run(program)
			if test.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantError) {
					t.Fatalf("got %v, want error containing %q", err, test.wantError)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			expectedCLI, err := js.ResolvePath("cli", false)
			if err != nil {
				t.Fatal(err)
			}
			want := []string{expectedCLI}
			if test.wantGrant {
				expectedShared, err := js.ResolvePath("shared", false)
				if err != nil {
					t.Fatal(err)
				}
				want = append(want, expectedShared)
			} else {
				// Without a file, existing CLI path semantics remain unchanged.
				want = []string{"./cli"}
			}
			if !reflect.DeepEqual(program.AllowedReadDirectories, want) {
				t.Fatalf("got %v, want %v", program.AllowedReadDirectories, want)
			}
		})
	}
}

func TestDefaultPermissionsUsesOriginalTypeScriptDirectory(t *testing.T) {
	base := t.TempDir()
	t.Chdir(base)
	for _, directory := range []string{"project", "project/dist", "shared"} {
		if err := os.Mkdir(directory, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join("project", defaultPermissionsFileName), []byte(`{"allowReadDirectories": ["../shared"]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("project", "dist", defaultPermissionsFileName), []byte(`{"unknown": []}`), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := loadDefaultReadPermissions(filepath.Join("project", "index.ts"), nil)
	if err != nil {
		t.Fatal(err)
	}
	want, err := js.ResolvePath("shared", false)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{want}) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

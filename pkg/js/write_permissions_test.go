package js

import (
	"os"
	"path/filepath"
	goruntime "runtime"
	"testing"
)

func writeTestRuntime(t *testing.T) (*JsRuntime, string) {
	t.Helper()
	base := t.TempDir()
	main := filepath.Join(base, "index.js")
	if err := os.WriteFile(main, []byte("void 0;"), 0600); err != nil {
		t.Fatal(err)
	}
	main, err := ResolvePath(main, false)
	if err != nil {
		t.Fatal(err)
	}
	runtime := NewJsRuntime()
	runtime.MainScriptPath = main
	return runtime, filepath.Dir(main)
}

func TestWriteBoundary(t *testing.T) {
	runtime, base := writeTestRuntime(t)
	for _, test := range []struct {
		path    string
		allowed bool
	}{
		{"output/result.yaml", true},
		{"output/new/nested/result.yaml", true},
		{"output", true},
		{"index.js", false},
		{"anemos.permissions.json", false},
		{"output/anemos.permissions.json", false},
		{"source.js", false},
		{"output-sibling/file", false},
		{"output/../source.js", false},
		{".", false},
	} {
		t.Run(test.path, func(t *testing.T) {
			err := runtime.CheckWritablePath(filepath.Join(base, filepath.FromSlash(test.path)))
			if (err == nil) != test.allowed {
				t.Fatalf("allowed=%v, err=%v", test.allowed, err)
			}
		})
	}
	// Read grants do not grant writes.
	if err := runtime.SetAllowedReadDirectories([]string{base}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.CheckWritablePath(filepath.Join(base, "source.js")); err == nil {
		t.Fatal("read grant allowed write")
	}
	// Even a broad explicit write grant cannot overwrite the build or policy file.
	if err := runtime.SetAllowedWriteDirectories([]string{base}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"index.js", "anemos.permissions.json"} {
		if err := runtime.CheckWritablePath(filepath.Join(base, name)); err == nil {
			t.Fatalf("protected %s became writable", name)
		}
	}
	if err := runtime.CheckWritablePath(filepath.Join(base, "source.js")); err != nil {
		t.Fatal(err)
	}
	custom := filepath.Join(base, "custom-policy.json")
	if err := runtime.ProtectWritePath(custom); err != nil {
		t.Fatal(err)
	}
	if err := runtime.CheckWritablePath(custom); err == nil {
		t.Fatal("explicit policy became writable")
	}
}

func TestWriteSymlinkBoundaries(t *testing.T) {
	for _, rootLink := range []bool{false, true} {
		t.Run(map[bool]string{false: "nested symlink", true: "output symlink"}[rootLink], func(t *testing.T) {
			runtime, base := writeTestRuntime(t)
			outside := t.TempDir()
			link := filepath.Join(base, "output")
			if !rootLink {
				if err := os.Mkdir(link, 0700); err != nil {
					t.Fatal(err)
				}
				link = filepath.Join(link, "link")
			}
			if err := os.Symlink(outside, link); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			for _, suffix := range []string{"new.txt", "new/nested/file.txt"} {
				if err := runtime.CheckWritablePath(filepath.Join(link, filepath.FromSlash(suffix))); err == nil {
					t.Fatalf("symlink escape allowed: %s", suffix)
				}
			}
		})
	}
}

func TestWriteDanglingSymlink(t *testing.T) {
	runtime, base := writeTestRuntime(t)
	output := filepath.Join(base, "output")
	if err := os.Mkdir(output, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(output, "link")
	if err := os.Symlink(filepath.Join(base, "missing"), link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := runtime.CheckWritablePath(filepath.Join(link, "new.txt")); err == nil {
		t.Fatal("dangling symlink allowed")
	}
}

func TestOutputDirectoryIgnoresEnvironment(t *testing.T) {
	initial, base := writeTestRuntime(t)
	for _, value := range []string{"generated", ".", base} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("ANEMOS_OUTPUT_PATH", value)
			runtime := NewJsRuntime()
			runtime.MainScriptPath = initial.MainScriptPath
			if err := runtime.CheckWritablePath(filepath.Join(base, "output", "file")); err != nil {
				t.Fatal(err)
			}
			for _, target := range []string{"generated/file", "source.js"} {
				if err := runtime.CheckWritablePath(filepath.Join(base, filepath.FromSlash(target))); err == nil {
					t.Fatalf("environment expanded writes to %s", target)
				}
			}
		})
	}
}

func TestExplicitWriteDirectoryGrants(t *testing.T) {
	runtime, _ := writeTestRuntime(t)
	external := filepath.Join(t.TempDir(), "not-created", "nested")
	if err := runtime.SetAllowedWriteDirectories([]string{external}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.CheckWritablePath(filepath.Join(external, "file")); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{"", "  ", runtime.MainScriptPath} {
		if err := runtime.SetAllowedWriteDirectories([]string{invalid}); err == nil {
			t.Fatalf("invalid grant accepted: %q", invalid)
		}
	}
}

func TestProtectedFileAliases(t *testing.T) {
	runtime, base := writeTestRuntime(t)
	output := filepath.Join(base, "output")
	if err := os.Mkdir(output, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(output, "alias.js")
	if err := os.Link(runtime.MainScriptPath, link); err != nil {
		t.Skipf("hard links unavailable: %v", err)
	}
	if err := runtime.CheckWritablePath(link); err == nil {
		t.Fatal("hard link to build file allowed")
	}
	if goruntime.GOOS == "windows" {
		if err := runtime.SetAllowedWriteDirectories([]string{base}); err != nil {
			t.Fatal(err)
		}
		for _, alias := range []string{"index.js.", "index.js ", "index.js::$DATA", "output/NUL"} {
			if err := runtime.CheckWritablePath(filepath.Join(base, alias)); err == nil {
				t.Fatalf("Windows alias allowed: %s", alias)
			}
		}
	}
}

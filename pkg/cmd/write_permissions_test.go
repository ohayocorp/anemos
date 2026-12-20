package cmd

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestBuildWritePermissions(t *testing.T) {
	for _, test := range []struct {
		name      string
		script    string
		grants    []string
		policy    bool
		wantError string
		wantFile  string
	}{
		{name: "dependency policy write denied", script: `require("./dependency.js");`, wantError: "permissions file"},
		{name: "additional file traversal denied", script: `const b = new a.Builder(); b.addAdditionalFile(new a.AdditionalFile("../../source.js", "bad")); b.build();`, wantError: "outside the output directory"},
		{name: "report traversal denied", script: `const b = new a.Builder(); b.onGenerateResources(c => c.addReport(new a.Report(new a.ReportMetadata("../../source.md"), "bad"))); b.build();`, wantError: "outside the output directory"},
		{name: "report normal output", script: `const b = new a.Builder(); b.onGenerateResources(c => c.addReport(new a.Report(new a.ReportMetadata("nested/report"), "ok"))); b.build();`, wantFile: "output/reports/nested/report.md"},
		{name: "additional file normal output", script: `const b = new a.Builder(); b.addAdditionalFile(new a.AdditionalFile("nested/result.txt", "ok")); b.build();`, wantFile: "output/manifests/nested/result.txt"},
		{name: "text output", script: `a.file.writeAllText(dir + "/output/result.txt", "ok");`, wantFile: "output/result.txt"},
		{name: "bytes output", script: `a.file.writeAllBytes(dir + "/output/result.bin", [1, 2, 3]);`, wantFile: "output/result.bin"},
		{name: "project source denied", script: `a.file.writeAllText(dir + "/source.js", "bad");`, wantError: "outside the output directory"},
		{name: "policy creation denied", script: `a.file.writeAllText(dir + "/anemos.permissions.json", "{}");`, wantError: "permissions file"},
		{name: "policy overwrite denied", script: `a.file.writeAllText(dir + "/anemos.permissions.json", "{}");`, policy: true, wantError: "permissions file"},
		{name: "build file denied with grant", script: `a.file.writeAllBytes(dir + "/index.js", [1]);`, grants: []string{"."}, wantError: "protected script"},
		{name: "custom policy denied with grant", script: `a.file.writeAllText(dir + "/custom.json", "{}");`, policy: true, grants: []string{"."}, wantError: "permissions file"},
		{name: "explicit grant", script: `a.file.writeAllText(dir + "/extra/result.txt", "ok");`, grants: []string{"extra"}, wantFile: "extra/result.txt"},
		{name: "builder cannot grant project writes", script: `const b = new a.Builder(); b.options.outputConfiguration.outputPath = dir; b.build();`, wantError: "protected script"},
		{name: "builder normal output", script: `const b = new a.Builder(); b.build();`, wantFile: "output/manifests"},
		{name: "JS environment cannot expand writes", script: `process.env.ANEMOS_OUTPUT_PATH = dir; const b = new a.Builder(); b.build(); a.file.writeAllText(dir + "/source.js", "bad");`, wantError: "outside the output directory"},
		{name: "snapshot update requires grant", script: `const b = new a.Builder(); b.compareOutput({expectedPath: dir + "/expected", updateExpected: true}); b.build();`, wantError: "outside the output directory"},
		{name: "snapshot explicit grant", script: `const b = new a.Builder(); b.compareOutput({expectedPath: dir + "/expected", updateExpected: true}); b.build();`, grants: []string{"expected"}, wantFile: "expected"},
	} {
		t.Run(test.name, func(t *testing.T) {
			base := t.TempDir()
			t.Chdir(base)
			for _, directory := range []string{"output", "extra"} {
				if err := os.Mkdir(directory, 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile("dependency.js", []byte(`const a = require("@ohayocorp/anemos"); a.file.writeAllText(a.file.mainScriptDirectory() + "/anemos.permissions.json", "{}");`), 0600); err != nil {
				t.Fatal(err)
			}
			script := `const a = require("@ohayocorp/anemos"); const dir = a.file.mainScriptDirectory(); ` + test.script
			if err := os.WriteFile("index.js", []byte(script), 0600); err != nil {
				t.Fatal(err)
			}
			if test.policy {
				for _, policy := range []string{"anemos.permissions.json", "custom.json"} {
					if err := os.WriteFile(policy, []byte(`{}`), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			root := &cobra.Command{Use: "anemos"}
			root.SetOut(io.Discard)
			root.SetErr(io.Discard)
			args := []string{"build", "index.js"}
			for _, grant := range test.grants {
				args = append(args, "--allow-write", grant)
			}
			if test.policy {
				args = append(args, "--permissions-file", "custom.json")
			}
			root.SetArgs(args)
			err := Run(&AnemosProgram{RootCommand: root})
			if test.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantError) {
					t.Fatalf("got %v, want error containing %q", err, test.wantError)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if test.wantFile != "" {
				if _, err := os.Stat(filepath.Join(base, filepath.FromSlash(test.wantFile))); err != nil {
					t.Fatal(err)
				}
			}
			if got, err := os.ReadFile("index.js"); err != nil || string(got) != script {
				t.Fatalf("build file changed: %v", err)
			}
			if _, err := os.Stat("source.md"); !os.IsNotExist(err) {
				t.Fatal("report write escaped boundary")
			}
			if _, err := os.Stat("source.js"); !os.IsNotExist(err) {
				t.Fatal("source write escaped boundary")
			}
			if test.policy {
				if got, err := os.ReadFile("custom.json"); err != nil || string(got) != "{}" {
					t.Fatalf("policy changed: %v", err)
				}
			}
		})
	}
}

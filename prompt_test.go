package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditPromptSubprocess(t *testing.T) {
	if os.Getenv("ALIAS_MANAGER_TEST_EDIT") == "1" {
		os.Args = []string{"alias_manager", "edit", "ll"}
		main()
		os.Exit(0)
	}

	for _, tc := range []struct{ name, input, want string }{
		{"unterminated final line", "ls -lh", "ls -lh"},
		{"newline", "ls -lh\n", "ls -lh"},
		{"empty input", "", "ls -l"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			dir := filepath.Join(home, ".alias_manager")
			if err := os.Mkdir(dir, 0755); err != nil {
				t.Fatal(err)
			}
			for name, contents := range map[string]string{
				"config.json":  `{"shell":"bash"}`,
				"aliases.json": `{"ll":"ls -l"}`,
			} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0644); err != nil {
					t.Fatal(err)
				}
			}
			executable, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(executable, "-test.run=^TestEditPromptSubprocess$")
			cmd.Env = append(os.Environ(), "HOME="+home, "USERPROFILE="+home, "ALIAS_MANAGER_TEST_EDIT=1")
			cmd.Stdin = strings.NewReader(tc.input)
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("edit: %v\n%s", err, output)
			}
			data, err := os.ReadFile(filepath.Join(dir, "aliases.json"))
			if err != nil {
				t.Fatal(err)
			}
			var aliases map[string]string
			if err := json.Unmarshal(data, &aliases); err != nil {
				t.Fatal(err)
			}
			if aliases["ll"] != tc.want {
				t.Fatalf("alias ll = %q, want %q", aliases["ll"], tc.want)
			}
		})
	}
}

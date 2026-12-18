package terminal

import (
	"strings"
	"testing"
)

func TestCommand(t *testing.T) {
	dir := "/Users/me/my project"
	tests := []struct {
		name     string
		env      Env
		wantArgs []string
		lastArg  string
	}{
		{"iTerm", Env{GOOS: "darwin", TermProgram: "iTerm.app"}, []string{"osascript", "-e"}, dir},
		{"Terminal.app", Env{GOOS: "darwin", TermProgram: "Apple_Terminal"}, []string{"osascript", "-e"}, dir},
		{"Ghostty macOS", Env{GOOS: "darwin", TermProgram: "ghostty"}, []string{"open", "-a", "Ghostty"}, dir},
		{"WezTerm", Env{GOOS: "darwin", TermProgram: "WezTerm"}, []string{"wezterm", "cli", "spawn", "--cwd"}, dir},
		{"kitty", Env{GOOS: "linux", KittyWindow: "1"}, []string{"kitty", "@", "launch", "--type=tab", "--cwd"}, dir},
		{"Windows Terminal", Env{GOOS: "windows"}, []string{"wt", "-w", "0", "nt", "-d"}, dir},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd, err := Command(tt.env, dir)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got := strings.Join(cmd.Args[:len(tt.wantArgs)], " ")
			want := strings.Join(tt.wantArgs, " ")
			if got != want {
				t.Errorf("args prefix = %q, want %q", got, want)
			}
			if last := cmd.Args[len(cmd.Args)-1]; last != tt.lastArg {
				t.Errorf("last arg = %q, want %q (directory must be passed as its own argument)", last, tt.lastArg)
			}
		})
	}
}

func TestCommandErrors(t *testing.T) {
	if _, err := Command(Env{GOOS: "darwin", TermProgram: "iTerm.app"}, ""); err == nil {
		t.Error("expected error for empty directory")
	}
	if _, err := Command(Env{GOOS: "darwin", TermProgram: "vscode"}, "/tmp"); err == nil {
		t.Error("expected error for unsupported terminal")
	}
}

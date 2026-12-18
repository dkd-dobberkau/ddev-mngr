// Package terminal opens a new terminal tab in a given directory.
//
// The terminal emulator is detected from the TERM_PROGRAM environment
// variable (set by iTerm2, Terminal.app, Ghostty, WezTerm, …) or, for kitty,
// from KITTY_WINDOW_ID.
package terminal

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

// iTerm2: open a tab in the current window (or a new window if none exists)
// and cd into the directory. The path is passed as argv, never interpolated.
const itermScript = `on run argv
	set targetDir to item 1 of argv
	tell application "iTerm"
		activate
		if (count of windows) = 0 then
			create window with default profile
		else
			tell current window to create tab with default profile
		end if
		tell current session of current window to write text "cd " & quoted form of targetDir
	end tell
end run`

// Terminal.app has no "new tab" verb: send ⌘T via System Events
// (needs Accessibility permission for the calling terminal).
const appleTerminalScript = `on run argv
	set targetDir to item 1 of argv
	tell application "Terminal" to activate
	tell application "System Events" to keystroke "t" using command down
	delay 0.3
	tell application "Terminal" to do script "cd " & quoted form of targetDir in selected tab of front window
end run`

// Env describes the environment used to pick a terminal.
type Env struct {
	GOOS        string
	TermProgram string
	KittyWindow string
}

// CurrentEnv reads the environment of the running process.
func CurrentEnv() Env {
	return Env{
		GOOS:        runtime.GOOS,
		TermProgram: os.Getenv("TERM_PROGRAM"),
		KittyWindow: os.Getenv("KITTY_WINDOW_ID"),
	}
}

// Command builds the command that opens a new tab in dir.
func Command(env Env, dir string) (*exec.Cmd, error) {
	if dir == "" {
		return nil, fmt.Errorf("no directory given")
	}

	if env.KittyWindow != "" {
		return exec.Command("kitty", "@", "launch", "--type=tab", "--cwd", dir), nil
	}

	switch env.TermProgram {
	case "WezTerm":
		return exec.Command("wezterm", "cli", "spawn", "--cwd", dir), nil
	case "ghostty":
		if env.GOOS == "darwin" {
			// Opening a folder with Ghostty uses macos-dock-drop-behavior (default: new tab).
			return exec.Command("open", "-a", "Ghostty", dir), nil
		}
		return exec.Command("ghostty", "--working-directory="+dir), nil
	}

	switch env.GOOS {
	case "darwin":
		switch env.TermProgram {
		case "iTerm.app":
			return exec.Command("osascript", "-e", itermScript, dir), nil
		case "Apple_Terminal":
			return exec.Command("osascript", "-e", appleTerminalScript, dir), nil
		}
		return nil, fmt.Errorf("unsupported terminal %q", env.TermProgram)
	case "linux":
		if path, err := exec.LookPath("gnome-terminal"); err == nil {
			return exec.Command(path, "--tab", "--working-directory="+dir), nil
		}
		if path, err := exec.LookPath("konsole"); err == nil {
			return exec.Command(path, "--new-tab", "--workdir", dir), nil
		}
		return nil, fmt.Errorf("no supported terminal found")
	case "windows":
		return exec.Command("wt", "-w", "0", "nt", "-d", dir), nil
	}

	return nil, fmt.Errorf("unsupported platform: %s", env.GOOS)
}

// OpenTab opens a new terminal tab in dir.
func OpenTab(dir string) error {
	cmd, err := Command(CurrentEnv(), dir)
	if err != nil {
		return fmt.Errorf("cannot open terminal tab: %w", err)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("cannot open terminal tab: %w: %s", err, out)
	}
	return nil
}

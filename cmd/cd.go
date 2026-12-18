package cmd

import (
	"fmt"
	"os"

	"github.com/dkd-dobberkau/ddev-mngr/internal/ddev"
	"github.com/dkd-dobberkau/ddev-mngr/internal/terminal"
	"github.com/spf13/cobra"
)

var cdPrintOnly bool

var cdCmd = &cobra.Command{
	Use:   "cd <project>",
	Short: "Show a project's local directory and open it in a new terminal tab",
	Long: `Show the local directory of a DDEV project and open a new terminal tab there.

Supported terminals: iTerm2, Terminal.app, Ghostty, WezTerm, kitty,
GNOME Terminal, Konsole and Windows Terminal.

Use --print to only print the path, e.g.  cd "$(ddev-mngr cd -p myproject)"`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		project, err := ddev.Find(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Println(project.AppRoot)
		if cdPrintOnly {
			return
		}

		if err := terminal.OpenTab(project.AppRoot); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	cdCmd.Flags().BoolVarP(&cdPrintOnly, "print", "p", false, "only print the directory, do not open a tab")
	rootCmd.AddCommand(cdCmd)
}

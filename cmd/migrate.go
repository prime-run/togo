package cmd

import (
	"fmt"
	"os"

	"github.com/prime-run/togo/model"
	"github.com/spf13/cobra"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Move .togo and todos.json stores to .togo.json",
	Long: `Move legacy task lists to .togo.json.

By default this migrates both stores: the nearest project list found by
walking up from the current directory, and the global list under the user
config directory. Pass --source project or --source global to migrate one
of them.

A legacy project is a directory with a .togo file, optionally beside
todos.json. todos.json on its own is left alone. An empty .togo.json created
by togo init is replaced when the legacy file still has tasks. If the new
file and a legacy file contain different tasks, nothing in that directory
is changed.`,
	Run: func(cmd *cobra.Command, args []string) {
		doProject, doGlobal := true, true
		if cmd.Flags().Changed("source") {
			switch sourceFlag {
			case "project":
				doGlobal = false
			case "global":
				doProject = false
			}
		}

		failed := false
		if doProject {
			cwd, err := os.Getwd()
			if err != nil {
				fmt.Println("project: error determining current directory:", err)
				failed = true
			} else if err := runMigration("project", func() (model.MigrateReport, error) {
				return model.MigrateProject(cwd)
			}); err != nil {
				failed = true
			}
		}
		if doGlobal {
			if err := runMigration("global", model.MigrateGlobal); err != nil {
				failed = true
			}
		}
		if failed {
			os.Exit(1)
		}
	},
}

func runMigration(scope string, migrate func() (model.MigrateReport, error)) error {
	report, err := migrate()
	if err != nil {
		fmt.Printf("%s: %s\n", scope, err)
		return err
	}
	fmt.Println(report.Message)
	return nil
}

func init() {
	rootCmd.AddCommand(migrateCmd)
}

package cmd

import (
	"fmt"
	"strings"

	"github.com/prime-run/togo/model"
	"github.com/prime-run/togo/ui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var TodoFileName = model.TodoFileName
var sourceFlag string = "project"

var rootCmd = &cobra.Command{
	Use:   "togo",
	Short: "A simple todo application",
	Long:  `A simple todo application that lets you manage your tasks from the terminal.`,
	Run: func(cmd *cobra.Command, args []string) {
		todoList := loadTodoListOrExit()

		tableModel := ui.NewTodoTable(todoList)
		tableModel.SetSource(sourceFlag, TodoFileName)
		finalModel, err := tea.NewProgram(tableModel, tea.WithAltScreen()).Run()
		handleErrorAndExit(err, "Error running program:")
		saveTodoTableAfterTUIOrExit(finalModel)
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {

	rootCmd.PersistentFlags().StringVarP(&sourceFlag, "source", "s", "project", "todo source: project or global")

	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		s := strings.ToLower(strings.TrimSpace(sourceFlag))
		switch s {
		case "project", "global":
			sourceFlag = s
			return nil
		default:
			return fmt.Errorf("invalid value for --source: %q (must be 'project' or 'global')", sourceFlag)
		}
	}

	_ = rootCmd.RegisterFlagCompletionFunc("source", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"project", "global"}, cobra.ShellCompDirectiveNoFileComp
	})

}

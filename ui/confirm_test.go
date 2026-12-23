package ui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/prime-run/togo/config"
	"github.com/prime-run/togo/model"
)

func TestDeleteAsksUntilSkipConfirmations(t *testing.T) {
	list := model.NewTodoList()
	list.Add("one")

	asking := NewTodoTable(list)
	asked, _ := asking.Update(keyPress("d"))
	askedModel := asked.(TodoTableModel)
	if askedModel.mode != ModeDeleteConfirm {
		t.Fatalf("mode = %v, want delete confirm", askedModel.mode)
	}
	if len(askedModel.todoList.Todos) != 1 {
		t.Fatal("task was deleted before confirmation")
	}

	skipping := NewTodoTable(list)
	skipping.SetSkipConfirmations(nil, true)
	skipped, _ := skipping.Update(keyPress("d"))
	skippedModel := skipped.(TodoTableModel)
	if skippedModel.mode != ModeNormal {
		t.Fatalf("mode = %v, want normal", skippedModel.mode)
	}
	if len(skippedModel.todoList.Todos) != 0 {
		t.Fatal("task was not deleted")
	}
}

func TestArchiveAsksUntilSkipConfirmations(t *testing.T) {
	list := model.NewTodoList()
	list.Add("one")

	asking := NewTodoTable(list)
	asked, _ := asking.Update(keyPress("n"))
	askedModel := asked.(TodoTableModel)
	if askedModel.mode != ModeArchiveConfirm {
		t.Fatalf("mode = %v, want archive confirm", askedModel.mode)
	}
	if askedModel.todoList.Todos[0].Archived {
		t.Fatal("task was archived before confirmation")
	}

	confirmed, _ := askedModel.Update(keyPress("y"))
	confirmedModel := confirmed.(TodoTableModel)
	if !confirmedModel.todoList.Todos[0].Archived {
		t.Fatal("confirming did not archive the task")
	}

	skipping := NewTodoTable(model.NewTodoList())
	skipping.todoList.Add("two")
	skipping.updateRows()
	skipping.SetSkipConfirmations(nil, true)
	skipped, _ := skipping.Update(keyPress("n"))
	skippedModel := skipped.(TodoTableModel)
	if skippedModel.mode != ModeNormal {
		t.Fatalf("mode = %v, want normal", skippedModel.mode)
	}
	if !skippedModel.todoList.Todos[0].Archived {
		t.Fatal("task was not archived")
	}
}

func TestToggleConfirmationsPersists(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}

	list := model.NewTodoList()
	list.Add("one")
	m := NewTodoTable(list)
	m.SetSkipConfirmations(cfg, false)

	updated, _ := m.Update(keyPress("c"))
	next := updated.(TodoTableModel)
	if !next.skipConfirmations {
		t.Fatal("confirmations were not skipped")
	}
	if next.statusMessage != "Confirmations are now off" {
		t.Fatalf("status = %q", next.statusMessage)
	}

	loaded, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.SkipConfirmations {
		t.Fatal("toggle was not saved")
	}
	if _, err := os.Stat(filepath.Join(home, ".togo", "config.json")); err != nil {
		t.Fatal(err)
	}
}

func keyPress(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

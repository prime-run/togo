package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeNextID(t *testing.T) {
	tests := []struct {
		name     string
		ids      []int
		nextID   int
		expected int
	}{
		{"stale counter", []int{1, 50}, 2, 51},
		{"counter already free", []int{1, 50}, 51, 51},
		{"counter past every id", []int{1, 50}, 90, 90},
		{"empty list", nil, 1, 1},
		{"zero counter", []int{3}, 0, 4},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tl := NewTodoList()
			for _, id := range tc.ids {
				tl.Todos = append(tl.Todos, Todo{ID: id})
			}
			tl.NextID = tc.nextID

			tl.normalizeNextID()

			if tl.NextID != tc.expected {
				t.Fatalf("NextID = %d, want %d", tl.NextID, tc.expected)
			}
		})
	}
}

func TestAddSkipsExistingIDs(t *testing.T) {
	tl := NewTodoList()
	tl.Todos = []Todo{{ID: 1, Title: "one"}, {ID: 50, Title: "fifty"}}
	tl.rebuildIndex()
	tl.NextID = 2

	todo := tl.Add("new")

	if todo.ID != 51 {
		t.Fatalf("Add assigned id %d, want 51", todo.ID)
	}
	if tl.NextID != 52 {
		t.Fatalf("NextID = %d, want 52", tl.NextID)
	}
	if got := len(tl.Todos); got != 3 {
		t.Fatalf("got %d todos, want 3", got)
	}
	if idx, ok := tl.TodoByID[50]; !ok || tl.Todos[idx].Title != "fifty" {
		t.Fatal("TodoByID[50] no longer points at the original task")
	}
}

func TestLoadNormalizesStaleNextID(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	data := `{"todos":[{"id":1,"title":"one"},{"id":103,"title":"done"}]` +
		`,"next_id":103}`
	if err := os.WriteFile(filepath.Join(dir, TodoFileName), []byte(data), 0644); err != nil {
		t.Fatal(err)
	}

	tl, err := LoadTodoListWithSource(TodoFileName, "project")
	if err != nil {
		t.Fatal(err)
	}
	if tl.NextID != 104 {
		t.Fatalf("NextID = %d, want 104", tl.NextID)
	}

	added := tl.Add("new")
	if added.ID != 104 {
		t.Fatalf("Add assigned id %d, want 104", added.ID)
	}
}

func TestTodoFileName(t *testing.T) {
	if TodoFileName != ".togo.json" {
		t.Fatalf("TodoFileName = %q, want .togo.json", TodoFileName)
	}
}

func TestProjectStoreWalksUpToNearestFile(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	parentData := `{"todos":[{"id":7,"title":"parent"}],"next_id":8}`
	if err := os.WriteFile(filepath.Join(root, TodoFileName), []byte(parentData), 0644); err != nil {
		t.Fatal(err)
	}
	closerData := `{"todos":[{"id":3,"title":"closer"}],"next_id":4}`
	if err := os.WriteFile(filepath.Join(root, "a", TodoFileName), []byte(closerData), 0644); err != nil {
		t.Fatal(err)
	}

	t.Chdir(sub)
	tl, err := LoadTodoListWithSource(TodoFileName, "project")
	if err != nil {
		t.Fatal(err)
	}
	if len(tl.Todos) != 1 || tl.Todos[0].Title != "closer" {
		t.Fatalf("got %+v, want closer", tl.Todos)
	}
	name, ok := GetProjectRootName()
	if !ok || name != "a" {
		t.Fatalf("project root = %q ok=%v, want a", name, ok)
	}
}

func TestLoadIgnoresLegacyProjectFiles(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "xdg"))

	legacy := `{"todos":[{"id":1,"title":"from-legacy"}],"next_id":2}`
	if err := os.WriteFile(filepath.Join(dir, ".togo"), []byte(legacy), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "todos.json"), []byte(legacy), 0644); err != nil {
		t.Fatal(err)
	}

	tl, err := LoadTodoListWithSource(TodoFileName, "project")
	if err != nil {
		t.Fatal(err)
	}
	if len(tl.Todos) != 0 {
		t.Fatalf("loaded %d legacy todos, want none", len(tl.Todos))
	}
	if _, ok := GetProjectRootName(); ok {
		t.Fatal("legacy .togo marker was treated as a project root")
	}
}

func TestGlobalStoreUsesTogoJSON(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	config := filepath.Join(dir, "xdg")
	t.Setenv("XDG_CONFIG_HOME", config)

	tl := NewTodoList()
	tl.Add("global task")
	if err := tl.SaveWithSource(TodoFileName, "global"); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(config, "togo", TodoFileName)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("global store: %v", err)
	}
	if _, err := os.Stat(filepath.Join(config, "togo", "todos.json")); !os.IsNotExist(err) {
		t.Fatal("global store wrote todos.json")
	}

	loaded, err := LoadTodoListWithSource(TodoFileName, "global")
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Todos) != 1 || loaded.Todos[0].Title != "global task" {
		t.Fatalf("got %+v", loaded.Todos)
	}
}

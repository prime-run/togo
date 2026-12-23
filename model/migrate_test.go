package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	taskOne           = `{"todos":[{"id":1,"title":"one","completed":false,"archived":false,"created_at":"2026-01-02T03:04:05Z"}],"next_id":2}`
	taskTwo           = `{"todos":[{"id":4,"title":"two","completed":true,"archived":false,"created_at":"2026-01-02T03:04:05Z"}],"next_id":5}`
	taskOneHigherNext = `{"todos":[{"id":1,"title":"one","completed":false,"archived":false,"created_at":"2026-01-02T03:04:05Z"}],"next_id":9}`
	emptyStore        = `{"todos":[],"next_id":1}`
)

func TestMigrateProjectTodosAndMarker(t *testing.T) {
	dir := t.TempDir()
	writeMigrateFile(t, filepath.Join(dir, ".togo"), "")
	writeMigrateFile(t, filepath.Join(dir, "todos.json"), taskOne)

	report, err := MigrateProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.Action != "moved" {
		t.Fatalf("action = %q, message %s", report.Action, report.Message)
	}
	assertFile(t, filepath.Join(dir, ".togo.json"), taskOne)
	assertGone(t, filepath.Join(dir, "todos.json"))
	assertGone(t, filepath.Join(dir, ".togo"))
	if !strings.Contains(report.Message, "removed") || !strings.Contains(report.Message, ".togo") {
		t.Fatalf("message = %s", report.Message)
	}
}

func TestMigrateProjectLegacyTogoJSON(t *testing.T) {
	dir := t.TempDir()
	writeMigrateFile(t, filepath.Join(dir, ".togo"), taskOne)

	report, err := MigrateProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.Action != "moved" {
		t.Fatalf("action = %q", report.Action)
	}
	assertFile(t, filepath.Join(dir, ".togo.json"), taskOne)
	assertGone(t, filepath.Join(dir, ".togo"))
}

func TestMigrateProjectFromSubdirectory(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	writeMigrateFile(t, filepath.Join(root, ".togo"), "")
	writeMigrateFile(t, filepath.Join(root, "todos.json"), taskOne)
	writeMigrateFile(t, filepath.Join(root, "a", "todos.json"), taskTwo)

	report, err := MigrateProject(sub)
	if err != nil {
		t.Fatal(err)
	}
	if report.Action != "moved" {
		t.Fatalf("action = %q", report.Action)
	}
	assertFile(t, filepath.Join(root, ".togo.json"), taskOne)
	assertFile(t, filepath.Join(root, "a", "todos.json"), taskTwo)
	assertGone(t, filepath.Join(root, ".togo"))
}

func TestMigrateProjectIgnoresLoneTodosJSON(t *testing.T) {
	dir := t.TempDir()
	writeMigrateFile(t, filepath.Join(dir, "todos.json"), taskOne)

	report, err := MigrateProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.Action != "none" {
		t.Fatalf("action = %q, message %s", report.Action, report.Message)
	}
	assertFile(t, filepath.Join(dir, "todos.json"), taskOne)
	assertGone(t, filepath.Join(dir, ".togo.json"))
}

func TestMigrateProjectConflictLeavesFiles(t *testing.T) {
	dir := t.TempDir()
	writeMigrateFile(t, filepath.Join(dir, ".togo.json"), taskOne)
	writeMigrateFile(t, filepath.Join(dir, "todos.json"), taskTwo)
	writeMigrateFile(t, filepath.Join(dir, ".togo"), "")

	_, err := MigrateProject(dir)
	conflict, ok := err.(*MigrateConflictError)
	if !ok {
		t.Fatalf("err = %v, want conflict", err)
	}
	if len(conflict.Files) != 2 {
		t.Fatalf("files = %v", conflict.Files)
	}
	assertFile(t, filepath.Join(dir, ".togo.json"), taskOne)
	assertFile(t, filepath.Join(dir, "todos.json"), taskTwo)
	assertFile(t, filepath.Join(dir, ".togo"), "")
}

func TestMigrateProjectReplacesEmptyNewFile(t *testing.T) {
	dir := t.TempDir()
	writeMigrateFile(t, filepath.Join(dir, ".togo.json"), emptyStore)
	writeMigrateFile(t, filepath.Join(dir, "todos.json"), taskOne)
	writeMigrateFile(t, filepath.Join(dir, ".togo"), "")

	report, err := MigrateProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.Action != "moved" {
		t.Fatalf("action = %q, message %s", report.Action, report.Message)
	}
	assertFile(t, filepath.Join(dir, ".togo.json"), taskOne)
	assertGone(t, filepath.Join(dir, "todos.json"))
	assertGone(t, filepath.Join(dir, ".togo"))
}

func TestMigrateProjectCleansDuplicate(t *testing.T) {
	dir := t.TempDir()
	writeMigrateFile(t, filepath.Join(dir, ".togo.json"), taskOne)
	writeMigrateFile(t, filepath.Join(dir, "todos.json"), taskOne)
	writeMigrateFile(t, filepath.Join(dir, ".togo"), taskOne)

	report, err := MigrateProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.Action != "cleaned" {
		t.Fatalf("action = %q, message %s", report.Action, report.Message)
	}
	assertFile(t, filepath.Join(dir, ".togo.json"), taskOne)
	assertGone(t, filepath.Join(dir, "todos.json"))
	assertGone(t, filepath.Join(dir, ".togo"))
}

func TestMigrateProjectKeepsHigherNextID(t *testing.T) {
	dir := t.TempDir()
	writeMigrateFile(t, filepath.Join(dir, ".togo.json"), taskOne)
	writeMigrateFile(t, filepath.Join(dir, "todos.json"), taskOneHigherNext)

	report, err := MigrateProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.Action != "moved" {
		t.Fatalf("action = %q, message %s", report.Action, report.Message)
	}
	assertFile(t, filepath.Join(dir, ".togo.json"), taskOneHigherNext)
	assertGone(t, filepath.Join(dir, "todos.json"))
}

func TestMigrateProjectEmptyMarker(t *testing.T) {
	dir := t.TempDir()
	writeMigrateFile(t, filepath.Join(dir, ".togo"), "")

	report, err := MigrateProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.Action != "moved" {
		t.Fatalf("action = %q, message %s", report.Action, report.Message)
	}
	assertFile(t, filepath.Join(dir, ".togo.json"), emptyStore)
	assertGone(t, filepath.Join(dir, ".togo"))

	again, err := MigrateProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	if again.Action != "none" {
		t.Fatalf("second action = %q, message %s", again.Action, again.Message)
	}
}

func TestMigrateProjectLeavesForeignMarker(t *testing.T) {
	dir := t.TempDir()
	writeMigrateFile(t, filepath.Join(dir, ".togo"), "not json")
	writeMigrateFile(t, filepath.Join(dir, "todos.json"), taskOne)

	report, err := MigrateProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.Action != "moved" {
		t.Fatalf("action = %q, message %s", report.Action, report.Message)
	}
	if !strings.Contains(report.Message, "not a task list") {
		t.Fatalf("message = %s", report.Message)
	}
	assertFile(t, filepath.Join(dir, ".togo.json"), taskOne)
	assertFile(t, filepath.Join(dir, ".togo"), "not json")
	assertGone(t, filepath.Join(dir, "todos.json"))
}

func TestMigrateProjectDoesNotOverwriteForeignNewFile(t *testing.T) {
	dir := t.TempDir()
	writeMigrateFile(t, filepath.Join(dir, ".togo.json"), "not a list")
	writeMigrateFile(t, filepath.Join(dir, "todos.json"), taskOne)

	_, err := MigrateProject(dir)
	if _, ok := err.(*MigrateConflictError); !ok {
		t.Fatalf("err = %v, want conflict", err)
	}
	assertFile(t, filepath.Join(dir, ".togo.json"), "not a list")
	assertFile(t, filepath.Join(dir, "todos.json"), taskOne)
}

func TestMigrateGlobal(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	dir := filepath.Join(config, "togo")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	writeMigrateFile(t, filepath.Join(dir, "todos.json"), taskTwo)

	report, err := MigrateGlobal()
	if err != nil {
		t.Fatal(err)
	}
	if report.Action != "moved" {
		t.Fatalf("action = %q, message %s", report.Action, report.Message)
	}
	assertFile(t, filepath.Join(dir, ".togo.json"), taskTwo)
	assertGone(t, filepath.Join(dir, "todos.json"))

	again, err := MigrateGlobal()
	if err != nil {
		t.Fatal(err)
	}
	if again.Action != "none" {
		t.Fatalf("second action = %q", again.Action)
	}
}

func TestMigrateGlobalNothing(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	report, err := MigrateGlobal()
	if err != nil {
		t.Fatal(err)
	}
	if report.Action != "none" {
		t.Fatalf("action = %q", report.Action)
	}
}

func TestMigrateGlobalConflict(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	dir := filepath.Join(config, "togo")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	writeMigrateFile(t, filepath.Join(dir, ".togo.json"), taskOne)
	writeMigrateFile(t, filepath.Join(dir, "todos.json"), taskTwo)

	_, err := MigrateGlobal()
	if _, ok := err.(*MigrateConflictError); !ok {
		t.Fatalf("err = %v, want conflict", err)
	}
	assertFile(t, filepath.Join(dir, ".togo.json"), taskOne)
	assertFile(t, filepath.Join(dir, "todos.json"), taskTwo)
}

func writeMigrateFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Fatalf("%s = %s, want %s", path, data, want)
	}
}

func assertGone(t *testing.T, path string) {
	t.Helper()
	_, err := os.Stat(path)
	if !os.IsNotExist(err) {
		t.Fatalf("%s still exists (err=%v)", path, err)
	}
}

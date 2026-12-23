package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	legacyMarkerName = ".togo"
	legacyTodosName  = "todos.json"
)

// MigrateReport describes what happened to one store.
type MigrateReport struct {
	Scope   string
	Action  string
	Message string
}

// MigrateConflictError means two task lists in the same directory disagree.
// Nothing was changed.
type MigrateConflictError struct {
	Dir   string
	Files []string
}

func (e *MigrateConflictError) Error() string {
	return fmt.Sprintf("conflicting task lists in %s (%s); no files were changed", e.Dir, strings.Join(e.Files, ", "))
}

// MigrateProject moves the nearest legacy project store onto .togo.json.
// The search starts at startDir and walks toward the filesystem root, stopping
// at the first directory that contains .togo.json or a .togo file.
func MigrateProject(startDir string) (MigrateReport, error) {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return MigrateReport{}, err
	}
	found, ok, err := findProjectMigrationDir(dir)
	if err != nil {
		return MigrateReport{}, err
	}
	if !ok {
		return MigrateReport{Scope: "project", Action: "none", Message: "project: nothing to migrate"}, nil
	}
	return migrateDir("project", found, true)
}

// MigrateGlobal moves ~/.config/togo/todos.json (or the XDG config path) to .togo.json.
func MigrateGlobal() (MigrateReport, error) {
	dir, err := getDataDir()
	if err != nil {
		return MigrateReport{}, err
	}
	if st, err := os.Stat(dir); err != nil {
		if os.IsNotExist(err) {
			return MigrateReport{Scope: "global", Action: "none", Message: "global: nothing to migrate"}, nil
		}
		return MigrateReport{}, err
	} else if !st.IsDir() {
		return MigrateReport{}, fmt.Errorf("global config path is not a directory: %s", dir)
	}
	return migrateDir("global", dir, false)
}

func findProjectMigrationDir(start string) (string, bool, error) {
	dir := start
	for {
		newPath := filepath.Join(dir, TodoFileName)
		markerPath := filepath.Join(dir, legacyMarkerName)
		newFile, err := isRegularFile(newPath)
		if err != nil {
			return "", false, err
		}
		marker, err := isRegularFile(markerPath)
		if err != nil {
			return "", false, err
		}
		if newFile || marker {
			return dir, true, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false, nil
		}
		dir = parent
	}
}

type storeFile struct {
	name    string
	path    string
	exists  bool
	data    []byte
	list    TodoList
	parsed  bool
	marker  bool
	blank   bool
	foreign bool
}

func readStoreFile(dir, name string) (storeFile, error) {
	path := filepath.Join(dir, name)
	sf := storeFile{name: name, path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return sf, nil
		}
		return sf, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return sf, err
	}
	if info.IsDir() {
		return sf, fmt.Errorf("%s is a directory", path)
	}
	sf.exists = true
	sf.data = data
	if len(bytes.TrimSpace(data)) == 0 {
		switch name {
		case legacyMarkerName:
			sf.marker = true
		case TodoFileName:
			sf.blank = true
		default:
			sf.foreign = true
		}
		return sf, nil
	}
	list, ok := parseTodoStore(data)
	if !ok {
		sf.foreign = true
		return sf, nil
	}
	sf.parsed = true
	sf.list = list
	return sf, nil
}

func parseTodoStore(data []byte) (TodoList, bool) {
	if len(bytes.TrimSpace(data)) == 0 {
		return TodoList{}, false
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return TodoList{}, false
	}
	if _, ok := raw["todos"]; !ok {
		return TodoList{}, false
	}
	var tl TodoList
	if err := json.Unmarshal(data, &tl); err != nil {
		return TodoList{}, false
	}
	return tl, true
}

func migrateDir(scope, dir string, considerMarker bool) (MigrateReport, error) {
	current, err := readStoreFile(dir, TodoFileName)
	if err != nil {
		return MigrateReport{}, err
	}
	legacy, err := readStoreFile(dir, legacyTodosName)
	if err != nil {
		return MigrateReport{}, err
	}
	var marker storeFile
	if considerMarker {
		marker, err = readStoreFile(dir, legacyMarkerName)
		if err != nil {
			return MigrateReport{}, err
		}
	}

	parsed := parsedStores(current, legacy, marker)
	nonEmpty := nonEmptyGroups(parsed)
	if len(nonEmpty) > 1 {
		return MigrateReport{}, conflictError(dir, nonEmpty)
	}
	if current.foreign {
		if len(nonEmpty) > 0 {
			return MigrateReport{}, conflictError(dir, append([][]storeFile{{{path: current.path}}}, nonEmpty...))
		}
		return MigrateReport{
			Scope:   scope,
			Action:  "kept",
			Message: fmt.Sprintf("%s: left %s in place because it is not a task list", scope, current.path),
		}, nil
	}

	var winner *storeFile
	wrote := false
	if len(nonEmpty) == 1 {
		best := preferStore(nonEmpty[0])
		winner = &best
		wrote = !current.parsed || !sameTasks(current.list.Todos, best.list.Todos) || current.list.NextID < best.list.NextID
	} else if len(parsed) > 0 {
		best := preferStore(parsed)
		winner = &best
		wrote = !current.parsed || !bytes.Equal(current.data, best.data)
	} else if marker.marker && !current.parsed {
		empty, err := json.Marshal(NewTodoList())
		if err != nil {
			return MigrateReport{}, err
		}
		if err := replaceFile(current.path, empty, 0644); err != nil {
			return MigrateReport{}, err
		}
		if err := os.Remove(marker.path); err != nil {
			return MigrateReport{}, err
		}
		message := fmt.Sprintf("%s: moved empty %s marker to %s", scope, marker.path, current.path)
		if legacy.foreign {
			message += fmt.Sprintf("; left %s in place because it is not a task list", legacy.path)
		}
		return MigrateReport{Scope: scope, Action: "moved", Message: message}, nil
	}

	if winner != nil && wrote {
		if err := replaceFile(current.path, winner.data, 0644); err != nil {
			return MigrateReport{}, err
		}
	}

	var removed []string
	remove := func(sf storeFile) error {
		if !sf.exists || sf.path == current.path || sf.foreign {
			return nil
		}
		if !sf.marker && !sf.parsed {
			return nil
		}
		if err := os.Remove(sf.path); err != nil {
			return err
		}
		removed = append(removed, sf.path)
		return nil
	}
	if err := remove(legacy); err != nil {
		return MigrateReport{}, err
	}
	if err := remove(marker); err != nil {
		return MigrateReport{}, err
	}

	var notes []string
	if marker.foreign {
		notes = append(notes, fmt.Sprintf("left %s in place because it is not a task list", marker.path))
	}
	if legacy.foreign {
		notes = append(notes, fmt.Sprintf("left %s in place because it is not a task list", legacy.path))
	}

	var extras []string
	for _, path := range removed {
		if winner != nil && path == winner.path {
			continue
		}
		extras = append(extras, path)
	}

	action := "none"
	message := scope + ": nothing to migrate"
	switch {
	case wrote && winner != nil:
		action = "moved"
		message = fmt.Sprintf("%s: moved %s to %s", scope, winner.path, current.path)
	case len(extras) > 0:
		action = "cleaned"
		message = fmt.Sprintf("%s: already using %s", scope, current.path)
	case len(notes) > 0:
		action = "kept"
		message = scope + ": " + strings.Join(notes, "; ")
		notes = nil
	}
	if len(extras) > 0 && action != "none" {
		message += ", removed " + strings.Join(extras, ", ")
	}
	if len(notes) > 0 {
		message += "; " + strings.Join(notes, "; ")
	}
	return MigrateReport{Scope: scope, Action: action, Message: message}, nil
}

func conflictError(dir string, groups [][]storeFile) error {
	var files []string
	for _, group := range groups {
		if len(group) == 0 || group[0].path == "" {
			continue
		}
		files = append(files, group[0].path)
	}
	return &MigrateConflictError{Dir: dir, Files: files}
}

func parsedStores(files ...storeFile) []storeFile {
	var out []storeFile
	for _, sf := range files {
		if sf.parsed {
			out = append(out, sf)
		}
	}
	return out
}

func nonEmptyGroups(stores []storeFile) [][]storeFile {
	var groups [][]storeFile
	for _, sf := range stores {
		if len(sf.list.Todos) == 0 {
			continue
		}
		placed := false
		for i := range groups {
			if sameTasks(groups[i][0].list.Todos, sf.list.Todos) {
				groups[i] = append(groups[i], sf)
				placed = true
				break
			}
		}
		if !placed {
			groups = append(groups, []storeFile{sf})
		}
	}
	return groups
}

func preferStore(stores []storeFile) storeFile {
	best := stores[0]
	for _, sf := range stores[1:] {
		if sf.list.NextID > best.list.NextID || (sf.list.NextID == best.list.NextID && storeRank(sf.name) < storeRank(best.name)) {
			best = sf
		}
	}
	return best
}

func storeRank(name string) int {
	switch name {
	case TodoFileName:
		return 0
	case legacyTodosName:
		return 1
	default:
		return 2
	}
}

func sameTasks(a, b []Todo) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Title != b[i].Title || a[i].Completed != b[i].Completed || a[i].Archived != b[i].Archived || !a[i].CreatedAt.Equal(b[i].CreatedAt) {
			return false
		}
	}
	return true
}

func replaceFile(path string, data []byte, mode os.FileMode) error {
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, data) {
		return nil
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".togo.json.tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		if remErr := os.Remove(path); remErr != nil {
			return err
		}
		return os.Rename(tmpName, path)
	}
	return nil
}

func isRegularFile(path string) (bool, error) {
	st, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return st.Mode().IsRegular(), nil
}

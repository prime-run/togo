package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/prime-run/togo/model"
)

func (m TodoTableModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if msg, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = msg.Width
		m.height = msg.Height
		m.updateRows()
		return m, nil
	}
	switch m.mode {
	case ModeViewDetail:
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "esc", "q", "enter":
				m.mode = ModeNormal
				return m, nil
			}
		}
		return m, nil
	case ModeDeleteConfirm, ModeArchiveConfirm:
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "y", "Y":
				if m.mode == ModeDeleteConfirm {
					m.deleteSelected()
				} else if m.mode == ModeArchiveConfirm {
					m.toggleArchiveSelected()
				}
				m.persistList()
				m.updateRows()
				m.mode = ModeNormal
				return m, m.forceRelayoutCmd()
			case "n", "N", "esc", "q":
				m.mode = ModeNormal
				return m, nil
			}
		}
		return m, nil
	case ModeAddTask:
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "enter":
				title := strings.TrimSpace(m.textInput.Value())
				if title != "" {
					m.todoList.Add(title)
					m.textInput.Reset()
					m.updateRows()
					m.SetStatusMessage("New task added")
				}
				m.mode = ModeNormal
				return m, m.forceRelayoutCmd()
			case "esc":
				m.textInput.Reset()
				m.mode = ModeNormal
				return m, nil
			}
		}
		m.textInput, cmd = m.textInput.Update(msg)
		return m, cmd
	case ModeEditTask:
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "enter":
				title := strings.TrimSpace(m.textInput.Value())
				if title != "" {
					m.todoList.Edit(m.editTaskID, title)
					m.updateRows()
					m.SetStatusMessage("Task updated")
				}
				m.textInput.Reset()
				m.mode = ModeNormal
				return m, m.forceRelayoutCmd()
			case "esc":
				m.textInput.Reset()
				m.mode = ModeNormal
				return m, nil
			}
		}
		m.textInput, cmd = m.textInput.Update(msg)
		return m, cmd
	case ModeNormal:
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "s":

				current := strings.ToLower(strings.TrimSpace(m.sourceLabel))
				if current == "" {
					current = "project"
				}

				if m.todoFileName != "" {
					if err := m.todoList.SaveWithSource(m.todoFileName, current); err != nil {
						m.SetStatusMessage("save failed: " + err.Error())
					} else {
						m.SetStatusMessage("Saved to " + current)
					}
				}

				next := "project"
				if current == "project" {
					next = "global"
				}
				if m.todoFileName != "" {
					if newList, err := model.LoadTodoListWithSource(m.todoFileName, next); err == nil {
						m.todoList = newList
						m.sourceLabel = next

						if next == "project" {
							if projectName, hasProject := model.GetProjectRootName(); hasProject {
								m.projectName = projectName
							} else {
								m.projectName = ""
							}
						} else {
							m.projectName = ""
						}

						m.selectedTodoIDs = make(map[int]bool)
						m.bulkActionActive = false
						m.updateRows()
						m.SetStatusMessage("Source switched to " + next)
						return m, m.forceRelayoutCmd()
					} else {
						m.SetStatusMessage("load failed for " + next)
					}
				}
				return m, nil
			case ".":
				m.showHelp = !m.showHelp
				m.updateRows()
				return m, m.forceRelayoutCmd()
			case "esc", "q":
				return m, tea.Quit
			case "enter":
				if len(m.table.Rows()) > 0 {
					selectedTitle := m.table.SelectedRow()[1]
					cleanTitle := strings.ReplaceAll(selectedTitle, archivedStyle.Render(""), "")

					for _, todo := range m.todoList.Todos {
						if strings.Contains(selectedTitle, todo.Title) || todo.Title == cleanTitle {
							m.mode = ModeViewDetail
							m.viewTaskID = todo.ID
							break
						}
					}
				}
			case "t":
				if len(m.table.Rows()) > 0 {
					if len(m.selectedTodoIDs) > 0 && m.bulkActionActive {
						count := 0
						for id := range m.selectedTodoIDs {
							todo := m.findTodoByID(id)
							if todo != nil {
								m.todoList.Toggle(id)
								count++
							}
						}
						if count > 0 {
							m.SetStatusMessage(fmt.Sprintf("%d tasks updated", count))
						}
					} else {
						selectedTitle := m.table.SelectedRow()[1]
						cleanTitle := strings.ReplaceAll(selectedTitle, archivedStyle.Render(""), "")

						for _, todo := range m.todoList.Todos {
							if strings.Contains(selectedTitle, todo.Title) || todo.Title == cleanTitle {
								m.todoList.Toggle(todo.ID)
								m.SetStatusMessage("Task updated")
								break
							}
						}
					}
					m.updateRows()
					return m, m.forceRelayoutCmd()
				}
			case "c":
				m.skipConfirmations = !m.skipConfirmations
				if m.skipConfirmations {
					m.SetStatusMessage("Confirmations are now off")
				} else {
					m.SetStatusMessage("Confirmations are now on")
				}
				if err := m.saveSkipConfirmations(); err != nil {
					m.SetStatusMessage("Error saving config: " + err.Error())
				}
				return m, nil
			case "n":
				if len(m.table.Rows()) > 0 {
					if m.skipConfirmations {
						m.toggleArchiveSelected()
						m.persistList()
						m.updateRows()
						return m, m.forceRelayoutCmd()
					}
					m.mode = ModeArchiveConfirm
					m.confirmAction = "archive"
					if len(m.selectedTodoIDs) == 0 || !m.bulkActionActive {
						selectedRow := m.table.SelectedRow()
						if len(selectedRow) > 1 {
							m.actionTitle = strings.ReplaceAll(selectedRow[1], archivedStyle.Render(""), "")
						}
					}
					return m, nil
				}
			case "e":
				if len(m.table.Rows()) > 0 {
					selectedTitle := m.table.SelectedRow()[1]
					cleanTitle := strings.ReplaceAll(selectedTitle, archivedStyle.Render(""), "")

					for _, todo := range m.todoList.Todos {
						if strings.Contains(selectedTitle, todo.Title) || todo.Title == cleanTitle {
							m.editTaskID = todo.ID
							m.textInput.SetValue(todo.Title)
							m.textInput.Focus()
							m.mode = ModeEditTask
							return m, textinput.Blink
						}
					}
				}
				return m, nil
			case "a":
				m.mode = ModeAddTask
				m.textInput.Focus()
				return m, textinput.Blink
			case "d":
				if len(m.table.Rows()) == 0 {
					return m, nil
				}
				ready := false
				if len(m.selectedTodoIDs) > 0 && m.bulkActionActive {
					m.confirmAction = "delete"
					ready = true
				} else if selectedRow := m.table.SelectedRow(); len(selectedRow) > 1 {
					m.confirmAction = "delete"
					m.actionTitle = strings.ReplaceAll(selectedRow[1], archivedStyle.Render(""), "")
					ready = true
				}
				if !ready {
					return m, nil
				}
				if m.skipConfirmations {
					m.deleteSelected()
					m.persistList()
					m.updateRows()
					return m, m.forceRelayoutCmd()
				}
				m.mode = ModeDeleteConfirm
				return m, nil
			case " ":
				if len(m.table.Rows()) > 0 {
					selectedIndex := m.table.Cursor()
					if selectedIndex >= 0 && selectedIndex < len(m.todoList.Todos) {
						var filteredTodos []model.Todo

						if m.showAll {
							filteredTodos = m.todoList.Todos
						} else if m.showArchivedOnly {
							filteredTodos = m.todoList.GetArchivedTodos()
						} else {
							filteredTodos = m.todoList.GetActiveTodos()
						}

						if selectedIndex < len(filteredTodos) {
							todo := filteredTodos[selectedIndex]
							if m.selectedTodoIDs[todo.ID] {
								delete(m.selectedTodoIDs, todo.ID)
							} else {
								m.selectedTodoIDs[todo.ID] = true
							}
							m.bulkActionActive = len(m.selectedTodoIDs) > 0
							m.updateRows()
							return m, m.forceRelayoutCmd()
						}
					}
					return m, nil
				}
			}
		}
	}
	prevCursor := m.table.Cursor()
	m.table, cmd = m.table.Update(msg)
	if m.table.Cursor() != prevCursor {
		m.updateRows()
		return m, tea.Batch(cmd, m.forceRelayoutCmd())
	}
	return m, cmd
}

func (m *TodoTableModel) deleteSelected() {
	if len(m.selectedTodoIDs) > 0 && m.bulkActionActive {
		count := len(m.selectedTodoIDs)
		for id := range m.selectedTodoIDs {
			m.todoList.Delete(id)
		}
		m.selectedTodoIDs = make(map[int]bool)
		m.bulkActionActive = false
		m.SetStatusMessage(fmt.Sprintf("%d tasks deleted", count))
		return
	}
	found := false
	for _, todo := range m.todoList.Todos {
		if todo.Title == m.actionTitle || strings.Contains(m.actionTitle, todo.Title) {
			m.todoList.Delete(todo.ID)
			found = true
			m.SetStatusMessage("Task deleted")
			break
		}
	}
	if found {
		return
	}
	id, err := strconv.Atoi(m.actionTitle)
	if err != nil {
		return
	}
	for _, todo := range m.todoList.Todos {
		if todo.ID == id {
			m.todoList.Delete(id)
			m.SetStatusMessage("Task deleted")
			break
		}
	}
}

func (m *TodoTableModel) toggleArchiveSelected() {
	if len(m.selectedTodoIDs) > 0 && m.bulkActionActive {
		count := 0
		for id := range m.selectedTodoIDs {
			todo := m.findTodoByID(id)
			if todo == nil {
				continue
			}
			if todo.Archived {
				m.todoList.Unarchive(id)
			} else {
				m.todoList.Archive(id)
			}
			count++
		}
		if count > 0 {
			m.SetStatusMessage(fmt.Sprintf("%d tasks updated", count))
		}
		return
	}
	if len(m.table.Rows()) == 0 || len(m.table.SelectedRow()) < 2 {
		return
	}
	selectedTitle := m.table.SelectedRow()[1]
	cleanTitle := strings.ReplaceAll(selectedTitle, archivedStyle.Render(""), "")
	for _, todo := range m.todoList.Todos {
		if strings.Contains(selectedTitle, todo.Title) || todo.Title == cleanTitle {
			if todo.Archived {
				m.todoList.Unarchive(todo.ID)
				m.SetStatusMessage("Task unarchived")
			} else {
				m.todoList.Archive(todo.ID)
				m.SetStatusMessage("Task archived")
			}
			break
		}
	}
}

func (m *TodoTableModel) persistList() {
	if m.todoFileName == "" {
		return
	}
	source := strings.TrimSpace(m.sourceLabel)
	if source == "" {
		source = "project"
	}
	if err := m.todoList.SaveWithSource(m.todoFileName, source); err != nil {
		m.SetStatusMessage("save failed: " + err.Error())
	}
}

func (m TodoTableModel) archiveConfirmVerb() string {
	if len(m.selectedTodoIDs) > 0 && m.bulkActionActive {
		archived, active := 0, 0
		for id := range m.selectedTodoIDs {
			todo := m.findTodoByID(id)
			if todo == nil {
				continue
			}
			if todo.Archived {
				archived++
			} else {
				active++
			}
		}
		switch {
		case archived > 0 && active == 0:
			return "unarchive"
		case active > 0 && archived == 0:
			return "archive"
		default:
			return "archive or unarchive"
		}
	}
	for _, todo := range m.todoList.Todos {
		if todo.Title == m.actionTitle && todo.Archived {
			return "unarchive"
		}
	}
	return "archive"
}

func (m TodoTableModel) forceRelayoutCmd() tea.Cmd {
	width, height := m.width, m.height
	return func() tea.Msg {
		return tea.WindowSizeMsg{Width: width, Height: height}
	}
}

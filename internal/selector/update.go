package selector

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/krisharma955/spring-create/internal/generator"
)

// ErrCancelled is returned when the user cancels dependency selection.
var ErrCancelled = errors.New("dependency selection cancelled by user")

// Run launches the interactive Bubble Tea dependency selector and returns the selected IDs.
func Run(meta *generator.Metadata, preselected []string) ([]string, error) {
	m := NewModel(meta, preselected)
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return nil, err
	}
	res, ok := finalModel.(Model)
	if !ok {
		return nil, errors.New("unexpected selector model type")
	}
	if res.Cancelled || !res.Confirmed {
		return nil, ErrCancelled
	}
	return res.State.SelectedIDs(), nil
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return m.SearchInput.Cursor.BlinkCmd()
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		inputWidth := msg.Width - 18
		if inputWidth < 20 {
			inputWidth = 20
		}
		if inputWidth > 70 {
			inputWidth = 70
		}
		m.SearchInput.Width = inputWidth
		m.clampCursors()
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			m.Cancelled = true
			return m, tea.Quit

		case "esc":
			if m.State.SearchQuery != "" {
				m.SearchInput.SetValue("")
				m.State.SearchQuery = ""
				m.refreshFiltered()
				m.setFocus(FocusSearch)
				return m, nil
			}
			m.Cancelled = true
			return m, tea.Quit

		case "ctrl+d":
			m.Confirmed = true
			return m, tea.Quit

		case "tab":
			m.cycleFocus(1)
			return m, nil

		case "shift+tab":
			m.cycleFocus(-1)
			return m, nil

		case "enter":
			if m.Focus == FocusSearch && m.State.SearchQuery != "" && len(m.Filtered) > 0 {
				m.setFocus(FocusResults)
				return m, nil
			}
			m.Confirmed = true
			return m, tea.Quit

		case "down":
			return m.handleDown(), nil

		case "up":
			return m.handleUp(), nil

		case "left", "[":
			if m.Focus == FocusResults || (m.Focus == FocusSelected && msg.String() == "[") {
				m.State.PrevCategory()
				m.refreshFiltered()
				return m, nil
			}

		case "right", "]":
			if m.Focus == FocusResults || (m.Focus == FocusSelected && msg.String() == "]") {
				m.State.NextCategory()
				m.refreshFiltered()
				return m, nil
			}

		case " ":
			if m.Focus == FocusResults && len(m.Filtered) > 0 && m.ResultCursor < len(m.Filtered) {
				m.State.Toggle(m.Filtered[m.ResultCursor].ID)
				m.clampCursors()
				return m, nil
			}
			if m.Focus == FocusSelected {
				selected := m.State.SelectedList()
				if len(selected) > 0 && m.SelectedCursor < len(selected) {
					m.State.Deselect(selected[m.SelectedCursor].ID)
					m.clampCursors()
				}
				return m, nil
			}
		}

		if m.Focus == FocusSearch {
			var cmd tea.Cmd
			m.SearchInput, cmd = m.SearchInput.Update(msg)
			newQuery := m.SearchInput.Value()
			if newQuery != m.State.SearchQuery {
				m.State.SearchQuery = newQuery
				m.refreshFiltered()
			}
			return m, cmd
		}
	}

	return m, nil
}

func (m *Model) setFocus(pane FocusPane) {
	m.Focus = pane
	if pane == FocusSearch {
		m.SearchInput.Focus()
	} else {
		m.SearchInput.Blur()
	}
}

func (m *Model) cycleFocus(dir int) {
	panes := []FocusPane{FocusSearch, FocusResults, FocusSelected}
	idx := 0
	for i, p := range panes {
		if p == m.Focus {
			idx = i
			break
		}
	}
	next := (idx + dir + len(panes)) % len(panes)
	m.setFocus(panes[next])
}

func (m Model) handleDown() Model {
	switch m.Focus {
	case FocusSearch:
		if len(m.Filtered) > 0 {
			m.setFocus(FocusResults)
			m.ResultCursor = 0
			m.ResultOffset = 0
		} else if m.State.SelectedCount() > 0 {
			m.setFocus(FocusSelected)
			m.SelectedCursor = 0
			m.SelectedOffset = 0
		}
	case FocusResults:
		if m.ResultCursor < len(m.Filtered)-1 {
			m.ResultCursor++
			maxVisible := m.resultsVisibleLines()
			if m.ResultCursor >= m.ResultOffset+maxVisible {
				m.ResultOffset = m.ResultCursor - maxVisible + 1
			}
		} else if m.State.SelectedCount() > 0 {
			m.setFocus(FocusSelected)
			m.SelectedCursor = 0
			m.SelectedOffset = 0
		}
	case FocusSelected:
		count := m.State.SelectedCount()
		if m.SelectedCursor < count-1 {
			m.SelectedCursor++
			maxVisible := m.selectedVisibleLines()
			if m.SelectedCursor >= m.SelectedOffset+maxVisible {
				m.SelectedOffset = m.SelectedCursor - maxVisible + 1
			}
		}
	}
	return m
}

func (m Model) handleUp() Model {
	switch m.Focus {
	case FocusResults:
		if m.ResultCursor > 0 {
			m.ResultCursor--
			if m.ResultCursor < m.ResultOffset {
				m.ResultOffset = m.ResultCursor
			}
		} else {
			m.setFocus(FocusSearch)
		}
	case FocusSelected:
		if m.SelectedCursor > 0 {
			m.SelectedCursor--
			if m.SelectedCursor < m.SelectedOffset {
				m.SelectedOffset = m.SelectedCursor
			}
		} else if len(m.Filtered) > 0 {
			m.setFocus(FocusResults)
		} else {
			m.setFocus(FocusSearch)
		}
	}
	return m
}

func (m *Model) refreshFiltered() {
	m.Filtered = m.State.FilterDependencies()
	m.ResultCursor = 0
	m.ResultOffset = 0
}

func (m *Model) clampCursors() {
	if len(m.Filtered) == 0 {
		m.ResultCursor = 0
		m.ResultOffset = 0
	} else if m.ResultCursor >= len(m.Filtered) {
		m.ResultCursor = len(m.Filtered) - 1
	}

	selCount := m.State.SelectedCount()
	if selCount == 0 {
		m.SelectedCursor = 0
		m.SelectedOffset = 0
	} else if m.SelectedCursor >= selCount {
		m.SelectedCursor = selCount - 1
	}
}

func (m Model) resultsVisibleLines() int {
	// Reserve lines for header, search, categories, selected panel, and footer.
	// Each result item takes 2 lines (name + description).
	avail := m.Height - 16 - m.selectedVisibleLines()
	items := avail / 2
	if items < 3 {
		return 3
	}
	return items
}

func (m Model) selectedVisibleLines() int {
	count := m.State.SelectedCount()
	if count == 0 {
		return 1
	}
	max := 5
	if m.Height < 24 {
		max = 3
	}
	if count < max {
		return count
	}
	return max
}

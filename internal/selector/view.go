package selector

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/krisharma955/spring-create/internal/ui"
)

var (
	panelBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(ui.SpringGreen).
				Padding(1, 2)

	sectionHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ui.SpringGreen)

	activeSectionHeaderStyle = lipgloss.NewStyle().
					Bold(true).
					Foreground(lipgloss.Color("#FFFFFF")).
					Background(ui.SpringGreen).
					Padding(0, 1)

	activeCategoryStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#000000")).
				Background(ui.SpringGreen).
				Padding(0, 1)

	inactiveCategoryStyle = lipgloss.NewStyle().
				Foreground(ui.MutedGray).
				Padding(0, 1)

	cursorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ui.SpringGreen)

	selectedCheckStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ui.SpringGreen)

	unselectedCheckStyle = lipgloss.NewStyle().
				Foreground(ui.MutedGray)

	descStyle = lipgloss.NewStyle().
			Foreground(ui.MutedGray)

	dividerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#30363D"))

	footerStyle = lipgloss.NewStyle().
			Foreground(ui.MutedGray)
)

// View implements tea.Model.
func (m Model) View() string {
	innerWidth := m.Width - 6
	if innerWidth < 40 {
		innerWidth = 40
	}
	if innerWidth > 96 {
		innerWidth = 96
	}

	divider := dividerStyle.Render(strings.Repeat("─", innerWidth))
	var b strings.Builder

	// Title
	b.WriteString(sectionHeaderStyle.Render("SELECT DEPENDENCIES"))
	b.WriteString("\n\n")

	// Search Bar
	searchLabel := "Search: "
	if m.Focus == FocusSearch {
		searchLabel = cursorStyle.Render("Search: ")
	}
	b.WriteString(searchLabel + m.SearchInput.View())
	b.WriteString("\n")
	b.WriteString(divider)
	b.WriteString("\n")

	// Category Bar (shown when browsing without an active search query)
	if strings.TrimSpace(m.State.SearchQuery) == "" {
		b.WriteString(m.renderCategories(innerWidth))
		b.WriteString("\n")
		b.WriteString(divider)
		b.WriteString("\n")
	}

	// Results Section
	resultsHeader := fmt.Sprintf("SEARCH RESULTS (%d)", len(m.Filtered))
	if strings.TrimSpace(m.State.SearchQuery) == "" {
		resultsHeader = fmt.Sprintf("DEPENDENCIES — %s (%d)", m.State.ActiveCategory, len(m.Filtered))
	}
	if m.Focus == FocusResults {
		b.WriteString(activeSectionHeaderStyle.Render(resultsHeader))
	} else {
		b.WriteString(sectionHeaderStyle.Render(resultsHeader))
	}
	b.WriteString("\n\n")
	b.WriteString(m.renderResults(innerWidth))
	b.WriteString("\n")
	b.WriteString(divider)
	b.WriteString("\n")

	// Selected Dependencies Panel
	selHeader := fmt.Sprintf("SELECTED (%d)", m.State.SelectedCount())
	if m.Focus == FocusSelected {
		b.WriteString(activeSectionHeaderStyle.Render(selHeader))
	} else {
		b.WriteString(sectionHeaderStyle.Render(selHeader))
	}
	b.WriteString("\n\n")
	b.WriteString(m.renderSelected(innerWidth))
	b.WriteString("\n")
	b.WriteString(divider)
	b.WriteString("\n")

	// Footer
	b.WriteString(footerStyle.Render("↑/↓ Navigate  •  Space Select/Deselect  •  Tab Switch Panel  •  ←/→ Category  •  Enter Continue  •  Esc Clear/Cancel"))

	return panelBorderStyle.Width(innerWidth + 4).Render(b.String())
}

func (m Model) renderCategories(maxWidth int) string {
	var parts []string
	used := 0
	for _, cat := range m.State.Categories {
		var rendered string
		if cat == m.State.ActiveCategory {
			rendered = activeCategoryStyle.Render(cat)
		} else {
			rendered = inactiveCategoryStyle.Render(cat)
		}
		w := lipgloss.Width(rendered) + 1
		if used+w > maxWidth && len(parts) > 0 {
			parts = append(parts, inactiveCategoryStyle.Render("…"))
			break
		}
		parts = append(parts, rendered)
		used += w
	}
	return strings.Join(parts, " ")
}

func (m Model) renderResults(maxWidth int) string {
	if len(m.Filtered) == 0 {
		return descStyle.Render(fmt.Sprintf("  No dependencies match %q. Press Esc to clear search.", m.State.SearchQuery))
	}

	visible := m.resultsVisibleLines()
	end := m.ResultOffset + visible
	if end > len(m.Filtered) {
		end = len(m.Filtered)
	}

	var lines []string
	for i := m.ResultOffset; i < end; i++ {
		dep := m.Filtered[i]
		isCursor := m.Focus == FocusResults && i == m.ResultCursor
		prefix := "  "
		if isCursor {
			prefix = cursorStyle.Render("> ")
		}

		checkbox := unselectedCheckStyle.Render("[ ]")
		if m.State.IsSelected(dep.ID) {
			checkbox = selectedCheckStyle.Render("[x]")
		}

		name := dep.Name
		if isCursor {
			name = ui.HighlightStyle.Render(dep.Name)
		}
		idTag := descStyle.Render(" (" + dep.ID + ")")
		lines = append(lines, fmt.Sprintf("%s%s %s%s", prefix, checkbox, name, idTag))

		desc := truncateText(dep.Description, maxWidth-6)
		if desc == "" {
			desc = dep.Category
		}
		lines = append(lines, "      "+descStyle.Render(desc))
	}

	if len(m.Filtered) > visible {
		lines = append(lines, descStyle.Render(fmt.Sprintf("  Showing %d-%d of %d", m.ResultOffset+1, end, len(m.Filtered))))
	}

	return strings.Join(lines, "\n")
}

func (m Model) renderSelected(maxWidth int) string {
	selected := m.State.SelectedList()
	if len(selected) == 0 {
		return descStyle.Render("  No dependencies selected yet. Navigate results and press Space to add.")
	}

	visible := m.selectedVisibleLines()
	end := m.SelectedOffset + visible
	if end > len(selected) {
		end = len(selected)
	}

	var lines []string
	for i := m.SelectedOffset; i < end; i++ {
		dep := selected[i]
		isCursor := m.Focus == FocusSelected && i == m.SelectedCursor
		prefix := "  "
		if isCursor {
			prefix = cursorStyle.Render("> ")
		}
		name := dep.Name
		if isCursor {
			name = ui.HighlightStyle.Render(dep.Name)
		}
		idTag := descStyle.Render(" (" + dep.ID + ")")
		lines = append(lines, fmt.Sprintf("%s%s %s%s", prefix, selectedCheckStyle.Render("[x]"), name, idTag))
	}

	if len(selected) > visible {
		lines = append(lines, descStyle.Render(fmt.Sprintf("  ... and %d more (Tab to Selected panel to scroll)", len(selected)-visible)))
	}

	return strings.Join(lines, "\n")
}

func truncateText(s string, max int) string {
	if max <= 3 || len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

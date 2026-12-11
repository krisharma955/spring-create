package selector

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/krisharma955/spring-create/internal/generator"
)

func sampleMeta() *generator.Metadata {
	return &generator.Metadata{
		Dependencies: generator.DependencySection{
			Values: []generator.DependencyGroup{
				{
					Name: "Web",
					Values: []generator.DependencyItem{
						{ID: "web", Name: "Spring Web", Description: "Build web applications using Spring MVC."},
						{ID: "webflux", Name: "Spring Reactive Web", Description: "Build reactive web applications."},
					},
				},
				{
					Name: "SQL",
					Values: []generator.DependencyItem{
						{ID: "data-jpa", Name: "Spring Data JPA", Description: "Persist data in SQL stores with Java Persistence API."},
						{ID: "postgresql", Name: "PostgreSQL Driver", Description: "A JDBC and R2DBC driver for PostgreSQL."},
					},
				},
				{
					Name: "NoSQL",
					Values: []generator.DependencyItem{
						{ID: "data-redis", Name: "Spring Data Redis", Description: "Advanced and thread-safe Java Redis client."},
					},
				},
				{
					Name: "Security",
					Values: []generator.DependencyItem{
						{ID: "security", Name: "Spring Security", Description: "Highly customizable authentication and access-control."},
					},
				},
			},
		},
	}
}

func TestSelectionPreservedAcrossSearchesAndCategories(t *testing.T) {
	ds := NewDependencySelector(sampleMeta(), nil)

	// Search postgresql and select it
	ds.SearchQuery = "postgresql"
	res := ds.FilterDependencies()
	if len(res) != 1 || res[0].ID != "postgresql" {
		t.Fatalf("expected postgresql result, got %+v", res)
	}
	ds.Select("postgresql")

	// Duplicate select should not duplicate
	ds.Select("postgresql")
	if ds.SelectedCount() != 1 {
		t.Fatalf("expected 1 selected, got %d", ds.SelectedCount())
	}

	// Immediately search redis and select it
	ds.SearchQuery = "  REDIS  "
	res = ds.FilterDependencies()
	if len(res) != 1 || res[0].ID != "data-redis" {
		t.Fatalf("expected data-redis result, got %+v", res)
	}
	ds.Select("data-redis")

	// Clear search and browse categories
	ds.SearchQuery = ""
	ds.NextCategory() // Web
	if ds.ActiveCategory != "Web" {
		t.Fatalf("expected Web category, got %s", ds.ActiveCategory)
	}
	webDeps := ds.FilterDependencies()
	if len(webDeps) != 2 {
		t.Fatalf("expected 2 web deps, got %d", len(webDeps))
	}
	ds.Select("web")

	// Switch category and verify all 3 selections remain
	ds.NextCategory() // SQL
	if ds.SelectedCount() != 3 {
		t.Fatalf("expected 3 selected deps preserved across searches and categories, got %d", ds.SelectedCount())
	}
	if !ds.IsSelected("postgresql") || !ds.IsSelected("data-redis") || !ds.IsSelected("web") {
		t.Errorf("expected postgresql, data-redis, web to all remain selected: %v", ds.SelectedIDs())
	}

	// Deselect one
	ds.Deselect("data-redis")
	if ds.SelectedCount() != 2 || ds.IsSelected("data-redis") {
		t.Errorf("expected data-redis to be deselected, got %v", ds.SelectedIDs())
	}
}

func TestSearchByIDNameDescriptionAndNoResults(t *testing.T) {
	ds := NewDependencySelector(sampleMeta(), nil)

	// By ID
	ds.SearchQuery = "data-jpa"
	if res := ds.FilterDependencies(); len(res) != 1 || res[0].ID != "data-jpa" {
		t.Errorf("expected data-jpa by ID, got %+v", res)
	}

	// By description
	ds.SearchQuery = "authentication"
	if res := ds.FilterDependencies(); len(res) != 1 || res[0].ID != "security" {
		t.Errorf("expected security by description, got %+v", res)
	}

	// No results
	ds.SearchQuery = "nonexistent-xyz"
	if res := ds.FilterDependencies(); len(res) != 0 {
		t.Errorf("expected 0 results, got %d", len(res))
	}
}

func TestBubbleTeaModelPersistentSearchAndMultiSelect(t *testing.T) {
	m := NewModel(sampleMeta(), nil)

	// Resize window
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = updated.(Model)

	// Type "postgresql" in search
	for _, r := range "postgresql" {
		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	if m.State.SearchQuery != "postgresql" || len(m.Filtered) != 1 {
		t.Fatalf("expected search query postgresql with 1 result, got %q (%d)", m.State.SearchQuery, len(m.Filtered))
	}

	// Enter in search with non-empty query moves focus to results (does NOT confirm form)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if m.Confirmed {
		t.Fatal("Enter from non-empty search should move to results, not confirm form")
	}
	if m.Focus != FocusResults {
		t.Fatalf("expected FocusResults, got %v", m.Focus)
	}

	// Space selects postgresql and keeps search state intact
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	m = updated.(Model)
	if !m.State.IsSelected("postgresql") || m.State.SearchQuery != "postgresql" {
		t.Fatalf("expected postgresql selected and search preserved, selected=%v query=%q", m.State.SelectedIDs(), m.State.SearchQuery)
	}

	// Esc clears search instead of cancelling
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if m.Cancelled || m.State.SearchQuery != "" {
		t.Fatalf("expected Esc to clear search without cancelling, cancelled=%v query=%q", m.Cancelled, m.State.SearchQuery)
	}

	// Tab to Results -> Tab to Selected -> Space deselects postgresql
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updated.(Model)
	if m.Focus != FocusSelected {
		t.Fatalf("expected FocusSelected, got %v", m.Focus)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	m = updated.(Model)
	if m.State.SelectedCount() != 0 {
		t.Fatalf("expected 0 selected after deselecting from Selected panel, got %d", m.State.SelectedCount())
	}

	// Select first item in Results and confirm with Enter
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab}) // -> Search
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown}) // -> Results
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if !m.Confirmed || m.State.SelectedCount() != 1 {
		t.Fatalf("expected Confirmed=true with 1 selected, got confirmed=%v count=%d", m.Confirmed, m.State.SelectedCount())
	}

	view := m.View()
	if !strings.Contains(view, "SELECT DEPENDENCIES") || !strings.Contains(view, "SELECTED (1)") {
		t.Errorf("unexpected rendered view:\n%s", view)
	}
}

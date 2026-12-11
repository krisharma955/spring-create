package selector

import (
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/krisharma955/spring-create/internal/generator"
)

// FocusPane identifies which interactive panel currently has keyboard focus.
type FocusPane int

const (
	FocusSearch FocusPane = iota
	FocusResults
	FocusSelected
)

// Dependency represents a single Spring Boot starter/dependency item.
type Dependency struct {
	ID          string
	Name        string
	Description string
	Category    string
}

// DependencySelector holds the centralized state for dependency browsing, searching, and selection.
type DependencySelector struct {
	AllDependencies      []Dependency
	ByID                 map[string]Dependency
	Categories           []string
	ActiveCategory       string
	SearchQuery          string
	SelectedDependencies map[string]bool
	SelectedOrder        []string
}

// Model is the Bubble Tea model for the persistent dependency selector.
type Model struct {
	State          *DependencySelector
	SearchInput    textinput.Model
	Filtered       []Dependency
	Focus          FocusPane
	ResultCursor   int
	ResultOffset   int
	SelectedCursor int
	SelectedOffset int
	Width          int
	Height         int
	Confirmed      bool
	Cancelled      bool
}

// NewModel creates an initialized Bubble Tea Model from Spring Initializr metadata.
func NewModel(meta *generator.Metadata, preselected []string) Model {
	state := NewDependencySelector(meta, preselected)

	ti := textinput.New()
	ti.Placeholder = "Type to search (e.g. postgresql, redis, security)..."
	ti.Focus()
	ti.CharLimit = 100
	ti.Width = 50

	m := Model{
		State:       state,
		SearchInput: ti,
		Focus:       FocusSearch,
		Width:       80,
		Height:      28,
	}
	m.refreshFiltered()
	return m
}

// NewDependencySelector builds the centralized selector state from Initializr metadata.
func NewDependencySelector(meta *generator.Metadata, preselected []string) *DependencySelector {
	ds := &DependencySelector{
		ByID:                 make(map[string]Dependency),
		SelectedDependencies: make(map[string]bool),
		ActiveCategory:       CategoryAll,
	}

	if meta != nil {
		for _, group := range meta.Dependencies.Values {
			for _, item := range group.Values {
				dep := Dependency{
					ID:          item.ID,
					Name:        item.Name,
					Description: item.Description,
					Category:    group.Name,
				}
				if _, exists := ds.ByID[dep.ID]; !exists {
					ds.AllDependencies = append(ds.AllDependencies, dep)
					ds.ByID[dep.ID] = dep
				}
			}
		}
	}

	ds.Categories = buildCategories(ds.AllDependencies)

	for _, id := range preselected {
		ds.Select(id)
	}

	return ds
}

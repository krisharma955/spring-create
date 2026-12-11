package selector

// Select adds a dependency ID to the centralized selection state without duplicates.
func (ds *DependencySelector) Select(id string) {
	if id == "" {
		return
	}
	if _, exists := ds.ByID[id]; !exists {
		return
	}
	if ds.SelectedDependencies[id] {
		return
	}
	ds.SelectedDependencies[id] = true
	ds.SelectedOrder = append(ds.SelectedOrder, id)
}

// Deselect removes a dependency ID from the centralized selection state.
func (ds *DependencySelector) Deselect(id string) {
	if !ds.SelectedDependencies[id] {
		return
	}
	delete(ds.SelectedDependencies, id)
	for i, existing := range ds.SelectedOrder {
		if existing == id {
			ds.SelectedOrder = append(ds.SelectedOrder[:i], ds.SelectedOrder[i+1:]...)
			break
		}
	}
}

// Toggle flips the selection state of the given dependency ID.
func (ds *DependencySelector) Toggle(id string) {
	if ds.SelectedDependencies[id] {
		ds.Deselect(id)
	} else {
		ds.Select(id)
	}
}

// IsSelected reports whether the given dependency ID is currently selected.
func (ds *DependencySelector) IsSelected(id string) bool {
	return ds.SelectedDependencies[id]
}

// SelectedCount returns the number of selected dependencies.
func (ds *DependencySelector) SelectedCount() int {
	return len(ds.SelectedOrder)
}

// SelectedIDs returns a copy of the selected dependency IDs in selection order.
func (ds *DependencySelector) SelectedIDs() []string {
	out := make([]string, len(ds.SelectedOrder))
	copy(out, ds.SelectedOrder)
	return out
}

// SelectedList returns the full Dependency structs for all currently selected items.
func (ds *DependencySelector) SelectedList() []Dependency {
	out := make([]Dependency, 0, len(ds.SelectedOrder))
	for _, id := range ds.SelectedOrder {
		if dep, ok := ds.ByID[id]; ok {
			out = append(out, dep)
		}
	}
	return out
}

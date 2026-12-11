package selector

// CategoryAll represents the unfiltered browsing view across all categories.
const CategoryAll = "All"

func buildCategories(deps []Dependency) []string {
	seen := make(map[string]bool)
	categories := []string{CategoryAll}
	for _, dep := range deps {
		if dep.Category != "" && !seen[dep.Category] {
			seen[dep.Category] = true
			categories = append(categories, dep.Category)
		}
	}
	return categories
}

// NextCategory advances ActiveCategory to the next category (wrapping around).
func (ds *DependencySelector) NextCategory() {
	if len(ds.Categories) == 0 {
		return
	}
	idx := ds.activeCategoryIndex()
	ds.ActiveCategory = ds.Categories[(idx+1)%len(ds.Categories)]
}

// PrevCategory moves ActiveCategory to the previous category (wrapping around).
func (ds *DependencySelector) PrevCategory() {
	if len(ds.Categories) == 0 {
		return
	}
	idx := ds.activeCategoryIndex()
	prev := (idx - 1 + len(ds.Categories)) % len(ds.Categories)
	ds.ActiveCategory = ds.Categories[prev]
}

func (ds *DependencySelector) activeCategoryIndex() int {
	for i, c := range ds.Categories {
		if c == ds.ActiveCategory {
			return i
		}
	}
	return 0
}

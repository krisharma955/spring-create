package selector

import "strings"

// FilterDependencies returns dependencies matching the current SearchQuery (if non-empty)
// or the ActiveCategory (when SearchQuery is empty).
// Results are ranked so exact ID and name matches appear before description-only matches.
func (ds *DependencySelector) FilterDependencies() []Dependency {
	query := strings.ToLower(strings.TrimSpace(ds.SearchQuery))

	if query == "" {
		if ds.ActiveCategory == "" || ds.ActiveCategory == CategoryAll {
			out := make([]Dependency, len(ds.AllDependencies))
			copy(out, ds.AllDependencies)
			return out
		}
		var out []Dependency
		for _, dep := range ds.AllDependencies {
			if dep.Category == ds.ActiveCategory {
				out = append(out, dep)
			}
		}
		return out
	}

	var exactID []Dependency
	var nameMatch []Dependency
	var idMatch []Dependency
	var descMatch []Dependency

	for _, dep := range ds.AllDependencies {
		idLower := strings.ToLower(dep.ID)
		nameLower := strings.ToLower(dep.Name)
		descLower := strings.ToLower(dep.Description)

		switch {
		case idLower == query:
			exactID = append(exactID, dep)
		case strings.Contains(nameLower, query):
			nameMatch = append(nameMatch, dep)
		case strings.Contains(idLower, query):
			idMatch = append(idMatch, dep)
		case strings.Contains(descLower, query):
			descMatch = append(descMatch, dep)
		}
	}

	results := make([]Dependency, 0, len(exactID)+len(nameMatch)+len(idMatch)+len(descMatch))
	results = append(results, exactID...)
	results = append(results, nameMatch...)
	results = append(results, idMatch...)
	results = append(results, descMatch...)
	return results
}

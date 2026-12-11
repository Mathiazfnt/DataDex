package services

import (
	"strings"
)

type Race struct {
	ID              int
	Name            string
	Faction         string
	IsAllied        bool
	IsSelectable    bool
	PlayableClasses []string
}

type RaceFilters struct {
	Faction       string
	PlayableClass string
	Allied        string
	Selectable    string
}

type SearchEntry struct {
	Name         string
	Collection   string
	Description  string
	URL          string
	ResourceType string
	ResourceID   int
	MediaID      int
	ImageURL     string
}

func NormalizeSearch(query string) string {
	return strings.ToLower(strings.Join(strings.Fields(query), " "))
}

func SearchCatalog(entries []SearchEntry, query string) []SearchEntry {
	query = NormalizeSearch(query)
	if query == "" {
		return append([]SearchEntry(nil), entries...)
	}

	results := make([]SearchEntry, 0, len(entries))
	for _, entry := range entries {
		if strings.Contains(NormalizeSearch(entry.Name), query) ||
			strings.Contains(NormalizeSearch(entry.Collection), query) ||
			strings.Contains(NormalizeSearch(entry.Description), query) {
			results = append(results, entry)
		}
	}
	return results
}

func SearchRaces(races []Race, query string) []Race {
	query = NormalizeSearch(query)
	if query == "" {
		return append([]Race(nil), races...)
	}

	results := make([]Race, 0, len(races))
	for _, race := range races {
		if strings.Contains(NormalizeSearch(race.Name), query) ||
			strings.Contains(NormalizeSearch(race.Faction), query) {
			results = append(results, race)
		}
	}
	return results
}

func SearchAndFilterRaces(races []Race, query string, filters RaceFilters) []Race {
	return FilterRaces(SearchRaces(races, query), filters)
}

func containsNormalized(values []string, target string) bool {
	for _, value := range values {
		if NormalizeSearch(value) == target {
			return true
		}
	}
	return false
}

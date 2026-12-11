package services

import (
	"sort"
	"strings"
)

func FilterRaces(races []Race, filters RaceFilters) []Race {
	faction := NormalizeSearch(filters.Faction)
	playableClass := NormalizeSearch(filters.PlayableClass)
	allied := NormalizeSearch(filters.Allied)
	selectable := NormalizeSearch(filters.Selectable)

	results := make([]Race, 0, len(races))
	for _, race := range races {
		if faction != "" && NormalizeSearch(race.Faction) != faction {
			continue
		}
		if playableClass != "" && !containsNormalized(race.PlayableClasses, playableClass) {
			continue
		}
		if allied == "yes" && !race.IsAllied {
			continue
		}
		if allied == "no" && race.IsAllied {
			continue
		}
		if selectable == "yes" && !race.IsSelectable {
			continue
		}
		if selectable == "no" && race.IsSelectable {
			continue
		}
		results = append(results, race)
	}
	return results
}

func RaceFilterOptions(races []Race) (factions, classes []string) {
	factionSet := make(map[string]struct{})
	classSet := make(map[string]struct{})
	for _, race := range races {
		if value := strings.TrimSpace(race.Faction); value != "" {
			factionSet[value] = struct{}{}
		}
		for _, playableClass := range race.PlayableClasses {
			if value := strings.TrimSpace(playableClass); value != "" {
				classSet[value] = struct{}{}
			}
		}
	}

	for value := range factionSet {
		factions = append(factions, value)
	}
	for value := range classSet {
		classes = append(classes, value)
	}
	sort.Strings(factions)
	sort.Strings(classes)
	return factions, classes
}

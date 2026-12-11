package services

import (
	"reflect"
	"testing"
)

func TestNormalizeSearchTrimsCollapsesAndIgnoresCase(t *testing.T) {
	if got, want := NormalizeSearch("  ELFE   de la nuit "), "elfe de la nuit"; got != want {
		t.Fatalf("NormalizeSearch() = %q, want %q", got, want)
	}
}

func TestSearchRacesMatchesNameAndFaction(t *testing.T) {
	races := testRaceCatalog()
	tests := []struct {
		query string
		want  []int
	}{
		{query: "  elfe DE ", want: []int{3}},
		{query: "horde", want: []int{2, 5}},
		{query: "inconnu", want: []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			got := SearchRaces(races, tt.query)
			if ids := raceIDs(got); !reflect.DeepEqual(ids, tt.want) {
				t.Fatalf("SearchRaces() IDs = %v, want %v", ids, tt.want)
			}
		})
	}
}

func TestSearchCatalogCoversAllCollectionsAndSearchFields(t *testing.T) {
	entries := []SearchEntry{
		{Name: "Lapin", Collection: "Familier", Description: "Familier de montagne"},
		{Name: "Hibou", Collection: "Familier", Description: "Familier naturel"},
		{Name: "Hippogriffe", Collection: "Familier", Description: "Familier rare"},
		{Name: "Chasseur", Collection: "Classe", Description: "Armes à distance"},
	}
	tests := []struct {
		query string
		want  []string
	}{
		{query: "hippogriffe", want: []string{"Hippogriffe"}},
		{query: "familier", want: []string{"Lapin", "Hibou", "Hippogriffe"}},
		{query: "armes à distance", want: []string{"Chasseur"}},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			got := SearchCatalog(entries, tt.query)
			names := make([]string, len(got))
			for i, entry := range got {
				names[i] = entry.Name
			}
			if !reflect.DeepEqual(names, tt.want) {
				t.Fatalf("SearchCatalog() names = %v, want %v", names, tt.want)
			}
		})
	}
}

func TestSearchAndFilterRacesCombinesFilters(t *testing.T) {
	races := testRaceCatalog()
	races[4].IsSelectable = true
	got := SearchAndFilterRaces(races, "orc", RaceFilters{
		Faction:       "horde",
		PlayableClass: " CHASSEUR ",
		Allied:        "yes",
		Selectable:    "yes",
	})
	if ids, want := raceIDs(got), []int{5}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("SearchAndFilterRaces() IDs = %v, want %v", ids, want)
	}

	if got := SearchAndFilterRaces(testRaceCatalog(), "orc", RaceFilters{Faction: "alliance"}); len(got) != 0 {
		t.Fatalf("SearchAndFilterRaces() = %v, want no results for incompatible filters", raceIDs(got))
	}
}

func TestFilterRacesBySelectableStatus(t *testing.T) {
	races := testRaceCatalog()
	races[0].IsSelectable = true
	races[2].IsSelectable = true

	if got, want := raceIDs(FilterRaces(races, RaceFilters{Selectable: "yes"})), []int{1, 3}; !reflect.DeepEqual(got, want) {
		t.Fatalf("selectable race IDs = %v, want %v", got, want)
	}
	if got, want := raceIDs(FilterRaces(races, RaceFilters{Selectable: "no"})), []int{2, 4, 5}; !reflect.DeepEqual(got, want) {
		t.Fatalf("non-selectable race IDs = %v, want %v", got, want)
	}
}

func TestRaceFilterOptionsAreUniqueAndSorted(t *testing.T) {
	factions, classes := RaceFilterOptions(testRaceCatalog())
	if want := []string{"Alliance", "Horde"}; !reflect.DeepEqual(factions, want) {
		t.Fatalf("factions = %v, want %v", factions, want)
	}
	wantClasses := []string{"Chaman", "Chasseur", "Druide", "Démoniste", "Guerrier", "Mage", "Paladin", "Voleur"}
	if !reflect.DeepEqual(classes, wantClasses) {
		t.Fatalf("classes = %v, want %v", classes, wantClasses)
	}
}

func testRaceCatalog() []Race {
	return []Race{
		{ID: 1, Name: "Humain", Faction: "Alliance", PlayableClasses: []string{"Guerrier", "Mage"}},
		{ID: 2, Name: "Orc", Faction: "Horde", PlayableClasses: []string{"Guerrier", "Chasseur", "Chaman", "Démoniste"}},
		{ID: 3, Name: "Elfe de la nuit", Faction: "Alliance", PlayableClasses: []string{"Druide", "Voleur"}},
		{ID: 4, Name: "Nain sombrefer", Faction: "Alliance", IsAllied: true, PlayableClasses: []string{"Paladin", "Chasseur"}},
		{ID: 5, Name: "Orc mag'har", Faction: "Horde", IsAllied: true, PlayableClasses: []string{"Guerrier", "Chasseur", "Chaman", "Démoniste"}},
	}
}

func raceIDs(races []Race) []int {
	ids := make([]int, len(races))
	for i, race := range races {
		ids[i] = race.ID
	}
	return ids
}

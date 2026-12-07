package services

import (
	"reflect"
	"testing"
)

func TestFilterRacesCombinesFactionClassAndAlliedStatus(t *testing.T) {
	tests := []struct {
		name    string
		filters RaceFilters
		want    []int
	}{
		{
			name:    "allied alliance hunters",
			filters: RaceFilters{Faction: "Alliance", PlayableClass: "Chasseur", Allied: "yes"},
			want:    []int{4},
		},
		{
			name:    "non-allied horde warriors",
			filters: RaceFilters{Faction: "Horde", PlayableClass: "Guerrier", Allied: "no"},
			want:    []int{2},
		},
		{
			name:    "no matching combination",
			filters: RaceFilters{Faction: "Alliance", PlayableClass: "Chaman", Allied: "yes"},
			want:    []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FilterRaces(testRaceCatalog(), tt.filters)
			if ids := raceIDs(got); !reflect.DeepEqual(ids, tt.want) {
				t.Fatalf("FilterRaces() IDs = %v, want %v", ids, tt.want)
			}
		})
	}
}

func TestFilterRacesDoesNotMutateInput(t *testing.T) {
	races := testRaceCatalog()
	before := append([]Race(nil), races...)
	FilterRaces(races, RaceFilters{Faction: "Horde"})
	if !reflect.DeepEqual(races, before) {
		t.Fatal("FilterRaces() mutated its input")
	}
}

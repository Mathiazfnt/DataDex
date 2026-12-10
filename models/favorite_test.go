package models

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestIsFavoriteType(t *testing.T) {
	tests := []struct {
		value string
		valid bool
	}{
		{FavoriteTypeRace, true},
		{FavoriteTypeClass, true},
		{FavoriteTypePet, true},
		{"", false},
		{"unknown", false},
		{"mount", false},
		{"RACE", false},
		{"Race", false},
		{" race", false},
		{"race ", false},
		{"../race", false},
	}

	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			if IsFavoriteType(test.value) != test.valid {
				t.Errorf("validation incorrecte : %q", test.value)
			}
		})
	}
}

func TestFavoriteJSONRoundTrip(t *testing.T) {
	expected := Favorite{
		Type:    FavoriteTypeRace,
		ID:      1,
		Name:    "Humain",
		AddedAt: time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC),
	}

	data, err := json.Marshal(expected)

	if err != nil {
		t.Fatal(err)
	}

	var result Favorite

	err = json.Unmarshal(data, &result)

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(expected, result) {
		t.Errorf(
			"favori attendu : %+v, obtenu : %+v",
			expected, result,
		)
	}
}

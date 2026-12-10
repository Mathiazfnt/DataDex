package models

import (
	"reflect"
	"testing"
)

func TestCalculerNombrePages(t *testing.T) {
	tests := []struct {
		name     string
		total    int
		perPage  int
		expected int
	}{
		{name: "empty", total: 0, perPage: 20, expected: 0},
		{name: "exact pages", total: 40, perPage: 20, expected: 2},
		{name: "partial last page", total: 41, perPage: 20, expected: 3},
		{name: "invalid page size", total: 10, perPage: 0, expected: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := CalculerNombrePages(test.total, test.perPage); got != test.expected {
				t.Errorf("CalculerNombrePages(%d, %d) = %d, want %d", test.total, test.perPage, got, test.expected)
			}
		})
	}
}

func TestPaginationValidation(t *testing.T) {
	if got := ValiderParPage("30"); got != 30 {
		t.Errorf("ValiderParPage(30) = %d, want 30", got)
	}
	for _, value := range []string{"", "abc", "15"} {
		if got := ValiderParPage(value); got != 20 {
			t.Errorf("ValiderParPage(%q) = %d, want 20", value, got)
		}
	}

	if got := ValiderPage("2", 3); got != 2 {
		t.Errorf("ValiderPage(2, 3) = %d, want 2", got)
	}
	for _, value := range []string{"", "abc", "0", "4"} {
		if got := ValiderPage(value, 3); got != 1 {
			t.Errorf("ValiderPage(%q, 3) = %d, want 1", value, got)
		}
	}
	if got := ValiderPage("1", 0); got != 1 {
		t.Errorf("ValiderPage(1, 0) = %d, want 1", got)
	}
}

func TestDecouperPage(t *testing.T) {
	values := []int{1, 2, 3, 4, 5}
	if got, want := DecouperPage(values, 2, 2), []int{3, 4}; !reflect.DeepEqual(got, want) {
		t.Errorf("DecouperPage(page 2) = %v, want %v", got, want)
	}
	if got, want := DecouperPage(values, 3, 2), []int{5}; !reflect.DeepEqual(got, want) {
		t.Errorf("DecouperPage(last page) = %v, want %v", got, want)
	}
	if got := DecouperPage(values, 4, 2); len(got) != 0 {
		t.Errorf("DecouperPage(out-of-range page) = %v, want empty", got)
	}
	if got := DecouperPage(values, 1, 0); len(got) != 0 {
		t.Errorf("DecouperPage(invalid page size) = %v, want empty", got)
	}
}

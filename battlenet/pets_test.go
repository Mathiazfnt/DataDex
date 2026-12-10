package battlenet

import (
	"DataDex/models"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

const validPetTestJSON = `{
	"id": 39,
	"name": "Chat tigré",
	"description": "Une mascotte de test.",
	"battle_pet_type": {
		"id": 8,
		"type": "BEAST",
		"name": "Bête"
	},
	"source": {
		"type": "VENDOR",
		"name": "Vendeur"
	},
	"abilities": [
		{
			"ability": {
				"id": 110,
				"name": "Morsure"
			},
			"slot": 0,
			"required_level": 1
		}
	],
	"is_capturable": true,
	"is_tradable": true,
	"is_battlepet": true,
	"is_alliance_only": false,
	"is_horde_only": false,
	"is_random_creature_display": false,
	"icon": "inv_pet_cat",
	"creature": {
		"id": 7385,
		"name": "Chat"
	},
	"media": {
		"id": 39
	}
}`

func TestGetPetIndex(t *testing.T) {
	tests := []struct {
		name          string
		status        int
		response      string
		expected      []models.ResourceReference
		expectedError string
	}{
		{
			name:   "valid_index",
			status: http.StatusOK,
			response: `{"pets":[
				{"id":39,"name":"Chat"},
				{"id":40,"name":"Chien"}
			]}`,
			expected: []models.ResourceReference{
				{ID: 39, Name: "Chat"},
				{ID: 40, Name: "Chien"},
			},
		},
		{
			name:   "unnamed_entries_do_not_break_catalog",
			status: http.StatusOK,
			response: `{"pets":[
				{"id":3425,"name":""},
				{"id":39,"name":"Chat"},
				{"id":3246},
				{"id":40,"name":"Chien"}
			]}`,
			expected: []models.ResourceReference{
				{ID: 39, Name: "Chat"},
				{ID: 40, Name: "Chien"},
			},
		},
		{
			name:   "duplicate_names",
			status: http.StatusOK,
			response: `{"pets":[
				{"id":39,"name":"Chat"},
				{"id":40,"name":"Chat"}
			]}`,
			expected: []models.ResourceReference{
				{ID: 39, Name: "Chat"},
				{ID: 40, Name: "Chat"},
			},
		},
		{
			"empty_index", 200, `{"pets":[]}`,
			nil, "index des mascottes Battle.net est vide",
		},
		{
			"missing_index", 200, `{}`,
			nil, "index des mascottes Battle.net est vide",
		},
		{
			"null_index", 200, `{"pets":null}`,
			nil, "index des mascottes Battle.net est vide",
		},
		{
			"zero_id", 200,
			`{"pets":[{"id":0,"name":"Chat"}]}`,
			nil, "identifiant de mascotte invalide",
		},
		{
			"negative_id", 200,
			`{"pets":[{"id":-1,"name":"Chat"}]}`,
			nil, "identifiant de mascotte invalide",
		},
		{
			"missing_id", 200,
			`{"pets":[{"name":"Chat"}]}`,
			nil, "identifiant de mascotte invalide",
		},
		{
			"empty_name", 200,
			`{"pets":[{"id":39,"name":""}]}`,
			nil, "nom manquant",
		},
		{
			"whitespace_name", 200,
			`{"pets":[{"id":39,"name":"   "}]}`,
			nil, "nom manquant",
		},
		{
			"missing_name", 200,
			`{"pets":[{"id":39}]}`,
			nil, "nom manquant",
		},
		{
			"duplicate_id", 200,
			`{"pets":[{"id":39,"name":"Chat"},{"id":39,"name":"Chien"}]}`,
			nil, "identifiant de mascotte dupliqué",
		},
		{
			"invalid_json", 200, `{"pets":`,
			nil, "décoder la réponse JSON",
		},
		{
			"invalid_type", 200, `{"pets":"invalid"}`,
			nil, "décoder la réponse JSON",
		},
		{
			"invalid_id_type", 200,
			`{"pets":[{"id":"39","name":"Chat"}]}`,
			nil, "décoder la réponse JSON",
		},
		{
			"not_found", 404, `{}`,
			nil, "statut HTTP : 404",
		},
		{
			"rate_limit", 429, `{}`,
			nil, "statut HTTP : 429",
		},
		{
			"unavailable", 503, `{}`,
			nil, "statut HTTP : 503",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, tokens, requests := newClassTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != "/data/wow/pet/index" {
						t.Errorf("endpoint inattendu : %s", r.URL.Path)
						http.NotFound(w, r)
						return
					}

					writeClassTestResponse(
						t, w, test.status, test.response,
					)
				},
			)

			result, err := client.GetPetIndex()

			checkClassRequestCounts(
				t, tokens, requests, 1, 1,
			)

			if test.expectedError != "" {
				checkClassTestError(t, err, test.expectedError)

				if result.Pets != nil {
					t.Error("un index vide était attendu")
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if !slices.Equal(result.Pets, test.expected) {
				t.Errorf(
					"attendu : %+v, obtenu : %+v",
					test.expected, result.Pets,
				)
			}
		})
	}
}

func TestGetPet(t *testing.T) {
	client, tokens, requests := newClassTestClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/data/wow/pet/39" {
				t.Errorf("endpoint inattendu : %s", r.URL.Path)
				http.NotFound(w, r)
				return
			}

			writeClassTestResponse(
				t, w, http.StatusOK, validPetTestJSON,
			)
		},
	)

	result, err := client.GetPet(39)

	if err != nil {
		t.Fatal(err)
	}

	expected := models.Pet{
		ID:          39,
		Name:        "Chat tigré",
		Description: "Une mascotte de test.",
		BattlePetType: models.PetType{
			ID:   8,
			Type: "BEAST",
			Name: "Bête",
		},
		Source: models.PetSource{
			Type: "VENDOR",
			Name: "Vendeur",
		},
		Abilities: []models.PetAbility{
			{
				Ability: models.ResourceReference{
					ID:   110,
					Name: "Morsure",
				},
				Slot:          0,
				RequiredLevel: 1,
			},
		},
		IsCapturable: true,
		IsTradable:   true,
		IsBattlePet:  true,
		Icon:         "inv_pet_cat",
		Creature: &models.ResourceReference{
			ID:   7385,
			Name: "Chat",
		},
		Media: &models.MediaReference{
			ID: 39,
		},
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf(
			"mascotte attendue : %+v, obtenue : %+v",
			expected, result,
		)
	}

	checkClassRequestCounts(t, tokens, requests, 1, 1)
}

func TestGetPetInvalidID(t *testing.T) {
	for _, id := range []int{0, -1, -100} {
		t.Run(fmt.Sprintf("id_%d", id), func(t *testing.T) {
			client, tokens, requests := newClassTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					t.Error("requête HTTP inattendue")
					http.NotFound(w, r)
				},
			)

			result, err := client.GetPet(id)

			checkClassTestError(
				t, err, "identifiant de mascotte invalide",
			)

			if !reflect.DeepEqual(result, models.Pet{}) {
				t.Error("une mascotte vide était attendue")
			}

			checkClassRequestCounts(
				t, tokens, requests, 0, 0,
			)
		})
	}
}

func TestGetPetInvalidResponses(t *testing.T) {
	tests := []struct {
		name          string
		status        int
		response      string
		expectedError string
	}{
		{"not_found", 404, `{}`, "statut HTTP : 404"},
		{"unauthorized", 401, `{}`, "statut HTTP : 401"},
		{"rate_limit", 429, `{}`, "statut HTTP : 429"},
		{"unavailable", 503, `{}`, "statut HTTP : 503"},
		{"invalid_json", 200, `{"id":`, "décoder la réponse JSON"},
		{"empty_body", 200, "", "décoder la réponse JSON"},
		{"null_body", 200, `null`, "identifiant de mascotte incorrect"},
		{"empty_object", 200, `{}`, "identifiant de mascotte incorrect"},
		{
			"incorrect_id", 200,
			`{"id":40,"name":"Chat"}`,
			"identifiant de mascotte incorrect",
		},
		{
			"missing_name", 200, `{"id":39}`,
			"nom manquant",
		},
		{
			"empty_name", 200,
			`{"id":39,"name":""}`,
			"nom manquant",
		},
		{
			"whitespace_name", 200,
			`{"id":39,"name":"   "}`,
			"nom manquant",
		},
		{
			"invalid_ability_id", 200,
			strings.Replace(validPetTestJSON, `"id": 110`, `"id": 0`, 1),
			"capacité invalide",
		},
		{
			"invalid_ability_name", 200,
			strings.Replace(validPetTestJSON, `"name": "Morsure"`, `"name": ""`, 1),
			"capacité invalide",
		},
		{
			"negative_slot", 200,
			strings.Replace(validPetTestJSON, `"slot": 0`, `"slot": -1`, 1),
			"niveau ou emplacement invalide",
		},
		{
			"negative_level", 200,
			strings.Replace(validPetTestJSON, `"required_level": 1`, `"required_level": -1`, 1),
			"niveau ou emplacement invalide",
		},
		{
			"zero_media_id", 200,
			`{"id":39,"name":"Chat","media":{"id":0}}`,
			"identifiant de média invalide",
		},
		{
			"negative_media_id", 200,
			`{"id":39,"name":"Chat","media":{"id":-1}}`,
			"identifiant de média invalide",
		},
		{
			"invalid_boolean", 200,
			`{"id":39,"name":"Chat","is_tradable":"true"}`,
			"décoder la réponse JSON",
		},
		{
			"invalid_abilities_type", 200,
			`{"id":39,"name":"Chat","abilities":"invalid"}`,
			"décoder la réponse JSON",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, tokens, requests := newClassTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != "/data/wow/pet/39" {
						t.Errorf("endpoint inattendu : %s", r.URL.Path)
						http.NotFound(w, r)
						return
					}

					writeClassTestResponse(
						t, w, test.status, test.response,
					)
				},
			)

			result, err := client.GetPet(39)

			checkClassTestError(t, err, test.expectedError)

			if !reflect.DeepEqual(result, models.Pet{}) {
				t.Error("une mascotte vide était attendue")
			}

			wantRequests := int32(1)
			if test.status == http.StatusUnauthorized {
				wantRequests = 2
			}
			checkClassRequestCounts(
				t, tokens, requests, wantRequests, wantRequests,
			)
		})
	}
}

func TestGetPetOptionalFields(t *testing.T) {
	tests := []struct {
		name     string
		response string
	}{
		{
			"missing_fields",
			`{"id":39,"name":"Chat"}`,
		},
		{
			"null_fields",
			`{
				"id":39,
				"name":"Chat",
				"media":null,
				"creature":null,
				"abilities":null
			}`,
		},
		{
			"empty_abilities",
			`{"id":39,"name":"Chat","abilities":[]}`,
		},
		{
			"unknown_fields",
			`{"id":39,"name":"Chat","future_field":true}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, _, _ := newClassTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					writeClassTestResponse(
						t, w, http.StatusOK, test.response,
					)
				},
			)

			result, err := client.GetPet(39)

			if err != nil {
				t.Fatal(err)
			}

			if result.ID != 39 || result.Name != "Chat" {
				t.Error("mascotte incorrecte")
			}

			if result.Media != nil || result.Creature != nil {
				t.Error("les références optionnelles doivent rester nil")
			}

			if len(result.Abilities) != 0 {
				t.Error("aucune capacité attendue")
			}
		})
	}
}

func TestGetPetConcurrentAccess(t *testing.T) {
	client, tokens, requests := newClassTestClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			writeClassTestResponse(
				t, w, http.StatusOK, validPetTestJSON,
			)
		},
	)

	const count = 25

	var wg sync.WaitGroup

	start := make(chan struct{})

	wg.Add(count)

	for i := 0; i < count; i++ {
		go func() {
			defer wg.Done()

			<-start

			result, err := client.GetPet(39)

			if err != nil {
				t.Error(err)
				return
			}

			if result.ID != 39 {
				t.Error("identifiant incorrect")
			}
		}()
	}

	close(start)
	wg.Wait()

	checkClassRequestCounts(t, tokens, requests, 1, count)
}

package battlenet

import (
	"DataDex/models"
	"net/http"
	"reflect"
	"testing"
)

func TestGetClassMedia(t *testing.T) {
	client, tokens, requests := newClassTestClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/data/wow/media/playable-class/1" {
				t.Errorf("endpoint incorrect : %s", r.URL.Path)
				http.NotFound(w, r)
				return
			}

			writeClassTestResponse(t, w, http.StatusOK, `{
				"id":1,
				"assets":[
					{
						"key":"icon",
						"value":"https://example.com/warrior.jpg",
						"file_data_id":123
					}
				]
			}`)
		},
	)

	result, err := client.GetClassMedia(1)

	if err != nil {
		t.Fatal(err)
	}

	expected := models.Media{
		ID: 1,
		Assets: []models.MediaAsset{
			{
				Key:        "icon",
				Value:      "https://example.com/warrior.jpg",
				FileDataID: 123,
			},
		},
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf(
			"média attendu : %+v, obtenu : %+v",
			expected, result,
		)
	}

	checkClassRequestCounts(t, tokens, requests, 1, 1)
}

func TestGetPetMedia(t *testing.T) {
	client, tokens, requests := newClassTestClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/data/wow/media/pet/39" {
				t.Errorf("endpoint incorrect : %s", r.URL.Path)
				http.NotFound(w, r)
				return
			}

			writeClassTestResponse(t, w, http.StatusOK, `{
				"id":39,
				"assets":[
					{
						"key":"portrait",
						"value":"https://example.com/pet.png"
					}
				]
			}`)
		},
	)

	result, err := client.GetPetMedia(39)

	if err != nil {
		t.Fatal(err)
	}

	if result.ID != 39 {
		t.Error("identifiant incorrect")
	}

	if result.ImageURL() != "https://example.com/pet.png" {
		t.Error("URL incorrecte")
	}

	checkClassRequestCounts(t, tokens, requests, 1, 1)
}

func TestGetMediaInvalidArguments(t *testing.T) {
	tests := []struct {
		name         string
		resourceType string
		id           int
		expected     string
	}{
		{"zero_id", "pet", 0, "identifiant de média invalide"},
		{"negative_id", "pet", -1, "identifiant de média invalide"},
		{"class_zero_id", "playable-class", 0, "identifiant de média invalide"},
		{"invalid_type", "race", 1, "type de média non autorisé"},
		{"empty_type", "", 1, "type de média non autorisé"},
		{"path_traversal", "../pet", 1, "type de média non autorisé"},
		{"external_url", "https://example.com", 1, "type de média non autorisé"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, tokens, requests := newClassTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					t.Error("aucune requête ne devait être envoyée")
					http.NotFound(w, r)
				},
			)

			result, err := client.getMedia(
				test.resourceType,
				test.id,
			)

			checkClassTestError(t, err, test.expected)

			if !reflect.DeepEqual(result, models.Media{}) {
				t.Error("un média vide était attendu")
			}

			checkClassRequestCounts(
				t, tokens, requests, 0, 0,
			)
		})
	}
}

func TestGetMediaInvalidResponses(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		response string
		expected string
	}{
		{"not_found", 404, `{}`, "statut HTTP : 404"},
		{"unauthorized", 401, `{}`, "statut HTTP : 401"},
		{"rate_limit", 429, `{}`, "statut HTTP : 429"},
		{"unavailable", 503, `{}`, "statut HTTP : 503"},
		{"invalid_json", 200, `{"id":`, "décoder la réponse JSON"},
		{"empty_body", 200, "", "décoder la réponse JSON"},
		{"null_response", 200, `null`, "identifiant de média incorrect"},
		{"missing_id", 200, `{"assets":[]}`, "identifiant de média incorrect"},
		{"wrong_id", 200, `{"id":40}`, "identifiant de média incorrect"},
		{"invalid_assets_type", 200, `{"id":39,"assets":"invalid"}`, "décoder la réponse JSON"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, _, _ := newClassTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					writeClassTestResponse(
						t, w, test.status, test.response,
					)
				},
			)

			result, err := client.GetPetMedia(39)

			checkClassTestError(t, err, test.expected)

			if !reflect.DeepEqual(result, models.Media{}) {
				t.Error("un média vide était attendu")
			}
		})
	}
}

func TestGetMediaAssetFiltering(t *testing.T) {
	client, tokens, requests := newClassTestClient(
		t,
		func(w http.ResponseWriter, r *http.Request) {
			writeClassTestResponse(t, w, http.StatusOK, `{
				"id":39,
				"assets":[
					{"key":"icon","value":"https://example.com/icon.png"},
					{"key":"","value":"https://example.com/empty.png"},
					{"key":"   ","value":"https://example.com/space.png"},
					{"key":"http","value":"http://example.com/image.png"},
					{"key":"relative","value":"/image.png"},
					{"key":"javascript","value":"javascript:alert(1)"},
					{"key":"credentials","value":"https://user:pass@example.com/image.png"},
					{"key":"missing_host","value":"https:///image.png"},
					{"key":"empty_url","value":""},
					{"key":"portrait","value":"https://example.com/portrait.png"}
				]
			}`)
		},
	)

	result, err := client.GetPetMedia(39)

	if err != nil {
		t.Fatal(err)
	}

	expected := []models.MediaAsset{
		{
			Key:   "icon",
			Value: "https://example.com/icon.png",
		},
		{
			Key:   "portrait",
			Value: "https://example.com/portrait.png",
		},
	}

	if !reflect.DeepEqual(result.Assets, expected) {
		t.Errorf("assets incorrects : %+v", result.Assets)
	}

	if result.ImageURL() != expected[0].Value {
		t.Error("l'icône doit être prioritaire")
	}

	checkClassRequestCounts(t, tokens, requests, 1, 1)
}

func TestGetMediaWithoutAssets(t *testing.T) {
	tests := []string{
		`{"id":39}`,
		`{"id":39,"assets":null}`,
		`{"id":39,"assets":[]}`,
		`{"id":39,"assets":[{"key":"icon","value":"http://example.com"}]}`,
	}

	for _, response := range tests {
		t.Run(response, func(t *testing.T) {
			client, _, _ := newClassTestClient(
				t,
				func(w http.ResponseWriter, r *http.Request) {
					writeClassTestResponse(
						t, w, http.StatusOK, response,
					)
				},
			)

			result, err := client.GetPetMedia(39)

			if err != nil {
				t.Fatal(err)
			}

			if len(result.Assets) != 0 {
				t.Error("aucune illustration valide attendue")
			}

			if result.ImageURL() != "" {
				t.Error("une URL vide était attendue")
			}
		})
	}
}

package models

import "testing"

func TestIsValidMediaURL(t *testing.T) {
	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{"https", "https://example.com/image.png", true},
		{"https_query", "https://example.com/image.png?v=1", true},
		{"https_port", "https://example.com:443/image.png", true},
		{"http", "http://example.com/image.png", false},
		{"empty", "", false},
		{"relative", "/image.png", false},
		{"scheme_relative", "//example.com/image.png", false},
		{"missing_host", "https:///image.png", false},
		{"credentials", "https://user:pass@example.com/image.png", false},
		{"username_only", "https://user@example.com/image.png", false},
		{"javascript", "javascript:alert(1)", false},
		{"file", "file:///image.png", false},
		{"data", "data:image/png;base64,AAAA", false},
		{"ftp", "ftp://example.com/image.png", false},
		{"invalid_encoding", "https://example.com/%ZZ", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := IsValidMediaURL(test.value)

			if result != test.valid {
				t.Errorf(
					"validité attendue : %t, obtenue : %t",
					test.valid, result,
				)
			}
		})
	}
}

func TestMediaImageURL(t *testing.T) {
	tests := []struct {
		name     string
		assets   []MediaAsset
		expected string
	}{
		{
			name: "icon_priority",
			assets: []MediaAsset{
				{Key: "portrait", Value: "https://example.com/portrait.png"},
				{Key: "icon", Value: "https://example.com/icon.png"},
			},
			expected: "https://example.com/icon.png",
		},
		{
			name: "portrait_priority",
			assets: []MediaAsset{
				{Key: "image", Value: "https://example.com/image.png"},
				{Key: "portrait", Value: "https://example.com/portrait.png"},
			},
			expected: "https://example.com/portrait.png",
		},
		{
			name: "image_priority",
			assets: []MediaAsset{
				{Key: "main", Value: "https://example.com/main.png"},
				{Key: "image", Value: "https://example.com/image.png"},
			},
			expected: "https://example.com/image.png",
		},
		{
			name: "main_priority",
			assets: []MediaAsset{
				{Key: "other", Value: "https://example.com/other.png"},
				{Key: "main", Value: "https://example.com/main.png"},
			},
			expected: "https://example.com/main.png",
		},
		{
			name: "invalid_icon",
			assets: []MediaAsset{
				{Key: "icon", Value: "http://example.com/icon.png"},
				{Key: "portrait", Value: "https://example.com/portrait.png"},
			},
			expected: "https://example.com/portrait.png",
		},
		{
			name: "fallback",
			assets: []MediaAsset{
				{Key: "custom", Value: "https://example.com/custom.png"},
			},
			expected: "https://example.com/custom.png",
		},
		{
			name: "fallback_after_invalid",
			assets: []MediaAsset{
				{Key: "custom", Value: "invalid"},
				{Key: "other", Value: "https://example.com/other.png"},
			},
			expected: "https://example.com/other.png",
		},
		{
			name: "first_valid_icon",
			assets: []MediaAsset{
				{Key: "icon", Value: "https://example.com/first.png"},
				{Key: "icon", Value: "https://example.com/second.png"},
			},
			expected: "https://example.com/first.png",
		},
		{
			name: "invalid_assets",
			assets: []MediaAsset{
				{Key: "icon", Value: "javascript:alert(1)"},
				{Key: "portrait", Value: "invalid"},
			},
			expected: "",
		},
		{
			name:     "nil_assets",
			assets:   nil,
			expected: "",
		},
		{
			name:     "empty_assets",
			assets:   []MediaAsset{},
			expected: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			media := Media{
				ID:     1,
				Assets: test.assets,
			}

			result := media.ImageURL()

			if result != test.expected {
				t.Errorf(
					"URL attendue : %s, obtenue : %s",
					test.expected, result,
				)
			}
		})
	}
}

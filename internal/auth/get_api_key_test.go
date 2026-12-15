package auth

import (
	"net/http"
	"testing"
	"salam"
)

func TestGetAPIKey(t *testing.T) {
	t.Run("returns API key when authorization header is valid", func(t *testing.T) {
		headers := http.Header{}
		headers.Set("Authorization", "ApiKey test-api-key")

		got, err := GetAPIKey(headers)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		expected := "test-api-key"
		if got != expected {
			t.Errorf("got %q, want %q", got, expected)
		}
	})

	t.Run("returns error when authorization header is missing", func(t *testing.T) {
		headers := http.Header{}

		got, err := GetAPIKey(headers)

		if err == nil {
			t.Fatal("expected an error, got nil")
		}

		if got != "" {
			t.Errorf("got %q, want empty string", got)
		}
	})
}

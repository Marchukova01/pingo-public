package category

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/joho/godotenv"
)

func TestCloudflareClassification(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected authorization header")
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"result":{"choices":[{"message":{"content":"Развлечения"}}]}}`))
	}))
	defer server.Close()
	classifier := NewCloudflare("test-account", "test-token")
	classifier.endpoint = server.URL
	category, err := classifier.Classify(context.Background(), "Deezer")
	if err != nil || category != "Развлечения" {
		t.Fatalf("category=%q err=%v", category, err)
	}
}

func TestCloudflareLive(t *testing.T) {
	if os.Getenv("PINGO_LIVE_AI_TEST") != "1" {
		t.Skip("requires explicit live API test")
	}
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatal("local backend/.env is unavailable")
	}
	classifier := NewCloudflare(os.Getenv("CLOUDFLARE_ACCOUNT_ID"), os.Getenv("CLOUDFLARE_API_TOKEN"))
	category, err := classifier.Classify(context.Background(), "Deezer")
	if err != nil || category != "Развлечения" {
		t.Fatalf("unexpected classification: %q, err=%v", category, err)
	}
}

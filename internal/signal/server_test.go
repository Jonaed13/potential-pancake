package signal

import (
	"net/http/httptest"
	"testing"
)

func TestServerAuthentication(t *testing.T) {
	// Setup dummy handler
	signalChan := make(chan *Signal, 1)
	handler := NewHandler(signalChan, func() float64 { return 0 }, func() float64 { return 0 }, nil)

	authKey := "test-secret-key"
	server := NewServer("", 0, handler, authKey)

	t.Run("Valid Auth Key", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/signal", nil)
		req.Header.Set("X-Signal-Auth", authKey)
		req.Header.Set("Content-Type", "application/json")
        // We expect 400 Bad Request because body is empty, but NOT 401 Unauthorized
		resp, err := server.app.Test(req)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if resp.StatusCode == 401 {
			t.Errorf("Expected !401, got %d", resp.StatusCode)
		}
	})

	t.Run("Invalid Auth Key", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/signal", nil)
		req.Header.Set("X-Signal-Auth", "wrong-key")
		req.Header.Set("Content-Type", "application/json")
		resp, err := server.app.Test(req)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if resp.StatusCode != 401 {
			t.Errorf("Expected 401, got %d", resp.StatusCode)
		}
	})

	t.Run("Missing Auth Key", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/signal", nil)
		req.Header.Set("Content-Type", "application/json")
		resp, err := server.app.Test(req)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if resp.StatusCode != 401 {
			t.Errorf("Expected 401, got %d", resp.StatusCode)
		}
	})

    t.Run("No Auth Key Configured", func(t *testing.T) {
        // If authKey is empty, it should allow (pass through to handler)
        s := NewServer("", 0, handler, "")
        req := httptest.NewRequest("POST", "/signal", nil)
		req.Header.Set("Content-Type", "application/json")
        // Expect 400 (Bad Request from body parser) not 401
		resp, err := s.app.Test(req)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if resp.StatusCode == 401 {
			t.Errorf("Expected !401, got %d", resp.StatusCode)
		}
    })
}

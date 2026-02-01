package signal

import (
	"bytes"
	"net/http/httptest"
	"testing"
)

func TestServerRateLimiting(t *testing.T) {
	// Create dummy handler
	signalChan := make(chan *Signal, 100)
	handler := NewHandler(
		signalChan,
		func() float64 { return 0 },
		func() float64 { return 0 },
		func(s string) (string, error) { return "", nil },
	)

	// Create server
	server := NewServer("localhost", 0, handler)

	// Send 10 requests in quick succession
	// We expect rate limiting to kick in (e.g., max 5 req/sec)
	rateLimited := false
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest("POST", "/signal", bytes.NewBufferString(`{"text": "📈 TEST is up 50% 📈", "msg_id": 123}`))
		req.Header.Set("Content-Type", "application/json")

		resp, err := server.app.Test(req, -1)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}

		if resp.StatusCode == 429 {
			rateLimited = true
			break
		}
	}

	if !rateLimited {
		t.Fatal("Expected 429 Too Many Requests, but got all successful responses. Rate limiting is missing!")
	}
}

package signal

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
)

func TestServer_RateLimiting(t *testing.T) {
	// Setup
	signalChan := make(chan *Signal, 100)
	handler := NewHandler(
		signalChan,
		func() float64 { return 0.01 },
		func() float64 { return 2.0 },
		func(s string) (string, error) { return "mint", nil },
	)

	// We don't actually bind to a port for app.Test(), so host/port don't matter much
	server := NewServer("localhost", 0, handler)

	// Payload
	payload := map[string]interface{}{
		"text": "Buy TOKEN",
		"msg_id": 123,
		"timestamp": time.Now().Unix(),
	}
	body, _ := json.Marshal(payload)

	// Send 10 requests rapidly
	// We expect the limit to be 5 req/s (as per plan/memory)
	limitExceeded := false
	for i := 0; i < 10; i++ {
		// Create new request for each iteration to avoid body already read issues
		req := httptest.NewRequest("POST", "/signal", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		// Use server.app directly for testing without network
		resp, err := server.app.Test(req, 1000) // 1s timeout
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}

		if resp.StatusCode == 429 {
			limitExceeded = true
			break
		}
	}

	if !limitExceeded {
		t.Error("Expected rate limiting (429) to be triggered, but it wasn't.")
	}
}

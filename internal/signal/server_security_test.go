package signal

import (
	"bytes"
	"net/http/httptest"
	"testing"
)

func TestRateLimiting(t *testing.T) {
	// Setup dummy handler dependencies
	signalChan := make(chan *Signal, 100)
	minEntry := func() float64 { return 0.05 }
	takeProfit := func() float64 { return 2.0 }
	resolveMint := func(name string) (string, error) { return "mint123", nil }

	handler := NewHandler(signalChan, minEntry, takeProfit, resolveMint)
	server := NewServer("localhost", 0, handler)
	app := server.GetApp()

	// Prepare a dummy request
	payload := []byte(`{"text":"buy token", "msgId":123}`)

	// Send 10 requests rapidly
	// The rate limiter is configured for 5 req/sec
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest("POST", "/signal", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")

		// In Fiber app.Test, the remote IP is usually 0.0.0.0 or 127.0.0.1
		// forcing all requests to be seen as the same client
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request %d failed: %v", i, err)
		}

		// First 5 should succeed (or fail logic, but not be rate limited)
		// Next 5 should fail with 429
		if i < 5 {
			if resp.StatusCode == 429 {
				t.Errorf("request %d should not be rate limited", i)
			}
		} else {
			if resp.StatusCode != 429 {
				t.Errorf("request %d should be rate limited, got %d", i, resp.StatusCode)
			}
		}
	}
}

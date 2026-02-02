package blockchain

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetAllTokenAccounts(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request method and headers
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}

		// Decode request body
		var req RPCRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		// Verify method
		if req.Method != "getTokenAccountsByOwner" {
			t.Errorf("Expected method getTokenAccountsByOwner, got %s", req.Method)
		}

		// Verify params
		if len(req.Params) != 3 {
			t.Fatalf("Expected 3 params, got %d", len(req.Params))
		}

		owner, ok := req.Params[0].(string)
		if !ok || owner != "test_owner" {
			t.Errorf("Expected owner 'test_owner', got %v", req.Params[0])
		}

		filters, ok := req.Params[1].(map[string]interface{})
		if !ok {
			// It might be unmarshaled as map[string]interface{} by json.Unmarshal
			// But here we decoded into RPCRequest struct where Params is []interface{}.
			// The json decoder decodes JSON objects into map[string]interface{}.
			t.Fatalf("Expected filters map, got %T", req.Params[1])
		}

		if filters["programId"] != TokenProgramID {
			t.Errorf("Expected programId %s, got %v", TokenProgramID, filters["programId"])
		}

		// Send mock response
		response := `{
			"jsonrpc": "2.0",
			"id": 1,
			"result": {
				"value": [
					{
						"pubkey": "Account1",
						"account": {
							"data": {
								"parsed": {
									"info": {
										"tokenAmount": {
											"amount": "1000000",
											"decimals": 6
										},
										"mint": "Mint1"
									}
								}
							}
						}
					},
					{
						"pubkey": "Account2",
						"account": {
							"data": {
								"parsed": {
									"info": {
										"tokenAmount": {
											"amount": "500",
											"decimals": 9
										},
										"mint": "Mint2"
									}
								}
							}
						}
					}
				]
			}
		}`
		w.Write([]byte(response))
	}))
	defer server.Close()

	// Create RPC client using mock server URL
	client := NewRPCClient(server.URL, server.URL, "test_key")

	// Call method
	accounts, err := client.GetAllTokenAccounts(context.Background(), "test_owner")
	if err != nil {
		t.Fatalf("GetAllTokenAccounts failed: %v", err)
	}

	// Verify results
	if len(accounts) != 2 {
		t.Fatalf("Expected 2 accounts, got %d", len(accounts))
	}

	if accounts[0].Mint != "Mint1" || accounts[0].Amount != 1000000 {
		t.Errorf("Account 1 mismatch: %+v", accounts[0])
	}

	if accounts[1].Mint != "Mint2" || accounts[1].Amount != 500 {
		t.Errorf("Account 2 mismatch: %+v", accounts[1])
	}
}

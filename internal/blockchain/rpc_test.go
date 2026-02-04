package blockchain

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetAllTokenAccounts(t *testing.T) {
	// Mock response for getTokenAccountsByOwner
	mockResponse := `{
		"jsonrpc": "2.0",
		"result": {
			"context": {
				"slot": 123456
			},
			"value": [
				{
					"pubkey": "Account1Pubkey",
					"account": {
						"data": {
							"parsed": {
								"info": {
									"mint": "Mint1",
									"tokenAmount": {
										"amount": "1000000",
										"decimals": 6
									}
								}
							}
						}
					}
				},
				{
					"pubkey": "Account2Pubkey",
					"account": {
						"data": {
							"parsed": {
								"info": {
									"mint": "Mint2",
									"tokenAmount": {
										"amount": "5000",
										"decimals": 9
									}
								}
							}
						}
					}
				}
			]
		},
		"id": 1
	}`

	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		var req RPCRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.Method != "getTokenAccountsByOwner" {
			t.Errorf("Expected method getTokenAccountsByOwner, got %s", req.Method)
		}

		params := req.Params
		if len(params) < 2 {
			t.Fatalf("Expected at least 2 params, got %d", len(params))
		}

		// Check program ID param
		// JSON unmarshals map[string]string into map[string]interface{}
		filterMap, ok := params[1].(map[string]interface{})
		if !ok {
			t.Fatalf("Expected param[1] to be map[string]interface{}, got %T", params[1])
		}

		if filterMap["programId"] != TokenProgramID {
			t.Errorf("Expected programId %s, got %v", TokenProgramID, filterMap["programId"])
		}

		// Send response
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	// Create client pointing to test server
	client := NewRPCClient(server.URL, server.URL, "test-api-key")

	// Call method
	accounts, err := client.GetAllTokenAccounts(context.Background(), "OwnerAddress")
	if err != nil {
		t.Fatalf("GetAllTokenAccounts failed: %v", err)
	}

	// Verify results
	if len(accounts) != 2 {
		t.Errorf("Expected 2 accounts, got %d", len(accounts))
	}

	if accounts[0].Mint != "Mint1" {
		t.Errorf("Expected Mint1, got %s", accounts[0].Mint)
	}
	if accounts[0].Amount != 1000000 {
		t.Errorf("Expected 1000000, got %d", accounts[0].Amount)
	}

	if accounts[1].Mint != "Mint2" {
		t.Errorf("Expected Mint2, got %s", accounts[1].Mint)
	}
	if accounts[1].Amount != 5000 {
		t.Errorf("Expected 5000, got %d", accounts[1].Amount)
	}
}

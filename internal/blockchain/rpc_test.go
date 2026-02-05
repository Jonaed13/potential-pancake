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
					"pubkey": "Account1",
					"account": {
						"data": {
							"parsed": {
								"info": {
									"mint": "MintA",
									"tokenAmount": {
										"amount": "1000",
										"decimals": 6
									}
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
									"mint": "MintB",
									"tokenAmount": {
										"amount": "2000",
										"decimals": 6
									}
								}
							}
						}
					}
				},
				{
					"pubkey": "Account3",
					"account": {
						"data": {
							"parsed": {
								"info": {
									"mint": "MintA",
									"tokenAmount": {
										"amount": "500",
										"decimals": 6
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

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req RPCRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		// Verify request params
		if req.Method != "getTokenAccountsByOwner" {
			t.Errorf("Expected method getTokenAccountsByOwner, got %s", req.Method)
		}
		if len(req.Params) < 2 {
			t.Fatalf("Expected params, got %d", len(req.Params))
		}

		// Check for ProgramID param
		// It might be unmarshalled as map[string]interface{}
		paramsIf, ok := req.Params[1].(map[string]interface{})
		if !ok {
			// Try map[string]string
			if paramsStr, ok := req.Params[1].(map[string]string); ok {
				if paramsStr["programId"] != "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA" {
					t.Errorf("Expected TokenProgramID, got %s", paramsStr["programId"])
				}
			} else {
				t.Error("Params[1] structure mismatch")
			}
		} else {
			if pid, ok := paramsIf["programId"].(string); ok {
				if pid != "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA" {
					t.Errorf("Expected TokenProgramID, got %s", pid)
				}
			} else {
				t.Error("programId param missing or not string")
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	client := NewRPCClient(server.URL, server.URL, "test-api-key")

	// Call the new method
	accounts, err := client.GetAllTokenAccounts(context.Background(), "owner-pubkey")
	if err != nil {
		t.Fatalf("GetAllTokenAccounts failed: %v", err)
	}

	// Verify results
	if len(accounts) != 2 {
		t.Errorf("Expected 2 mints, got %d", len(accounts))
	}

	// MintA should have 1000 + 500 = 1500
	if bal, ok := accounts["MintA"]; !ok {
		t.Error("MintA missing")
	} else if bal != 1500 {
		t.Errorf("Expected MintA balance 1500, got %d", bal)
	}

	// MintB should have 2000
	if bal, ok := accounts["MintB"]; !ok {
		t.Error("MintB missing")
	} else if bal != 2000 {
		t.Errorf("Expected MintB balance 2000, got %d", bal)
	}
}

func TestGetTokenAccountBalance_Optimization(t *testing.T) {
	// Mock response
	mockResponse := `{
		"jsonrpc": "2.0",
		"result": {
			"value": {
				"amount": "123456789",
				"decimals": 9
			}
		},
		"id": 1
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	client := NewRPCClient(server.URL, server.URL, "test-api-key")
	balance, decimals, err := client.GetTokenAccountBalance(context.Background(), "some-account")
	if err != nil {
		t.Fatalf("GetTokenAccountBalance failed: %v", err)
	}

	if balance != 123456789 {
		t.Errorf("Expected balance 123456789, got %d", balance)
	}
	if decimals != 9 {
		t.Errorf("Expected decimals 9, got %d", decimals)
	}
}

// Test parsing with strconv in GetTokenAccountsByOwner
func TestGetTokenAccountsByOwner_Parsing(t *testing.T) {
	mockResponse := `{
		"jsonrpc": "2.0",
		"result": {
			"value": [
				{
					"pubkey": "Account1",
					"account": {
						"data": {
							"parsed": {
								"info": {
									"mint": "MintA",
									"tokenAmount": {
										"amount": "9999999999",
										"decimals": 6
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

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	client := NewRPCClient(server.URL, server.URL, "test-api-key")
	accounts, err := client.GetTokenAccountsByOwner(context.Background(), "owner", "MintA")
	if err != nil {
		t.Fatalf("GetTokenAccountsByOwner failed: %v", err)
	}

	if len(accounts) != 1 {
		t.Fatalf("Expected 1 account, got %d", len(accounts))
	}

	if accounts[0].Amount != 9999999999 {
		t.Errorf("Expected amount 9999999999, got %d", accounts[0].Amount)
	}
}

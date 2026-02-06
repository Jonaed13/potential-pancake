package blockchain

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetTokenAccountBalance(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := RPCResponse{
			JSONRPC: "2.0",
			ID:      1,
			Result: json.RawMessage(`{
				"value": {
					"amount": "1000000",
					"decimals": 6
				}
			}`),
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	client := NewRPCClient(ts.URL, ts.URL, "test-api-key")
	balance, decimals, err := client.GetTokenAccountBalance(context.Background(), "some-account")
	if err != nil {
		t.Fatalf("GetTokenAccountBalance failed: %v", err)
	}

	if balance != 1000000 {
		t.Errorf("expected balance 1000000, got %d", balance)
	}
	if decimals != 6 {
		t.Errorf("expected decimals 6, got %d", decimals)
	}
}

func TestGetTokenAccountsByOwner(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := RPCResponse{
			JSONRPC: "2.0",
			ID:      1,
			Result: json.RawMessage(`{
				"value": [
					{
						"pubkey": "account1",
						"account": {
							"data": {
								"parsed": {
									"info": {
										"mint": "mint1",
										"tokenAmount": {
											"amount": "500",
											"decimals": 9
										}
									}
								}
							}
						}
					}
				]
			}`),
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	client := NewRPCClient(ts.URL, ts.URL, "test-api-key")
	accounts, err := client.GetTokenAccountsByOwner(context.Background(), "owner", "mint1")
	if err != nil {
		t.Fatalf("GetTokenAccountsByOwner failed: %v", err)
	}

	if len(accounts) != 1 {
		t.Fatalf("expected 1 account, got %d", len(accounts))
	}

	if accounts[0].Amount != 500 {
		t.Errorf("expected amount 500, got %d", accounts[0].Amount)
	}
	if accounts[0].Decimals != 9 {
		t.Errorf("expected decimals 9, got %d", accounts[0].Decimals)
	}
	if accounts[0].Mint != "mint1" {
		t.Errorf("expected mint mint1, got %s", accounts[0].Mint)
	}
}

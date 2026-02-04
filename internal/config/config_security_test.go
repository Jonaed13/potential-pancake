package config

import (
	"os"
	"testing"
)

func TestURLInjection(t *testing.T) {
	// Mock environment
	os.Setenv("SHYFT_API_KEY", "mock-shyft-key")
	os.Setenv("HELIUS_API_KEY", "mock-helius-key")
	defer os.Unsetenv("SHYFT_API_KEY")
	defer os.Unsetenv("HELIUS_API_KEY")

	// Create manager with manual config
	m := &Manager{
		config: &Config{
			RPC: RPCConfig{
				ShyftURL:          "https://rpc.shyft.to",
				ShyftAPIKeyEnv:    "SHYFT_API_KEY",
				FallbackURL:       "https://mainnet.helius-rpc.com",
				FallbackAPIKeyEnv: "HELIUS_API_KEY",
			},
			WebSocket: WebSocketConfig{
				ShyftURL: "wss://rpc.shyft.to",
			},
		},
	}

	// Test Shyft RPC
	expectedShyft := "https://rpc.shyft.to?api_key=mock-shyft-key"
	if got := m.GetShyftRPCURL(); got != expectedShyft {
		t.Errorf("GetShyftRPCURL = %q, want %q", got, expectedShyft)
	}

	// Test Fallback RPC
	expectedFallback := "https://mainnet.helius-rpc.com?api-key=mock-helius-key"
	if got := m.GetFallbackRPCURL(); got != expectedFallback {
		t.Errorf("GetFallbackRPCURL = %q, want %q", got, expectedFallback)
	}

	// Test Shyft WS
	expectedWS := "wss://rpc.shyft.to?api_key=mock-shyft-key"
	if got := m.GetShyftWSURL(); got != expectedWS {
		t.Errorf("GetShyftWSURL = %q, want %q", got, expectedWS)
	}
}

func TestURLInjection_ExistingParams(t *testing.T) {
	os.Setenv("SHYFT_API_KEY", "key")
	defer os.Unsetenv("SHYFT_API_KEY")

	m := &Manager{
		config: &Config{
			RPC: RPCConfig{
				ShyftURL:       "https://rpc.shyft.to?foo=bar",
				ShyftAPIKeyEnv: "SHYFT_API_KEY",
			},
		},
	}

	expected := "https://rpc.shyft.to?foo=bar&api_key=key"
	if got := m.GetShyftRPCURL(); got != expected {
		t.Errorf("GetShyftRPCURL = %q, want %q", got, expected)
	}
}

func TestURLInjection_EmptyBaseURL(t *testing.T) {
	os.Setenv("SHYFT_API_KEY", "key")
	defer os.Unsetenv("SHYFT_API_KEY")

	m := &Manager{
		config: &Config{
			RPC: RPCConfig{
				ShyftURL: "", // Empty base URL
			},
		},
	}

	// Should return empty string, not "?api_key=key"
	if got := m.GetShyftRPCURL(); got != "" {
		t.Errorf("GetShyftRPCURL = %q, want empty string", got)
	}
}

func TestURLInjection_MissingKey(t *testing.T) {
	// Ensure env vars are unset
	os.Unsetenv("SHYFT_API_KEY")

	m := &Manager{
		config: &Config{
			RPC: RPCConfig{
				ShyftURL:       "https://rpc.shyft.to",
				ShyftAPIKeyEnv: "SHYFT_API_KEY",
			},
		},
	}

	expected := "https://rpc.shyft.to"
	if got := m.GetShyftRPCURL(); got != expected {
		t.Errorf("GetShyftRPCURL = %q, want %q", got, expected)
	}
}

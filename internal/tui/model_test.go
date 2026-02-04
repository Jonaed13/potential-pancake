package tui

import (
	"testing"
)

func TestNewConfigModal(t *testing.T) {
	// Pass nil config as per memory instructions
	modal := NewConfigModal(nil)

	if len(modal.Fields) != len(modal.Descriptions) {
		t.Errorf("Fields and Descriptions length mismatch: %d != %d", len(modal.Fields), len(modal.Descriptions))
	}

	expectedFields := []string{"MinEntry", "TakeProfit", "MaxAlloc", "MaxPos", "PrioFee", "AutoTrade"}
	for i, f := range modal.Fields {
		if f != expectedFields[i] {
			t.Errorf("Field mismatch at index %d: expected %s, got %s", i, expectedFields[i], f)
		}
	}

	if len(modal.Descriptions) == 0 {
		t.Error("Descriptions are empty")
	}

	// Optional: Check specific descriptions
	if modal.Descriptions[0] != "Buy when signal reports > X% gain" {
		t.Errorf("Unexpected description for first item: %s", modal.Descriptions[0])
	}
}

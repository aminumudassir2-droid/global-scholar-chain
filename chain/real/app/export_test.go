package app

import "testing"

func TestValidateGSCExportMode(t *testing.T) {
	t.Run("height preserving export is allowed", func(t *testing.T) {
		if err := validateGSCExportMode(false); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("zero height export is rejected", func(t *testing.T) {
		if err := validateGSCExportMode(true); err == nil {
			t.Fatal("expected zero-height export to be rejected")
		}
	})
}

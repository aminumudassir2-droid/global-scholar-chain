package module

import (
	"errors"
	"testing"

	"cosmossdk.io/math"
	gscemission "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/gscemission"
)

func TestDefaultGenesisUsesApprovedTestnetSchedule(t *testing.T) {
	gs := DefaultGenesis()
	if err := gs.Validate(); err != nil {
		t.Fatalf("default genesis is invalid: %v", err)
	}
	if gs.Params != gscemission.ApprovedTestnetParams() {
		t.Fatalf("default genesis params = %+v, want approved testnet params", gs.Params)
	}
}

func TestGenesisRejectsInconsistentEmissionState(t *testing.T) {
	gs := DefaultGenesis()
	gs.Emitted = 1
	if err := gs.Validate(); err == nil {
		t.Fatal("expected emitted amount without processed block to be rejected")
	}

	gs = DefaultGenesis()
	gs.HasProcessedBlock = true
	gs.LastProcessedBlock = 0
	if err := gs.Validate(); err == nil {
		t.Fatal("expected inconsistent processed block metadata to be rejected")
	}

	gs = DefaultGenesis()
	gs.Emitted = gs.Params.Reserve + 1
	if err := gs.Validate(); !errors.Is(err, gscemission.ErrReserveExceeded) {
		t.Fatalf("got %v, want gscemission.ErrReserveExceeded", err)
	}
}

func TestCheckSupplyCap(t *testing.T) {
	maximum := gscemission.MaximumSupply
	tests := []struct {
		name string
		current uint64
		reward uint64
		wantErr bool
	}{
		{name: "below cap", current: maximum - 10, reward: 10},
		{name: "exact cap", current: maximum - 1, reward: 1},
		{name: "exceeds cap", current: maximum - 1, reward: 2, wantErr: true},
		{name: "already above cap", current: maximum + 1, reward: 0, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkSupplyCap(math.NewIntFromUint64(tt.current), tt.reward)
			if (err != nil) != tt.wantErr {
				t.Fatalf("got error %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

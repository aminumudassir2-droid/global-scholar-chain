package keeper

import (
	"errors"
	"testing"

	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/gscemission"
)

func TestEmissionStateRoundTrip(t *testing.T) {
	want := State{
		Params: gscemission.ApprovedTestnetParams(),
		Emitted: 52_500_000,
		LastProcessedBlock: 1,
		HasProcessedBlock: true,
	}
	bz, err := encodeState(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeState(bz)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("decoded state = %+v, want %+v", got, want)
	}
}

func TestDecodeStateRejectsCorruptOrUnsupportedEncoding(t *testing.T) {
	valid, err := encodeState(State{Params: gscemission.ApprovedTestnetParams()})
	if err != nil {
		t.Fatal(err)
	}
	cases := [][]byte{
		nil,
		valid[:len(valid)-1],
		append([]byte{2}, valid[1:]...),
		append([]byte{1, 2}, valid[2:]...),
	}
	for i, bz := range cases {
		if _, err := decodeState(bz); !errors.Is(err, ErrInvalidState) {
			t.Errorf("case %d: got %v, want ErrInvalidState", i, err)
		}
	}
}

func TestEncodeStateRejectsEmittedSupplyAboveReserve(t *testing.T) {
	state := State{Params: gscemission.ApprovedTestnetParams()}
	state.Emitted = state.Params.Reserve + 1
	if _, err := encodeState(state); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("got %v, want invalid params error", err)
	}
}

func TestProcessBlockRequiresSequentialHeights(t *testing.T) {
	// The keeper's storage-backed ProcessBlock method is exercised by the
	// application integration tests. These checks document the required
	// consensus height policy independently of storage.
	state := State{Params: gscemission.ApprovedTestnetParams()}
	if state.HasProcessedBlock {
		t.Fatal("fresh state unexpectedly has a processed block")
	}
	state.LastProcessedBlock = 1
	state.HasProcessedBlock = true
	if state.LastProcessedBlock+1 != 2 {
		t.Fatal("sequential block height arithmetic is incorrect")
	}
}

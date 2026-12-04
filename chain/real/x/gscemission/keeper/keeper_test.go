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


func TestValidateBlockHeight(t *testing.T) {
	tests := []struct {
		name string
		hasProcessed bool
		last uint64
		height uint64
		want error
	}{
		{name: "first block", height: 1},
		{name: "first block cannot be skipped", height: 2, want: ErrUnexpectedBlockHeight},
		{name: "next sequential block", hasProcessed: true, last: 1, height: 2},
		{name: "duplicate block", hasProcessed: true, last: 1, height: 1, want: ErrBlockAlreadyProcessed},
		{name: "older block", hasProcessed: true, last: 2, height: 1, want: ErrBlockAlreadyProcessed},
		{name: "skipped block", hasProcessed: true, last: 1, height: 3, want: ErrUnexpectedBlockHeight},
		{name: "height overflow", hasProcessed: true, last: ^uint64(0), height: 0, want: ErrBlockAlreadyProcessed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateBlockHeight(tt.hasProcessed, tt.last, tt.height)
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestEncodeStateRejectsInconsistentConsensusMetadata(t *testing.T) {
	params := gscemission.ApprovedTestnetParams()
	tests := []struct {
		name string
		state State
	}{
		{
			name: "processed flag without height",
			state: State{Params: params, HasProcessedBlock: true},
		},
		{
			name: "height without processed flag",
			state: State{Params: params, LastProcessedBlock: 1},
		},
		{
			name: "emitted rewards without processed block",
			state: State{Params: params, Emitted: 1},
		},
		{
			name: "reserve above protocol maximum",
			state: State{Params: gscemission.Params{
				InitialReward: 1,
				HalvingInterval: 1,
				Reserve: gscemission.MaximumSupply + 1,
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := encodeState(tt.state); err == nil {
				t.Fatal("expected invalid consensus state to be rejected")
			}
		})
	}
}

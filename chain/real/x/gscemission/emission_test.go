package gscemission

import (
	"errors"
	"testing"
)

func TestRewardForBlockUsesIntegerHalvings(t *testing.T) {
	p := Params{InitialReward: 100, HalvingInterval: 10, Reserve: 1000}
	tests := []struct {
		block uint64
		want  uint64
	}{
		{block: 0, want: 100},
		{block: 9, want: 100},
		{block: 10, want: 50},
		{block: 20, want: 25},
		{block: 30, want: 12},
		{block: 70, want: 0},
	}
	for _, tt := range tests {
		got, err := p.RewardForBlock(tt.block, 0)
		if err != nil {
			t.Fatalf("block %d: unexpected error: %v", tt.block, err)
		}
		if got != tt.want {
			t.Errorf("block %d: got %d, want %d", tt.block, got, tt.want)
		}
	}
}

func TestRewardForBlockNeverExceedsReserve(t *testing.T) {
	p := Params{InitialReward: 100, HalvingInterval: 10, Reserve: 150}
	got, err := p.RewardForBlock(0, 120)
	if err != nil {
		t.Fatal(err)
	}
	if got != 30 {
		t.Fatalf("got %d, want remaining reserve 30", got)
	}

	got, err = p.RewardForBlock(1, 150)
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Fatalf("got %d after reserve exhausted, want 0", got)
	}
}

func TestRewardForBlockRejectsInvalidState(t *testing.T) {
	tests := []struct {
		name string
		p    Params
		emitted uint64
		wantErr error
	}{
		{name: "zero initial reward", p: Params{HalvingInterval: 1, Reserve: 1}, wantErr: ErrInvalidParams},
		{name: "zero interval", p: Params{InitialReward: 1, Reserve: 1}, wantErr: ErrInvalidParams},
		{name: "zero reserve", p: Params{InitialReward: 1, HalvingInterval: 1}, wantErr: ErrInvalidParams},
		{name: "emitted exceeds reserve", p: Params{InitialReward: 1, HalvingInterval: 1, Reserve: 10}, emitted: 11, wantErr: ErrReserveExceeded},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.p.RewardForBlock(0, tt.emitted)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got error %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestRewardForBlockVeryLateEraReturnsZero(t *testing.T) {
	p := Params{InitialReward: ^uint64(0), HalvingInterval: 1, Reserve: ^uint64(0)}
	got, err := p.RewardForBlock(64, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}

func TestApprovedTestnetParams(t *testing.T) {
	p := ApprovedTestnetParams()
	if p.InitialReward != 26_250_000 {
		t.Fatalf("initial reward = %d ugsc, want 26,250,000", p.InitialReward)
	}
	if p.HalvingInterval != 20_000_000 {
		t.Fatalf("halving interval = %d, want 20,000,000 blocks", p.HalvingInterval)
	}
	if p.Reserve != 1_050_000_000_000_000 {
		t.Fatalf("validator reserve = %d ugsc, want 1,050,000,000,000,000", p.Reserve)
	}

	first, err := p.RewardForBlock(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if first != 26_250_000 {
		t.Fatalf("first reward = %d ugsc, want 26,250,000", first)
	}

	half, err := p.RewardForBlock(p.HalvingInterval, 0)
	if err != nil {
		t.Fatal(err)
	}
	if half != 13_125_000 {
		t.Fatalf("first halved reward = %d ugsc, want 13,125,000", half)
	}

	last, err := p.RewardForBlock(0, p.Reserve-7)
	if err != nil {
		t.Fatal(err)
	}
	if last != 7 {
		t.Fatalf("reward at reserve boundary = %d ugsc, want 7", last)
	}
}

func TestApprovedSupplyAllocationsSumToMaximum(t *testing.T) {
	const maximumSupply uint64 = 21_000_000 * UgscPerGSC
	const community uint64 = 4_200_000 * UgscPerGSC
	const ecosystem uint64 = 2_100_000 * UgscPerGSC
	const treasury uint64 = 2_100_000 * UgscPerGSC
	const founder uint64 = 2_100_000 * UgscPerGSC

	allocated := ValidatorRewardReserve + community + ecosystem + treasury + founder
	if allocated != maximumSupply {
		t.Fatalf("allocations total %d ugsc, want maximum supply %d ugsc", allocated, maximumSupply)
	}
}

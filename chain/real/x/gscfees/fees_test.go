package gscfees

import (
	"testing"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	gscemission "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/gscemission"
)

func TestSplitGSCFeeAmount(t *testing.T) {
	tests := []struct {
		name string
		input int64
		wantValidator int64
		wantCommunity int64
	}{
		{name: "exact split", input: 100, wantValidator: 80, wantCommunity: 20},
		{name: "rounding remainder goes to validators", input: 7, wantValidator: 6, wantCommunity: 1},
		{name: "small fee", input: 4, wantValidator: 4, wantCommunity: 0},
		{name: "zero fee", input: 0, wantValidator: 0, wantCommunity: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator, community, err := SplitGSCFeeAmount(math.NewInt(tt.input))
			if err != nil {
				t.Fatal(err)
			}
			if !validator.Equal(math.NewInt(tt.wantValidator)) || !community.Equal(math.NewInt(tt.wantCommunity)) {
				t.Fatalf("got validator=%s community=%s", validator, community)
			}
			if !validator.Add(community).Equal(math.NewInt(tt.input)) {
				t.Fatal("fee split did not conserve the original amount")
			}
		})
	}
}

func TestSplitTransactionFeesRejectsNonNativeDenom(t *testing.T) {
	_, _, err := SplitTransactionFees(sdk.NewCoins(sdk.NewInt64Coin("uatom", 100)))
	if err == nil {
		t.Fatal("expected non-native fee denomination to be rejected")
	}
}

func TestSplitTransactionFeesConservesNativeFees(t *testing.T) {
	validator, community, err := SplitTransactionFees(sdk.NewCoins(sdk.NewInt64Coin(gscemission.BaseDenom, 100)))
	if err != nil {
		t.Fatal(err)
	}
	if !validator.Equal(sdk.NewCoins(sdk.NewInt64Coin(gscemission.BaseDenom, 80))) {
		t.Fatalf("unexpected validator fees: %s", validator)
	}
	if !community.Equal(sdk.NewCoins(sdk.NewInt64Coin(gscemission.BaseDenom, 20))) {
		t.Fatalf("unexpected community fees: %s", community)
	}
	if !validator.Add(community...).Equal(sdk.NewCoins(sdk.NewInt64Coin(gscemission.BaseDenom, 100))) {
		t.Fatal("fee split did not conserve all fees")
	}
}

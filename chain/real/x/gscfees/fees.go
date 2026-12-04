// Package gscfees contains deterministic transaction-fee accounting rules.
package gscfees

import (
	"fmt"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	gscemission "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/gscemission"
)

const (
	ValidatorFeeNumerator = int64(4)
	CommunityFeeNumerator = int64(1)
	FeeSplitDenominator   = int64(5)
)

// SplitTransactionFees allocates 80% of GSC transaction fees to the validator
// fee collector and 20% to the community fund. Amounts are integer ugsc.
// Any indivisible remainder is assigned to validators so no fee unit is lost.
// Only the native ugsc denomination is accepted.
func SplitTransactionFees(fees sdk.Coins) (validatorFees, communityFees sdk.Coins, err error) {
	var validator, community []sdk.Coin
	for _, fee := range fees {
		if fee.Denom != gscemission.BaseDenom {
			return nil, nil, fmt.Errorf("unsupported transaction fee denomination %q: only %s is accepted", fee.Denom, gscemission.BaseDenom)
		}
		if fee.Amount.IsNegative() {
			return nil, nil, fmt.Errorf("negative transaction fee amount")
		}
		if fee.Amount.IsZero() {
			continue
		}

		communityAmount := fee.Amount.QuoRaw(FeeSplitDenominator)
		validatorAmount := fee.Amount.Sub(communityAmount)
		if !validatorAmount.IsZero() {
			validator = append(validator, sdk.NewCoin(fee.Denom, validatorAmount))
		}
		if !communityAmount.IsZero() {
			community = append(community, sdk.NewCoin(fee.Denom, communityAmount))
		}
	}

	return sdk.NewCoins(validator...), sdk.NewCoins(community...), nil
}

// SplitGSCFeeAmount is the integer-only form used by accounting tests and
// callers that already validated the native denomination.
func SplitGSCFeeAmount(amount math.Int) (validator, community math.Int, err error) {
	if amount.IsNil() || amount.IsNegative() {
		return math.Int{}, math.Int{}, fmt.Errorf("fee amount must be a non-negative integer")
	}
	community = amount.QuoRaw(FeeSplitDenominator)
	validator = amount.Sub(community)
	return validator, community, nil
}

package cmd

import (
	"testing"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func validTestnetInitArgs() initArgs {
	return initArgs{
		outputDir:          "./.testnets",
		nodeDirPrefix:      "validator",
		startingIPAddress: "127.0.0.1",
		numValidators:     4,
		ports: map[int]string{
			0: "26657",
			1: "26654",
			2: "26651",
			3: "26648",
		},
		validatorsStakesAmount: map[int]sdk.Coin{
			0: sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(100000000)),
			1: sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(100000000)),
			2: sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(100000000)),
			3: sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(100000000)),
		},
	}
}

func TestValidateTestnetInitArgsAcceptsValidConfiguration(t *testing.T) {
	if err := validateTestnetInitArgs(validTestnetInitArgs()); err != nil {
		t.Fatalf("expected valid configuration, got %v", err)
	}
}

func TestValidateTestnetInitArgsRejectsInvalidValidatorCount(t *testing.T) {
	args := validTestnetInitArgs()
	args.numValidators = 0
	if err := validateTestnetInitArgs(args); err == nil {
		t.Fatal("expected invalid validator count to be rejected")
	}
}

func TestValidateTestnetInitArgsRejectsPathTraversalPrefix(t *testing.T) {
	args := validTestnetInitArgs()
	args.nodeDirPrefix = "../outside"
	if err := validateTestnetInitArgs(args); err == nil {
		t.Fatal("expected path traversal prefix to be rejected")
	}
}

func TestValidateTestnetInitArgsRejectsMissingPort(t *testing.T) {
	args := validTestnetInitArgs()
	delete(args.ports, 2)
	if err := validateTestnetInitArgs(args); err == nil {
		t.Fatal("expected missing RPC port to be rejected")
	}
}

func TestValidateTestnetInitArgsRejectsInvalidAndDuplicatePorts(t *testing.T) {
	t.Run("invalid", func(t *testing.T) {
		args := validTestnetInitArgs()
		args.ports[1] = "70000"
		if err := validateTestnetInitArgs(args); err == nil {
			t.Fatal("expected out-of-range RPC port to be rejected")
		}
	})
	t.Run("duplicate", func(t *testing.T) {
		args := validTestnetInitArgs()
		args.ports[1] = args.ports[0]
		if err := validateTestnetInitArgs(args); err == nil {
			t.Fatal("expected duplicate RPC port to be rejected")
		}
	})
}

func TestValidateTestnetInitArgsRejectsInvalidStake(t *testing.T) {
	args := validTestnetInitArgs()
	args.validatorsStakesAmount[0] = sdk.NewCoin(sdk.DefaultBondDenom, math.ZeroInt())
	if err := validateTestnetInitArgs(args); err == nil {
		t.Fatal("expected zero validator stake to be rejected")
	}
}

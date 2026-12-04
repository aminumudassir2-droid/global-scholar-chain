package app

import (
	"reflect"
	"sort"
	"testing"

	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	ibctransfertypes "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"

	gscemissionmodule "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/gscemission/module"
)

// This is an allow-list regression test, not proof that IBC cannot mint the
// native denomination. IBC needs Minter/Burner for ICS-20 voucher denoms;
// native ugsc safety still requires end-to-end IBC transfer tests.
func TestOnlyReviewedModuleAccountsHaveMinterPermission(t *testing.T) {
	perms := GetMaccPerms()
	var actual []string
	for account, permissions := range perms {
		for _, permission := range permissions {
			if permission == authtypes.Minter {
				actual = append(actual, account)
				break
			}
		}
	}
	sort.Strings(actual)

	expected := []string{
		gscemissionmodule.ModuleName,
		ibctransfertypes.ModuleName,
		minttypes.ModuleName,
	}
	sort.Strings(expected)

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("module accounts with Minter permission = %v, want reviewed allow-list %v", actual, expected)
	}

	ibcPerms := perms[ibctransfertypes.ModuleName]
	if !containsPermission(ibcPerms, authtypes.Minter) || !containsPermission(ibcPerms, authtypes.Burner) {
		t.Fatalf("IBC transfer module must retain reviewed Minter/Burner permissions for ICS-20 voucher handling; got %v", ibcPerms)
	}

	gscPerms := perms[gscemissionmodule.ModuleName]
	if !reflect.DeepEqual(gscPerms, []string{authtypes.Minter}) {
		t.Fatalf("GSC emission module permissions = %v, want only Minter", gscPerms)
	}
}

func containsPermission(permissions []string, want string) bool {
	for _, permission := range permissions {
		if permission == want {
			return true
		}
	}
	return false
}

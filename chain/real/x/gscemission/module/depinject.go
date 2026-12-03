package module

import (
	"cosmossdk.io/core/appmodule"
	corestore "cosmossdk.io/core/store"
	"cosmossdk.io/depinject"
	"cosmossdk.io/depinject/appconfig"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/x/bank/keeper"
	gscemissionmoduletypes "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/gscemission/module/types"

	emissionkeeper "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/gscemission/keeper"
)

var _ depinject.OnePerModuleType = AppModule{}
func (AppModule) IsOnePerModuleType() {}

func init() {
	appconfig.Register(&gscemissionmoduletypes.Module{}, appconfig.Provide(ProvideModule))
}

type ModuleInputs struct {
	depinject.In
	Config *gscemissionmoduletypes.Module
	StoreService corestore.KVStoreService
	Cdc codec.Codec
	BankKeeper keeper.Keeper
}

type ModuleOutputs struct {
	depinject.Out
	GSCEmissionKeeper emissionkeeper.Keeper
	Module appmodule.AppModule
}

func ProvideModule(in ModuleInputs) ModuleOutputs {
	k, err := emissionkeeper.NewKeeper(in.StoreService)
	if err != nil {
		panic(err)
	}
	m := NewAppModule(in.Cdc, k, in.BankKeeper)
	return ModuleOutputs{GSCEmissionKeeper: k, Module: m}
}

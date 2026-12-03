package gscemission

import (
	"cosmossdk.io/core/appmodule"
	corestore "cosmossdk.io/core/store"
	"cosmossdk.io/depinject"
	"cosmossdk.io/depinject/appconfig"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/x/bank/keeper"
	"google.golang.org/protobuf/types/known/emptypb"

	emissionkeeper "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/gscemission/keeper"
)

var _ depinject.OnePerModuleType = AppModule{}
func (AppModule) IsOnePerModuleType() {}

func init() {
	appconfig.Register(&emptypb.Empty{}, appconfig.Provide(ProvideModule))
}

type ModuleInputs struct {
	depinject.In
	Config *emptypb.Empty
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

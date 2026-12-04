package module

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/grpc-ecosystem/grpc-gateway/runtime"
	"google.golang.org/grpc"

	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/gscemission/keeper"
	gscemission "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/gscemission"
)

const ModuleName = "gscemission"

var (
	ErrMaxSupplyExceeded = errors.New("GSC maximum supply would be exceeded")
	_ module.AppModuleBasic = (*AppModule)(nil)
	_ module.AppModule = (*AppModule)(nil)
	_ module.HasGenesis = (*AppModule)(nil)
)

type BankKeeper interface {
	GetSupply(context.Context, string) sdk.Coin
	MintCoins(context.Context, string, sdk.Coins) error
	SendCoinsFromModuleToModule(context.Context, string, string, sdk.Coins) error
}

type GenesisState struct {
	Params              gscemission.Params `json:"params"`
	Emitted           uint64 `json:"emitted"`
	LastProcessedBlock uint64 `json:"last_processed_block"`
	HasProcessedBlock bool `json:"has_processed_block"`
}

func DefaultGenesis() GenesisState {
	return GenesisState{Params: gscemission.ApprovedTestnetParams()}
}

func (gs GenesisState) Validate() error {
	if _, err := gs.Params.RewardForBlock(0, gs.Emitted); err != nil {
		return fmt.Errorf("invalid GSC emission genesis: %w", err)
	}
	if gs.Emitted > gs.Params.Reserve {
		return gscemission.ErrReserveExceeded
	}
	if gs.HasProcessedBlock != (gs.LastProcessedBlock > 0) {
		return fmt.Errorf("GSC emission genesis has inconsistent processed block metadata")
	}
	if !gs.HasProcessedBlock && gs.Emitted != 0 {
		return fmt.Errorf("GSC emission genesis has emitted rewards but no processed block")
	}
	return nil
}

type AppModule struct {
	cdc codec.Codec
	keeper keeper.Keeper
	bankKeeper BankKeeper
}

func NewAppModule(cdc codec.Codec, k keeper.Keeper, bankKeeper BankKeeper) AppModule {
	return AppModule{cdc: cdc, keeper: k, bankKeeper: bankKeeper}
}

func (AppModule) IsAppModule() {}
func (AppModule) Name() string { return ModuleName }
func (AppModule) RegisterLegacyAminoCodec(*codec.LegacyAmino) {}
func (AppModule) RegisterInterfaces(codectypes.InterfaceRegistry) {}
func (AppModule) RegisterGRPCGatewayRoutes(client.Context, *runtime.ServeMux) {}

func (AppModule) RegisterServices(grpc.ServiceRegistrar) error { return nil }

func (am AppModule) DefaultGenesis(codec.JSONCodec) json.RawMessage {
	bz, err := json.Marshal(DefaultGenesis())
	if err != nil {
		panic(fmt.Errorf("marshal GSC emission default genesis: %w", err))
	}
	return bz
}

func (am AppModule) ValidateGenesis(_ codec.JSONCodec, _ client.TxEncodingConfig, bz json.RawMessage) error {
	var gs GenesisState
	if err := json.Unmarshal(bz, &gs); err != nil {
		return fmt.Errorf("decode GSC emission genesis: %w", err)
	}
	return gs.Validate()
}

func (am AppModule) InitGenesis(ctx sdk.Context, _ codec.JSONCodec, bz json.RawMessage) {
	var gs GenesisState
	if err := json.Unmarshal(bz, &gs); err != nil {
		panic(fmt.Errorf("decode GSC emission genesis: %w", err))
	}
	if err := gs.Validate(); err != nil {
		panic(err)
	}
	state := keeper.State{
		Params: gs.Params,
		Emitted: gs.Emitted,
		LastProcessedBlock: gs.LastProcessedBlock,
		HasProcessedBlock: gs.HasProcessedBlock,
	}
	if err := am.keeper.InitState(ctx, state); err != nil {
		panic(fmt.Errorf("initialize GSC emission state: %w", err))
	}
}

func (am AppModule) ExportGenesis(ctx sdk.Context, _ codec.JSONCodec) json.RawMessage {
	state, err := am.keeper.GetState(ctx)
	if err != nil {
		panic(fmt.Errorf("export GSC emission state: %w", err))
	}
	gs := GenesisState{
		Params: state.Params,
		Emitted: state.Emitted,
		LastProcessedBlock: state.LastProcessedBlock,
		HasProcessedBlock: state.HasProcessedBlock,
	}
	bz, err := json.Marshal(gs)
	if err != nil {
		panic(fmt.Errorf("marshal GSC emission genesis: %w", err))
	}
	return bz
}

func (AppModule) ConsensusVersion() uint64 { return 1 }

// BeginBlock mints the scheduled reward into the emission module account and
// transfers it to the fee collector. The distribution module then allocates
// the collected amount through the normal validator/delegator reward pipeline.
// Both minting and emission state changes are part of the same block cache.
func (am AppModule) BeginBlock(ctx context.Context) error {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := sdkCtx.BlockHeight()
	if height < 1 {
		return fmt.Errorf("invalid GSC emission block height %d", height)
	}

	reward, err := am.keeper.ProcessBlock(ctx, uint64(height))
	if err != nil {
		return fmt.Errorf("process GSC emission at height %d: %w", height, err)
	}
	if reward == 0 {
		return nil
	}

	supply := am.bankKeeper.GetSupply(ctx, gscemission.BaseDenom)
	if err := checkSupplyCap(supply.Amount, reward); err != nil {
		return err
	}

	coins := sdk.NewCoins(sdk.NewCoin(gscemission.BaseDenom, math.NewIntFromUint64(reward)))
	if err := am.bankKeeper.MintCoins(ctx, ModuleName, coins); err != nil {
		return fmt.Errorf("mint GSC validator reward: %w", err)
	}
	if err := am.bankKeeper.SendCoinsFromModuleToModule(ctx, ModuleName, authtypes.FeeCollectorName, coins); err != nil {
		return fmt.Errorf("send GSC validator reward to fee collector: %w", err)
	}
	return nil
}

func checkSupplyCap(currentSupply math.Int, reward uint64) error {
	maximum := math.NewIntFromUint64(gscemission.MaximumSupply)
	if currentSupply.IsNegative() || currentSupply.GT(maximum) {
		return ErrMaxSupplyExceeded
	}
	if currentSupply.Add(math.NewIntFromUint64(reward)).GT(maximum) {
		return ErrMaxSupplyExceeded
	}
	return nil
}

package consumer

import (
	"encoding/json"

	"github.com/cosmos/cosmos-sdk/codec"
)

// GenesisState represents the genesis state of the application.
type GenesisState map[string]json.RawMessage

// NewDefaultGenesisState generates the default genesis state for the application.
func NewDefaultGenesisState(cdc codec.JSONCodec) GenesisState {
	return ModuleBasics.DefaultGenesis(cdc)
}

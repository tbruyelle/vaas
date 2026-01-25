package provider

import (
	errorsmod "cosmossdk.io/errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/x/auth/ante"
	ibcante "github.com/cosmos/ibc-go/v10/modules/core/ante"
)

// NewAnteHandler returns an AnteHandler that checks and increments sequence
// numbers, checks signatures & account numbers, and deducts fees from the first
// signer.
func NewAnteHandler(app *App) sdk.AnteHandler {
	return sdk.ChainAnteDecorators(
		ante.NewSetUpContextDecorator(),
		ante.NewExtensionOptionsDecorator(nil),
		ante.NewValidateBasicDecorator(),
		ante.NewTxTimeoutHeightDecorator(),
		ante.NewValidateMemoDecorator(app.AccountKeeper),
		ante.NewConsumeGasForTxSizeDecorator(app.AccountKeeper),
		ante.NewDeductFeeDecorator(app.AccountKeeper, app.BankKeeper, nil, nil),
		ante.NewSetPubKeyDecorator(app.AccountKeeper),
		ante.NewValidateSigCountDecorator(app.AccountKeeper),
		ante.NewSigGasConsumeDecorator(app.AccountKeeper, ante.DefaultSigVerificationGasConsumer),
		ante.NewSigVerificationDecorator(app.AccountKeeper, app.txConfig.SignModeHandler()),
		ante.NewIncrementSequenceDecorator(app.AccountKeeper),
		ibcante.NewRedundantRelayDecorator(app.IBCKeeper),
		NewProviderAnteDecorator(),
	)
}

// ProviderAnteDecorator is a no-op ante decorator for provider-specific logic
type ProviderAnteDecorator struct{}

// NewProviderAnteDecorator creates a new ProviderAnteDecorator
func NewProviderAnteDecorator() ProviderAnteDecorator {
	return ProviderAnteDecorator{}
}

// AnteHandle implements the AnteDecorator interface
func (pad ProviderAnteDecorator) AnteHandle(ctx sdk.Context, tx sdk.Tx, simulate bool, next sdk.AnteHandler) (sdk.Context, error) {
	// Provider-specific ante logic can be added here
	// For now, this is a pass-through

	// Validate that messages don't contain any disallowed types
	for _, msg := range tx.GetMsgs() {
		if msg == nil {
			return ctx, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "got nil message")
		}
	}

	return next(ctx, tx, simulate)
}

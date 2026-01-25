package consumer

// This file contains ABCI++ related functionality for the consumer chain.
// Vote extensions and other ABCI++ features can be configured here.

// PrepareProposalHandler can be used for vote extensions processing
// For the base consumer app, we use the default behavior

// ProcessProposalHandler can be used for vote extensions validation
// For the base consumer app, we use the default behavior

// Note: Vote extensions are optional and can be configured based on
// the consensus version and application requirements.
// Consumer chains typically receive validator updates from the provider
// chain via IBC rather than managing their own validator set.

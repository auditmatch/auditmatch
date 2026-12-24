package stellar

import (
	"context"
	"errors"
	"fmt"
)

// Code is the code that a contract runs now.
type Code struct {
	// Hash is the SHA-256 of the Wasm, in hex.
	Hash string
	// ManagedBy is the address of another contract that decides which code this
	// one runs. It is empty for most contracts. When it is set, the code can be
	// replaced without any change to the contract itself.
	ManagedBy string
}

// Fetch returns the ledger entry stored under a key, or ErrNotFound.
type Fetch func(ctx context.Context, key string) (entry string, err error)

// FindCode works out which code a contract runs, following a reference to
// another contract if there is one. The network allows only one such step.
func FindCode(ctx context.Context, fetch Fetch, id ContractID) (Code, error) {
	entry, err := fetch(ctx, instanceKey(id))
	if err != nil {
		return Code{}, err
	}
	hash, ref, err := readInstance(id, entry)
	if err != nil {
		return Code{}, err
	}
	if ref == nil {
		return Code{Hash: hash}, nil
	}

	entry, err = fetch(ctx, ref.key())
	if errors.Is(err, ErrNotFound) {
		// Not ErrNotFound: the contract does exist, only its code is missing.
		return Code{}, fmt.Errorf("the code is managed by %s, but no code was found there", ref.owner)
	}
	if err != nil {
		return Code{}, err
	}
	if hash, err = readReferenced(*ref, entry); err != nil {
		return Code{}, err
	}
	return Code{Hash: hash, ManagedBy: ref.owner.String()}, nil
}

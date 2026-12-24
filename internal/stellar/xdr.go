package stellar

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
)

// XDR is Stellar's binary format. This tool needs one key and the first few
// fields of one answer, so they are written out here instead of adding a large
// dependency. The numbers come from
// https://github.com/stellar/stellar-xdr (Stellar-ledger-entries.x and
// Stellar-contract.x). Anything unexpected is an error, never a guess.
const (
	entryContractData  = 6  // LedgerEntryType CONTRACT_DATA
	addressContract    = 1  // SCAddressType SC_ADDRESS_TYPE_CONTRACT
	valInstance        = 19 // SCValType SCV_CONTRACT_INSTANCE
	valInstanceKey     = 20 // SCValType SCV_LEDGER_KEY_CONTRACT_INSTANCE
	durabilityPersist  = 1  // ContractDataDurability PERSISTENT
	executableWasm     = 0  // ContractExecutableType CONTRACT_EXECUTABLE_WASM
	executableStellarA = 1  // ContractExecutableType CONTRACT_EXECUTABLE_STELLAR_ASSET
)

// ErrNoWasm means the contract is a built-in Stellar asset contract. It runs
// code that is part of the network itself, so there is nothing to compare.
var ErrNoWasm = errors.New("this is a built-in Stellar asset contract, which has no code of its own")

// instanceKey builds the ledger key under which a contract's code hash is kept.
func instanceKey(id ContractID) string {
	var b []byte
	b = binary.BigEndian.AppendUint32(b, entryContractData)
	b = binary.BigEndian.AppendUint32(b, addressContract)
	b = append(b, id[:]...)
	b = binary.BigEndian.AppendUint32(b, valInstanceKey)
	b = binary.BigEndian.AppendUint32(b, durabilityPersist)
	return base64.StdEncoding.EncodeToString(b)
}

// wasmHash reads the code hash out of a contract instance entry. It checks that
// the entry belongs to the contract that was asked about.
func wasmHash(id ContractID, entry string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(entry)
	if err != nil {
		return "", fmt.Errorf("read ledger entry: %w", err)
	}
	next := func() uint32 {
		if err != nil {
			return 0
		}
		if len(b) < 4 {
			err = errors.New("read ledger entry: it ends too early")
			return 0
		}
		v := binary.BigEndian.Uint32(b)
		b = b[4:]
		return v
	}
	expect := func(field string, want uint32) {
		if got := next(); err == nil && got != want {
			err = fmt.Errorf("read ledger entry: %s is %d, expected %d", field, got, want)
		}
	}
	bytes32 := func() (out [32]byte) {
		if err == nil && len(b) < 32 {
			err = errors.New("read ledger entry: it ends too early")
		}
		if err == nil {
			copy(out[:], b)
			b = b[32:]
		}
		return out
	}

	expect("entry type", entryContractData)
	expect("extension", 0)
	expect("address type", addressContract)
	owner := bytes32()
	expect("key type", valInstanceKey)
	expect("durability", durabilityPersist)
	expect("value type", valInstance)
	executable := next()
	if err != nil {
		return "", err
	}
	if owner != id {
		return "", errors.New("read ledger entry: it belongs to a different contract")
	}

	switch executable {
	case executableWasm:
		hash := bytes32()
		return hex.EncodeToString(hash[:]), err
	case executableStellarA:
		return "", ErrNoWasm
	default:
		return "", fmt.Errorf("read ledger entry: unknown kind of contract code (%d)", executable)
	}
}

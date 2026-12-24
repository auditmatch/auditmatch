package stellar

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
)

// XDR is Stellar's binary format. This tool needs two keys and the first few
// fields of two answers, so they are written out here instead of adding a large
// dependency. The numbers come from https://github.com/stellar/stellar-xdr
// (Stellar-ledger-entries.x and Stellar-contract.x). Anything unexpected is an
// error, never a guess.
const (
	entryContractData = 6 // LedgerEntryType CONTRACT_DATA
	addressContract   = 1 // SCAddressType SC_ADDRESS_TYPE_CONTRACT
	durabilityPersist = 1 // ContractDataDurability PERSISTENT

	valBytes         = 13 // SCValType SCV_BYTES
	valInstance      = 19 // SCValType SCV_CONTRACT_INSTANCE
	valInstanceKey   = 20 // SCValType SCV_LEDGER_KEY_CONTRACT_INSTANCE
	valExecutableTag = 22 // SCValType SCV_EXECUTABLE_TAG

	executableWasm  = 0 // ContractExecutableType CONTRACT_EXECUTABLE_WASM
	executableAsset = 1 // ContractExecutableType CONTRACT_EXECUTABLE_STELLAR_ASSET
	executableRef   = 2 // ContractExecutableType CONTRACT_EXECUTABLE_EXTERNAL_REF
)

// ErrNoWasm means the contract is a built-in Stellar asset contract. It runs
// code that is part of the network itself, so there is nothing to compare.
var ErrNoWasm = errors.New("this is a built-in Stellar asset contract, which has no code of its own")

// reference says that a contract runs whatever code another contract, the
// owner, has stored under a tag. Protocol 28 added this (CAP-85).
type reference struct {
	owner ContractID
	tag   []byte
}

// dataKey builds the ledger key for one persistent value of a contract.
func dataKey(id ContractID, key []byte) string {
	var b []byte
	b = binary.BigEndian.AppendUint32(b, entryContractData)
	b = binary.BigEndian.AppendUint32(b, addressContract)
	b = append(b, id[:]...)
	b = append(b, key...)
	b = binary.BigEndian.AppendUint32(b, durabilityPersist)
	return base64.StdEncoding.EncodeToString(b)
}

// instanceKey is where a contract keeps its code hash or its reference.
func instanceKey(id ContractID) string {
	return dataKey(id, binary.BigEndian.AppendUint32(nil, valInstanceKey))
}

// key is where the owner keeps the code hash that the reference points to.
func (r reference) key() string {
	return dataKey(r.owner, tagValue(r.tag))
}

func tagValue(tag []byte) []byte {
	b := binary.BigEndian.AppendUint32(nil, valExecutableTag)
	b = binary.BigEndian.AppendUint32(b, uint32(len(tag)))
	b = append(b, tag...)
	for len(b)%4 != 0 { // XDR fills up to a multiple of four bytes
		b = append(b, 0)
	}
	return b
}

// readInstance reads what a contract runs: either a code hash or a reference.
func readInstance(id ContractID, entry string) (string, *reference, error) {
	d := decoder{}
	d.start(entry)
	d.expect("entry type", entryContractData)
	d.expect("extension", 0)
	d.owner(id)
	d.expect("key type", valInstanceKey)
	d.expect("durability", durabilityPersist)
	d.expect("value type", valInstance)

	switch kind := d.uint32(); {
	case d.err != nil:
		return "", nil, d.err
	case kind == executableWasm:
		hash := d.bytes(32)
		return hex.EncodeToString(hash), nil, d.err
	case kind == executableAsset:
		return "", nil, ErrNoWasm
	case kind == executableRef:
		var ref reference
		d.expect("code owner type", addressContract)
		copy(ref.owner[:], d.bytes(32))
		ref.tag = d.variable()
		return "", &ref, d.err
	default:
		return "", nil, fmt.Errorf("read ledger entry: unknown kind of contract code (%d)", kind)
	}
}

// readReferenced reads the code hash that a reference points to.
func readReferenced(ref reference, entry string) (string, error) {
	d := decoder{}
	d.start(entry)
	d.expect("entry type", entryContractData)
	d.expect("extension", 0)
	d.owner(ref.owner)
	d.expect("key type", valExecutableTag)
	if tag := d.variable(); d.err == nil && string(tag) != string(ref.tag) {
		return "", errors.New("read ledger entry: it belongs to a different tag")
	}
	d.expect("durability", durabilityPersist)
	d.expect("value type", valBytes)
	hash := d.variable()
	if d.err == nil && len(hash) != 32 {
		return "", errors.New("read ledger entry: the code hash does not have 32 bytes")
	}
	return hex.EncodeToString(hash), d.err
}

// decoder reads values in order. After the first problem it stops and keeps the
// error, so callers can check once at the end.
type decoder struct {
	rest []byte
	err  error
}

func (d *decoder) start(entry string) {
	var err error
	if d.rest, err = base64.StdEncoding.DecodeString(entry); err != nil {
		d.err = fmt.Errorf("read ledger entry: %w", err)
	}
}

func (d *decoder) bytes(n int) []byte {
	if d.err == nil && len(d.rest) < n {
		d.err = errors.New("read ledger entry: it ends too early")
	}
	if d.err != nil {
		return nil
	}
	out := d.rest[:n]
	d.rest = d.rest[n:]
	return out
}

func (d *decoder) uint32() uint32 {
	if b := d.bytes(4); b != nil {
		return binary.BigEndian.Uint32(b)
	}
	return 0
}

// variable reads bytes that are preceded by their length.
func (d *decoder) variable() []byte {
	n := d.uint32()
	if d.err == nil && uint64(n) > uint64(len(d.rest)) {
		d.err = errors.New("read ledger entry: it ends too early")
	}
	if d.err != nil {
		return nil
	}
	out := d.bytes(int(n))
	d.bytes(int((4 - n%4) % 4))
	return out
}

func (d *decoder) expect(field string, want uint32) {
	if got := d.uint32(); d.err == nil && got != want {
		d.err = fmt.Errorf("read ledger entry: %s is %d, expected %d", field, got, want)
	}
}

// owner checks that the entry belongs to the contract that was asked about.
func (d *decoder) owner(id ContractID) {
	d.expect("address type", addressContract)
	if b := d.bytes(32); d.err == nil && ContractID(b) != id {
		d.err = errors.New("read ledger entry: it belongs to a different contract")
	}
}

// Package stellar reads which code a contract runs. It only reads: it holds no
// key and never sends a transaction.
package stellar

import (
	"encoding/base32"
	"encoding/binary"
	"errors"
)

// ContractID is the 32-byte identity behind an address such as CDLZ....
type ContractID [32]byte

// contractVersion is the first byte of every contract address. It is what
// makes the text form start with the letter C.
const contractVersion = 2 << 3

// ParseContractID reads a contract address and checks its checksum, so a
// mistyped address is refused instead of being looked up.
func ParseContractID(s string) (ContractID, error) {
	var id ContractID
	raw, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(s)
	if err != nil || len(raw) != 35 || raw[0] != contractVersion {
		return id, errors.New("not a contract address (it should start with C and have 56 characters)")
	}
	if crc16(raw[:33]) != binary.LittleEndian.Uint16(raw[33:]) {
		return id, errors.New("contract address has a typing mistake (checksum does not match)")
	}
	copy(id[:], raw[1:33])
	return id, nil
}

// String returns the address in its usual form.
func (id ContractID) String() string {
	raw := append([]byte{contractVersion}, id[:]...)
	raw = binary.LittleEndian.AppendUint16(raw, crc16(raw))
	return base32.StdEncoding.EncodeToString(raw)
}

// crc16 is the CRC-16/XMODEM checksum used by Stellar addresses.
func crc16(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc ^= uint16(b) << 8
		for range 8 {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

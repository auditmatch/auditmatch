// Package matcher compares audited code with running code. It is the only place
// that decides what the tool says about somebody's contract.
package matcher

import (
	"context"
	"errors"
	"strings"

	"github.com/auditmatch/auditmatch/internal/links"
	"github.com/auditmatch/auditmatch/internal/rebuilds"
	"github.com/auditmatch/auditmatch/internal/stellar"
)

// Result is what the tool is prepared to say.
type Result string

const (
	// Same: the running code is byte for byte the audited code. It does not
	// mean that the contract is safe.
	Same Result = "same code"
	// Changed: the running code differs from the audited code. It does not mean
	// that the contract is dangerous.
	Changed Result = "changed since audit"
	// Unknown: something needed for the comparison is missing.
	Unknown Result = "unknown"
)

// Finding is a result with the evidence behind it.
type Finding struct {
	Record   links.Record `json:"record"`
	Result   Result       `json:"result"`
	LiveHash string       `json:"live_wasm_hash,omitempty"`
	// ManagedBy is another contract that can replace the running code.
	ManagedBy string `json:"code_managed_by,omitempty"`
	Reason    string `json:"reason"`
	// Sources is the public code that the running code was compiled from, if
	// somebody has proven it. It never changes the result: a known source is not
	// an audit.
	Sources []rebuilds.Source `json:"sources,omitempty"`
}

// Reader finds the code that a contract runs now.
type Reader interface {
	Code(ctx context.Context, network string, id stellar.ContractID) (stellar.Code, error)
}

// Check looks up the running code and compares it with the record.
func Check(ctx context.Context, r Reader, rec links.Record) Finding {
	id, err := stellar.ParseContractID(rec.ContractID)
	if err != nil {
		return Finding{Record: rec, Result: Unknown, Reason: err.Error()}
	}
	live, err := r.Code(ctx, rec.Network, id)
	return Compare(rec, live, err)
}

// Compare decides without using the network. A failed lookup always gives
// Unknown: it must never look like a match.
func Compare(rec links.Record, live stellar.Code, lookupErr error) Finding {
	f := Finding{Record: rec, Result: Unknown, LiveHash: live.Hash, ManagedBy: live.ManagedBy}
	switch {
	case errors.Is(lookupErr, stellar.ErrNotFound), errors.Is(lookupErr, stellar.ErrNoWasm):
		f.Reason = lookupErr.Error()
	case lookupErr != nil:
		f.Reason = "the running code could not be read: " + lookupErr.Error()
	case live.Hash == "":
		f.Reason = "the running code could not be read"
	case rec.AuditedHash == "":
		f.Reason = "nobody has recorded which code was audited"
	case strings.EqualFold(rec.AuditedHash, live.Hash):
		f.Result = Same
		f.Reason = "the running code is the audited code"
	default:
		f.Result = Changed
		f.Reason = "the running code is not the audited code, so the audit does not cover it"
	}
	return f
}

// Package links loads audit records: small files that say which code an audit
// covered and which contract it belongs to.
package links

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"time"

	"github.com/auditmatch/auditmatch/internal/stellar"
)

// Confidence says how we know which code was audited.
type Confidence string

const (
	StatedInReport    Confidence = "stated in report"
	ConfirmedByTeam   Confidence = "confirmed by team"
	RebuiltFromSource Confidence = "rebuilt from source"
)

// Record connects one audit to one contract.
type Record struct {
	Project    string `json:"project"`
	Auditor    string `json:"auditor"`
	ReportURL  string `json:"report_url"`
	ReportDate string `json:"report_date"`
	Network    string `json:"network"`
	ContractID string `json:"contract_id"`
	// AuditedHash is the SHA-256 of the audited Wasm, in hex. It is empty when
	// nobody has been able to prove which code was audited.
	AuditedHash string     `json:"audited_wasm_hash"`
	Evidence    string     `json:"evidence"`
	Confidence  Confidence `json:"confidence"`
}

// Parse reads one record and checks it. Unknown fields are refused, because a
// misspelt field name would otherwise be ignored without anyone noticing.
func Parse(r io.Reader) (Record, error) {
	data, err := io.ReadAll(io.LimitReader(r, 1<<20))
	if err != nil {
		return Record{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var rec Record
	if err := dec.Decode(&rec); err != nil {
		return Record{}, fmt.Errorf("read record: %w", err)
	}
	if err := rec.Validate(); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// Validate reports every problem at once, so that a contributor does not have
// to fix them one run at a time.
func (r Record) Validate() error {
	var errs []error
	add := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	if r.Project == "" {
		add("project is missing")
	}
	if r.Auditor == "" {
		add("auditor is missing")
	}
	if u, err := url.Parse(r.ReportURL); err != nil || u.Scheme != "https" || u.Host == "" {
		add("report_url must be an https link")
	}
	if _, err := time.Parse(time.DateOnly, r.ReportDate); err != nil {
		add("report_date must look like 2026-05-01")
	}
	if _, ok := stellar.Networks[r.Network]; !ok {
		add("network must be mainnet or testnet")
	}
	if _, err := stellar.ParseContractID(r.ContractID); err != nil {
		add("contract_id: %w", err)
	}

	if r.AuditedHash == "" {
		if r.Confidence != "" {
			add("confidence must be empty when audited_wasm_hash is empty")
		}
		return errors.Join(errs...)
	}
	if b, err := hex.DecodeString(r.AuditedHash); err != nil || len(b) != 32 {
		add("audited_wasm_hash must be 64 hex characters")
	}
	if r.Evidence == "" {
		add("evidence must say where the hash comes from")
	}
	switch r.Confidence {
	case StatedInReport, ConfirmedByTeam, RebuiltFromSource:
	default:
		add("confidence must be %q, %q or %q", StatedInReport, ConfirmedByTeam, RebuiltFromSource)
	}
	return errors.Join(errs...)
}

package links

import (
	"encoding/json"
	"strings"
	"testing"
)

func valid() Record {
	return Record{
		Project: "Example", Auditor: "Example Security",
		ReportURL: "https://example.org/audit.pdf", ReportDate: "2026-05-01",
		Network: "testnet", ContractID: "CCNAJD6DVLY3R7Q652ATBGDBNGVRYMQCUZH6ICBX2CUQH5YE2VAOLIFX",
		AuditedHash: strings.Repeat("ab", 32), Evidence: "Page 3", Confidence: StatedInReport,
	}
}

func TestValidate(t *testing.T) {
	if err := valid().Validate(); err != nil {
		t.Fatal(err)
	}
	for want, change := range map[string]func(*Record){
		"project":           func(r *Record) { r.Project = "" },
		"auditor":           func(r *Record) { r.Auditor = "" },
		"report_url":        func(r *Record) { r.ReportURL = "http://example.org" },
		"report_date":       func(r *Record) { r.ReportDate = "1 May 2026" },
		"network":           func(r *Record) { r.Network = "Mainnet" },
		"contract_id":       func(r *Record) { r.ContractID = "C123" },
		"audited_wasm_hash": func(r *Record) { r.AuditedHash = "abc" },
		"evidence":          func(r *Record) { r.Evidence = "" },
		"confidence":        func(r *Record) { r.Confidence = "probably" },
	} {
		r := valid()
		change(&r)
		if err := r.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("broken %s: error = %v", want, err)
		}
	}
}

func TestHashMayBeUnknown(t *testing.T) {
	r := valid()
	r.AuditedHash, r.Confidence = "", ""
	if err := r.Validate(); err != nil {
		t.Error(err)
	}
	r.Confidence = StatedInReport
	if r.Validate() == nil {
		t.Error("accepted confidence in a hash that is not there")
	}
}

func TestParseRefusesUnknownFields(t *testing.T) {
	data, err := json.Marshal(valid())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(strings.NewReader(string(data))); err != nil {
		t.Fatal(err)
	}
	typo := strings.Replace(string(data), `"audited_wasm_hash"`, `"audited_hash"`, 1)
	if _, err := Parse(strings.NewReader(typo)); err == nil {
		t.Error("accepted a misspelt field")
	}
}

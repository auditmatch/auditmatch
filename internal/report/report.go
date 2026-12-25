// Package report prints findings for people or for other programs.
package report

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/auditmatch/auditmatch/internal/matcher"
)

// Text prints findings for a person.
func Text(w io.Writer, findings []matcher.Finding) error {
	for _, f := range findings {
		audited, live := f.Record.AuditedHash, f.LiveHash
		if audited == "" {
			audited = "not recorded"
		} else {
			audited += " (" + string(f.Record.Confidence) + ")"
		}
		if live == "" {
			live = "not available"
		}
		_, err := fmt.Fprintf(w, "%s: %s\n  %s\n  contract  %s (%s)\n  audited   %s\n  running   %s\n  audit     %s, %s, %s\n",
			f.Record.Project, f.Result, f.Reason, f.Record.ContractID, f.Record.Network,
			audited, live, f.Record.Auditor, f.Record.ReportDate, f.Record.ReportURL)
		if err != nil {
			return err
		}
		if f.ManagedBy != "" {
			if _, err := fmt.Fprintf(w, "  note      another contract can replace this code: %s\n", f.ManagedBy); err != nil {
				return err
			}
		}
		for _, s := range f.Sources {
			if _, err := fmt.Fprintf(w, "  source    compiled from %s/tree/%s/%s (proven by a rebuild; this is not an audit)\n",
				s.Repository, s.Commit, s.Path); err != nil {
				return err
			}
		}
	}
	return nil
}

// JSON prints findings for another program. An empty result is [], not null.
func JSON(w io.Writer, findings []matcher.Finding) error {
	if findings == nil {
		findings = []matcher.Finding{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(findings)
}

package matcher

import (
	"errors"
	"testing"

	"github.com/auditmatch/auditmatch/internal/links"
	"github.com/auditmatch/auditmatch/internal/stellar"
)

func TestCompare(t *testing.T) {
	down := errors.New("server down")
	tests := []struct {
		name, audited, live string
		err                 error
		want                Result
	}{
		{"same", "aa", "aa", nil, Same},
		{"same in capitals", "AA", "aa", nil, Same},
		{"changed", "aa", "bb", nil, Changed},
		{"no audited hash", "", "aa", nil, Unknown},
		{"two empty hashes are not a match", "", "", nil, Unknown},
		{"no running hash", "aa", "", nil, Unknown},
		{"failed lookup never matches", "aa", "aa", down, Unknown},
		{"contract not found", "aa", "", stellar.ErrNotFound, Unknown},
		{"asset contract", "aa", "", stellar.ErrNoWasm, Unknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Compare(links.Record{AuditedHash: tt.audited}, stellar.Code{Hash: tt.live}, tt.err)
			if got.Result != tt.want || got.Reason == "" {
				t.Errorf("got %+v, want %q", got, tt.want)
			}
		})
	}
}

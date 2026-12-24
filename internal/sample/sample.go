// Package sample holds invented audits and saved network answers, so that a new
// contributor can run the whole tool offline and always see the same result.
package sample

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"

	"github.com/auditmatch/auditmatch/internal/links"
	"github.com/auditmatch/auditmatch/internal/stellar"
)

//go:embed data
var files embed.FS

// Records returns the invented audit records.
func Records() ([]links.Record, error) {
	names, err := fs.Glob(files, "data/records/*.json")
	if err != nil {
		return nil, err
	}
	var out []links.Record
	for _, name := range names {
		f, err := files.Open(name)
		if err != nil {
			return nil, err
		}
		rec, err := links.Parse(f)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		out = append(out, rec)
	}
	return out, nil
}

// Reader answers from data/ledger.json, which maps ledger keys to entries in the
// same form that a real server uses, so the real decoder is used on them.
type Reader struct{}

// Code implements matcher.Reader.
func (Reader) Code(ctx context.Context, _ string, id stellar.ContractID) (stellar.Code, error) {
	data, err := files.ReadFile("data/ledger.json")
	if err != nil {
		return stellar.Code{}, err
	}
	var entries map[string]string
	if err := json.Unmarshal(data, &entries); err != nil {
		return stellar.Code{}, err
	}
	return stellar.FindCode(ctx, func(_ context.Context, key string) (string, error) {
		if entry, ok := entries[key]; ok {
			return entry, nil
		}
		return "", stellar.ErrNotFound
	}, id)
}

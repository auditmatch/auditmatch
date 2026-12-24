// Package sample holds invented audits and saved network answers, so that a new
// contributor can run the whole tool offline and always see the same result.
package sample

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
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

// Reader answers from data/rpc/<contract hex>.json. The files have the same
// form as a real server's answer, so the real decoder is used on them.
type Reader struct{}

// CodeHash implements matcher.Reader. A missing file means "no contract".
func (Reader) CodeHash(_ context.Context, _ string, id stellar.ContractID) (string, error) {
	data, err := files.ReadFile(fmt.Sprintf("data/rpc/%x.json", id[:]))
	if errors.Is(err, fs.ErrNotExist) {
		return "", stellar.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	var entries stellar.Entries
	if err := json.Unmarshal(data, &entries); err != nil {
		return "", err
	}
	return entries.CodeHash(id)
}

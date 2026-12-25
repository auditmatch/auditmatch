// Package rebuilds knows contract code that somebody compiled again from public
// source. If the hash is equal, the source is proven, byte for byte. That says
// nothing about an audit.
package rebuilds

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Source is the public place that running code was compiled from.
type Source struct {
	Repository string `json:"repository"`
	Commit     string `json:"commit"`
	Path       string `json:"path"`
	// Recipe is the name of the file that shows how to repeat the rebuild.
	Recipe string `json:"recipe"`
}

// Known maps the hash of compiled code to its sources.
type Known map[string][]Source

type recipe struct {
	Repository string `json:"repository"`
	Commit     string `json:"commit"`
	Contracts  []struct {
		Path     string `json:"path"`
		Expected string `json:"expected"`
	} `json:"contracts"`
}

var (
	repository = regexp.MustCompile(`^https://github\.com/[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`)
	commit     = regexp.MustCompile(`^[0-9a-f]{40}$`)
	hash       = regexp.MustCompile(`^[0-9a-f]{64}$`)
	folder     = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*(/[A-Za-z0-9_-][A-Za-z0-9._-]*)*$`)
)

// Load reads every recipe in a folder of github.com/auditmatch/audit-links. A
// folder without any is an error, because a wrong path would otherwise look as
// if no source were known.
func Load(dir string) (Known, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s has no rebuild recipes", dir)
	}
	known := Known{}
	for _, path := range files {
		if err := known.read(path); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	return known, nil
}

func (k Known) read(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 1<<20))
	if err != nil {
		return err
	}
	var r recipe
	// Other fields say how to compile. They are checked by audit-links.
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&r); err != nil {
		return err
	}

	// These values become links, so only plain ones are accepted.
	var errs []error
	if !repository.MatchString(r.Repository) {
		errs = append(errs, errors.New("repository must look like https://github.com/owner/name"))
	}
	if !commit.MatchString(r.Commit) {
		errs = append(errs, errors.New("commit must be the full 40 characters"))
	}
	if len(r.Contracts) == 0 {
		errs = append(errs, errors.New("contracts is empty"))
	}
	for _, c := range r.Contracts {
		if !folder.MatchString(c.Path) {
			errs = append(errs, fmt.Errorf("path %q must be a folder in the repository", c.Path))
		}
		if !hash.MatchString(c.Expected) {
			errs = append(errs, fmt.Errorf("%s: expected must be 64 hex characters", c.Path))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	for _, c := range r.Contracts {
		k[c.Expected] = append(k[c.Expected], Source{r.Repository, r.Commit, c.Path, filepath.Base(path)})
	}
	return nil
}

// Find gives the sources of running code. Code that could not be read has none.
func (k Known) Find(liveHash string) []Source {
	return slices.Clone(k[strings.ToLower(liveHash)])
}

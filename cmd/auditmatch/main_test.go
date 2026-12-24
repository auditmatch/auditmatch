package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/auditmatch/auditmatch/internal/matcher"
)

func exec(args ...string) (int, string) {
	var out, errOut bytes.Buffer
	code := run(context.Background(), args, &out, &errOut)
	return code, out.String()
}

func TestSampleShowsEveryResult(t *testing.T) {
	code, out := exec("check", "--sample", "--json")
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	var findings []matcher.Finding
	if err := json.Unmarshal([]byte(out), &findings); err != nil {
		t.Fatal(err)
	}
	want := []matcher.Result{matcher.Same, matcher.Changed, matcher.Unknown, matcher.Same}
	if len(findings) != len(want) {
		t.Fatalf("got %d findings", len(findings))
	}
	for i := range want {
		if findings[i].Result != want[i] {
			t.Errorf("finding %d = %q, want %q", i, findings[i].Result, want[i])
		}
	}
	if findings[3].ManagedBy == "" {
		t.Error("the report does not say that another contract manages the code")
	}
}

func TestExitCodes(t *testing.T) {
	broken := filepath.Join(t.TempDir(), "broken.json")
	if err := os.WriteFile(broken, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{}, {"nonsense"}, {"check"}, {"check", "--sample", "x.json"},
		{"check", "missing.json"}, {"check", broken}, {"hash"}, {"hash", "C123"},
	} {
		if code, _ := exec(args...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}

	f := func(rs ...matcher.Result) (out []matcher.Finding) {
		for _, r := range rs {
			out = append(out, matcher.Finding{Result: r})
		}
		return out
	}
	for want, findings := range map[int][]matcher.Finding{
		0: f(matcher.Same),
		1: f(matcher.Unknown, matcher.Changed),
		2: f(matcher.Unknown, matcher.Same),
	} {
		if got := exitCode(findings); got != want {
			t.Errorf("exitCode(%v) = %d, want %d", findings, got, want)
		}
	}
}

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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

func TestRebuildsNameTheSourceAndNothingElse(t *testing.T) {
	_, plain := exec("check", "--sample", "--json")
	var before []matcher.Finding
	if err := json.Unmarshal([]byte(plain), &before); err != nil {
		t.Fatal(err)
	}
	// The sample contract whose code was changed.
	recipe := `{"repository":"https://github.com/example/exchange","commit":"` + strings.Repeat("ab", 20) +
		`","contracts":[{"path":"contracts/pool","expected":"` + before[1].LiveHash + `"}]}`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "exchange.json"), []byte(recipe), 0o600); err != nil {
		t.Fatal(err)
	}

	code, out := exec("check", "--sample", "--json", "--rebuilds", dir)
	var after []matcher.Finding
	if err := json.Unmarshal([]byte(out), &after); err != nil {
		t.Fatal(err)
	}
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	for i := range after {
		if after[i].Result != before[i].Result || after[i].Reason != before[i].Reason {
			t.Errorf("finding %d: a known source changed the result", i)
		}
		if got := len(after[i].Sources); (got == 1) != (i == 1) {
			t.Errorf("finding %d has %d sources", i, got)
		}
	}
	if strings.Contains(plain, "sources") {
		t.Error("the output changed without --rebuilds")
	}

	if _, text := exec("check", "--sample", "--rebuilds", dir); !strings.Contains(text, "this is not an audit") ||
		!strings.Contains(text, "https://github.com/example/exchange/tree/"+strings.Repeat("ab", 20)+"/contracts/pool") {
		t.Errorf("the text report does not name the source:\n%s", text)
	}
	if code, _ := exec("check", "--sample", "--rebuilds", filepath.Join(dir, "missing")); code != 2 {
		t.Errorf("a missing folder gives exit code %d", code)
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

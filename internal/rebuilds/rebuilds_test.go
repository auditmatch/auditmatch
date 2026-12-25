package rebuilds

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	hashA = "5db738b05d9148128a240b0e2c1cb935c2805192bf98a579421aacda364c8dae"
	good  = `{"repository":"https://github.com/soroswap/core","commit":"42483fc4c1fc65d1a64b4b460383a3d937cf45e7",
		"rust":"1.75.0","contracts":[{"path":"contracts/factory","wasm":"soroswap_factory","expected":"` + hashA + `"}]}`
)

func write(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestFind(t *testing.T) {
	known, err := Load(write(t, map[string]string{"a.json": good, "b.json": good, "README.md": "not a recipe"}))
	if err != nil {
		t.Fatal(err)
	}
	got := known.Find(strings.ToUpper(hashA))
	if len(got) != 2 || got[0].Recipe != "a.json" || got[1].Recipe != "b.json" {
		t.Fatalf("a hash in two recipes gives %+v", got)
	}
	if got[0].Path != "contracts/factory" || got[0].Commit != "42483fc4c1fc65d1a64b4b460383a3d937cf45e7" {
		t.Errorf("got %+v", got[0])
	}
	for _, other := range []string{"", strings.Repeat("0", 64)} {
		if known.Find(other) != nil {
			t.Errorf("%q has a source", other)
		}
	}
	if (Known)(nil).Find(hashA) != nil {
		t.Error("no recipes, but a source")
	}
}

func TestLoadRefuses(t *testing.T) {
	for name, text := range map[string]string{
		"not JSON":        "{",
		"another host":    strings.Replace(good, "github.com", "github.com.example.org", 1),
		"no https":        strings.Replace(good, "https", "javascript", 1),
		"a branch":        strings.Replace(good, "42483fc4c1fc65d1a64b4b460383a3d937cf45e7", "main", 1),
		"outside":         strings.Replace(good, "contracts/factory", "../../other", 1),
		"a short hash":    strings.Replace(good, hashA, hashA[:10], 1),
		"no contracts":    `{"repository":"https://github.com/soroswap/core","commit":"42483fc4c1fc65d1a64b4b460383a3d937cf45e7"}`,
		"an odd address":  strings.Replace(good, "soroswap/core", `soroswap/core\"><b>`, 1),
		"a query in path": strings.Replace(good, "contracts/factory", "contracts?x=1", 1),
	} {
		if _, err := Load(write(t, map[string]string{"a.json": good, "b.json": text})); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if _, err := Load(t.TempDir()); err == nil {
		t.Error("a folder without recipes was accepted")
	}
}

package stellar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// These values were made with the official Python stellar-sdk 17.1.0, so they
// check this package against a separate implementation.
const (
	testID    = "CCNAJD6DVLY3R7Q652ATBGDBNGVRYMQCUZH6ICBX2CUQH5YE2VAOLIFX"
	testHex   = "9a048fc3aaf1b8fe1eee8130986169ab1c3202a64fe40837d0a903f704d540e5"
	testKey   = "AAAABgAAAAGaBI/DqvG4/h7ugTCYYWmrHDICpk/kCDfQqQP3BNVA5QAAABQAAAAB"
	testHash  = "780bbc9d76c8dc170fd0f43d0400ee74ee654dae78bc25a3806b72aef65fbcb3"
	testWasm  = "AAAABgAAAAAAAAABmgSPw6rxuP4e7oEwmGFpqxwyAqZP5Ag30KkD9wTVQOUAAAAUAAAAAQAAABMAAAAAeAu8nXbI3BcP0PQ9BADudO5lTa54vCWjgGtyrvZfvLMAAAABAAAAAQAAAAMAAAABAAAAAwAAAAI="
	testAsset = "AAAABgAAAAAAAAABmgSPw6rxuP4e7oEwmGFpqxwyAqZP5Ag30KkD9wTVQOUAAAAUAAAAAQAAABMAAAABAAAAAQAAAAEAAAADAAAAAQAAAAMAAAAC"
)

func mustID(t *testing.T) ContractID {
	t.Helper()
	id, err := ParseContractID(testID)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestParseContractID(t *testing.T) {
	if got := fmt.Sprintf("%x", mustID(t)); got != testHex {
		t.Errorf("got %s", got)
	}
	for name, s := range map[string]string{
		"empty":           "",
		"one letter typo": strings.Replace(testID, "CCNA", "CCNB", 1),
		"too short":       testID[:55],
		"account address": "GAAZI4TCR3TY5OJHCTJC2A4QSY6CJWJH5IAJTGKIN2ER7LBNVKOCCWN7",
	} {
		if _, err := ParseContractID(s); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestXDRMatchesOfficialSDK(t *testing.T) {
	id := mustID(t)
	if got := instanceKey(id); got != testKey {
		t.Errorf("key = %s", got)
	}
	if got, err := wasmHash(id, testWasm); got != testHash || err != nil {
		t.Errorf("hash = %s, %v", got, err)
	}
	if _, err := wasmHash(id, testAsset); !errors.Is(err, ErrNoWasm) {
		t.Errorf("asset contract: %v", err)
	}
}

func TestWasmHashRefusesBadEntries(t *testing.T) {
	id := mustID(t)
	for name, entry := range map[string]string{
		"not base64":  "***",
		"empty":       "",
		"cut short":   testWasm[:120],
		"another key": testKey,
	} {
		if hash, err := wasmHash(id, entry); err == nil {
			t.Errorf("%s gave %q", name, hash)
		}
	}
	other := id
	other[0]++
	if _, err := wasmHash(other, testWasm); err == nil {
		t.Error("accepted an entry that belongs to a different contract")
	}
}

// rpc is a server that gives a fixed result, or an error, for each method.
func rpc(t *testing.T, results map[string]string) Client {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Method string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		answer, ok := results[req.Method]
		if !ok {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		fmt.Fprint(w, answer)
	}))
	t.Cleanup(s.Close)
	return Client{RPCURL: s.URL}
}

func TestCodeHash(t *testing.T) {
	const (
		testnet = `{"result":{"passphrase":"Test SDF Network ; September 2015"}}`
		mainnet = `{"result":{"passphrase":"Public Global Stellar Network ; September 2015"}}`
	)
	found := `{"result":{"entries":[{"xdr":"` + testWasm + `"}]}}`
	tests := []struct {
		name    string
		network string
		entries string
		want    string
		is      error
	}{
		{"found", testnet, found, testHash, nil},
		{"no contract", testnet, `{"result":{"entries":[]}}`, "", ErrNotFound},
		{"wrong network", mainnet, found, "", nil},
		{"server error", testnet, `{"error":{"message":"busy"}}`, "", nil},
		{"rate limit", testnet, "", "", nil},
		{"empty answer", testnet, `{}`, "", nil},
		{"not json", testnet, `<html>`, "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := map[string]string{"getNetwork": tt.network}
			if tt.entries != "" {
				results["getLedgerEntries"] = tt.entries
			}
			got, err := rpc(t, results).CodeHash(context.Background(), "testnet", mustID(t))
			if got != tt.want || (err == nil) != (tt.want != "") {
				t.Fatalf("got %q, %v", got, err)
			}
			// Only a real "no contract" answer may say so.
			if errors.Is(err, ErrNotFound) != (tt.is == ErrNotFound) {
				t.Errorf("error = %v", err)
			}
		})
	}
}

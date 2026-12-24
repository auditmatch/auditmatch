package stellar

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// Network is a Stellar network and a public server that can read it.
type Network struct {
	Passphrase string
	RPCURL     string
}

// Networks lists the networks a record may name.
var Networks = map[string]Network{
	"mainnet": {"Public Global Stellar Network ; September 2015", "https://mainnet.sorobanrpc.com"},
	"testnet": {"Test SDF Network ; September 2015", "https://soroban-testnet.stellar.org"},
}

// ErrNotFound means the network has no live contract at the address. It may
// never have existed, or its data may have been archived.
var ErrNotFound = errors.New("no live contract was found at this address")

// Client reads from the server for each network. RPCURL replaces the default
// server for every network, for people who run or pay for their own.
type Client struct {
	RPCURL string
	HTTP   *http.Client
}

// CodeHash returns the hash of the code that the contract runs now.
func (c Client) CodeHash(ctx context.Context, network string, id ContractID) (string, error) {
	n, ok := Networks[network]
	if !ok {
		return "", fmt.Errorf("unknown network %q", network)
	}
	url := n.RPCURL
	if c.RPCURL != "" {
		url = c.RPCURL
	}

	// Asking the wrong network would give a confident wrong answer, so the
	// server has to say which network it serves first.
	var info struct {
		Passphrase string `json:"passphrase"`
	}
	if err := c.call(ctx, url, "getNetwork", nil, &info); err != nil {
		return "", err
	}
	if info.Passphrase != n.Passphrase {
		return "", fmt.Errorf("the server at %s does not serve %s", url, network)
	}

	var entries Entries
	params := map[string]any{"keys": []string{instanceKey(id)}}
	if err := c.call(ctx, url, "getLedgerEntries", params, &entries); err != nil {
		return "", err
	}
	return entries.CodeHash(id)
}

// Entries is the answer to getLedgerEntries.
type Entries struct {
	Entries []struct {
		XDR string `json:"xdr"`
	} `json:"entries"`
}

// CodeHash finds the contract's code hash in the answer.
func (e Entries) CodeHash(id ContractID) (string, error) {
	switch len(e.Entries) {
	case 0:
		return "", ErrNotFound
	case 1:
		return wasmHash(id, e.Entries[0].XDR)
	default:
		return "", fmt.Errorf("asked for one ledger entry and got %d", len(e.Entries))
	}
}

func (c Client) call(ctx context.Context, url, method string, params, result any) error {
	request := map[string]any{"jsonrpc": "2.0", "id": 1, "method": method}
	if params != nil {
		request["params"] = params
	}
	body, err := json.Marshal(request)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: server answered %s", method, resp.Status)
	}

	var answer struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&answer); err != nil {
		return fmt.Errorf("%s: read answer: %w", method, err)
	}
	if answer.Error != nil {
		return fmt.Errorf("%s: %s", method, answer.Error.Message)
	}
	// Without this check an empty answer would look like "no contract".
	if len(answer.Result) == 0 || string(answer.Result) == "null" {
		return fmt.Errorf("%s: the answer has no result", method)
	}
	if err := json.Unmarshal(answer.Result, result); err != nil {
		return fmt.Errorf("%s: read result: %w", method, err)
	}
	return nil
}

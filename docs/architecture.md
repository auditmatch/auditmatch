# Architecture

`auditmatch` answers one question: is the code that runs now the code that was audited? This page shows how, for people who want to change it.

## One check from start to end

```mermaid
sequenceDiagram
    participant C as cmd/auditmatch
    participant L as links
    participant M as matcher
    participant S as stellar
    participant R as report
    C->>L: Parse(file)
    L-->>C: Record, or every problem at once
    C->>M: Check(record)
    M->>S: Code(network, contract)
    S-->>M: hash of the running code, or an error
    M->>M: Compare, without the network
    M-->>C: Finding
    C->>R: Text or JSON
```

## The parts

| Package | Main types and functions | May use the network |
|---|---|---|
| `internal/links` | `Record`, `Parse`, `Validate` | No |
| `internal/stellar` | `Client.Code`, `FindCode`, `ParseContractID` | Yes, to read only |
| `internal/matcher` | `Check`, `Compare`, `Finding`, `Result` | Only through its `Reader` interface |
| `internal/rebuilds` | `Load`, `Known.Find`, `Source` | No |
| `internal/report` | `Text`, `JSON` | No |
| `internal/sample` | `Records`, `Reader` | No |

`matcher.Reader` is the seam between the decision and the network. The real client and the offline sample both implement it, so a test never needs Stellar.

`FindCode` takes a function that fetches one ledger entry. It does not know about HTTP, which is why the steps for contracts managed by another contract can be tested with saved entries.

## When something fails

| What happened | Result |
|---|---|
| The server did not answer, or serves a different network | `unknown`, with the error |
| The contract was not found, or runs no Wasm code | `unknown` |
| The record has no audited hash | `unknown` |
| A rebuild recipe is broken, or the folder has none | Nothing is checked, and the file is named |
| The record itself is broken | The file is refused and every problem is listed |

Exit codes: `0` every contract runs its audited code, `1` at least one changed, `2` wrong usage or at least one unknown.

## What must stay true

- Only `matcher.Compare` decides what the tool says about a contract.
- A failed lookup can never give "same code".
- A known public source never changes the result. It is not an audit.
- "Same code" does not mean safe, and "changed" does not mean dangerous. The texts must keep saying so.
- Nothing in this repository writes to the network or needs a key.

## Where to change things

| Task | Files |
|---|---|
| Add a field to a record | `internal/links/links.go`, then the examples in [audit-links](https://github.com/auditmatch/audit-links) |
| Add a network | `Networks` in `internal/stellar/client.go` |
| Understand another kind of ledger entry | `internal/stellar/xdr.go` and `code.go`, with a saved entry as a test |
| Add an output format | `internal/report`, then a flag in `cmd/auditmatch/main.go` |
| Add an audit | Not here. Use [audit-links](https://github.com/auditmatch/audit-links) |

## Before you change a rule

The sections "What must stay true" and "When something fails" describe promises to users. If your change breaks one of them, open an issue first so that we can discuss it.

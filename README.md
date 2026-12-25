# auditmatch

**Shows whether the Stellar contract running today is the same code that was audited.**

[![CI](https://github.com/auditmatch/auditmatch/actions/workflows/ci.yml/badge.svg)](https://github.com/auditmatch/auditmatch/actions/workflows/ci.yml) [![Malware check](https://github.com/auditmatch/auditmatch/actions/workflows/malware.yml/badge.svg)](https://github.com/auditmatch/auditmatch/actions/workflows/malware.yml) ![Status](https://img.shields.io/badge/status-early%20version-yellow.svg) [![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

> **Status:** the first version compares one contract with one audit record from the command line. [audit-links](https://github.com/auditmatch/audit-links) holds five real audits, but their reports do not say which code hash was audited, so all five answers are still "unknown". For the Soroswap factory and router we have [proven which public source code runs](https://github.com/auditmatch/audit-links/tree/main/rebuilds), byte for byte. The results are online at **[auditmatch.github.io/web](https://auditmatch.github.io/web/)**, renewed every day. There is no history or alert yet.

## Contents

[Problem](#the-problem) · [Solution](#the-solution) · [Quick start](#quick-start) · [How it works](#how-it-works) · [Results](#what-the-results-mean) · [Roadmap](#roadmap) · [Contributing](#contributing)

## The problem

People see "audited" and trust a contract. But an audit covers one version of the code. If the contract is upgraded the next day, the word stays on the website while the code underneath is different.

- One study of attacks in the first half of 2026 put [94.4% of losses at audited victims](https://ack3.ai/research/defi-hacks-h1-2026/ack3-h1-2026-research-brief.pdf) outside what the audit had covered. The study is about crypto in general, not only Stellar.
- When we checked the [Stellar Security Portal](https://stellarsecurityportal.com) on 24 December 2026, it returned 88 audit records. None included a contract address or a code fingerprint, so nobody could tell from them which live contract had been audited.

## The solution

Every contract on Stellar has a fingerprint: the SHA-256 hash of its code. If one byte changes, the fingerprint changes. `auditmatch` compares two fingerprints:

1. the one that was audited
2. the one running now

It then says "same code", "changed since audit" or "unknown", and shows the evidence.

The same fingerprint will give a second feature almost for free: **finding copies**. Contracts with the same fingerprint run identical code, so a flaw found in one affects all of them.

## Who it is for

| Person | Question it answers |
|---|---|
| User | Is the contract I am about to use the one that was audited? |
| Wallet or explorer | Can I show an honest audit label? |
| Auditor | Which contracts still run the code I reviewed? |
| Project team | Did our last upgrade leave our audit out of date? |

## Quick start

You need [Go](https://go.dev/dl/) 1.25 or newer. No account or key is needed.

```bash
git clone https://github.com/auditmatch/auditmatch
cd auditmatch
go run ./cmd/auditmatch check --sample
```

`--sample` uses invented audits and saved network answers, so it works offline and always prints the same thing. Part of the output:

```text
Example Exchange: changed since audit
  the running code is not the audited code, so the audit does not cover it
  contract  CBV4GFWP2EEDEQF2GRO37VSUCFJCHULERWZ7UCEQFMLBEMRO2UZBRLH5 (testnet)
  audited   1bed931781c2e9e229f0b42a86a0d39c3d4dbcd3d172aaa873f49d7090dc524b (stated in report)
  running   5d856e0c00fc24504418cf4e864c8bd9f282cf105674195dbde4ea1b29d25ce5
  audit     Example Security, 2026-05-01, https://example.org/audit.pdf
```

### Commands

| Command | What it does |
|---|---|
| `auditmatch check <record.json>...` | Compares audits with the code running now |
| `auditmatch hash <contract>` | Prints the fingerprint of the running code |

Add `--json` to `check` for output another program can read. Add `--rebuilds ../audit-links/rebuilds` to `check` to see which public source the running code was compiled from, if somebody has [proven it](https://github.com/auditmatch/audit-links/tree/main/rebuilds). Add `--network testnet` to `hash` for testnet. Both use a public server; `--rpc-url` chooses another. Flags go before file names and addresses.

A record is one small JSON file. See [the samples](internal/sample/data/records) for examples and [audit-links](https://github.com/auditmatch/audit-links) for the meaning of each field.

### Exit codes

| Code | Meaning |
|---|---|
| 0 | Finished; every contract runs its audited code |
| 1 | At least one contract changed since its audit |
| 2 | Wrong usage, or at least one answer is unknown |

## How it works

```mermaid
flowchart LR
    A[Audit report] -->|a person records the link| B[audit-links<br/>contract, audited fingerprint, source]
    C[Stellar network] -->|read only| D[stellar<br/>current fingerprint]
    B --> E[matcher<br/>compare]
    D --> E
    E --> F[same code]
    E --> G[changed since audit]
    E --> H[unknown]
```

| Part | Job | Uses the network? |
|---|---|---|
| `links` | Load an audit record and refuse a broken one | No |
| `stellar` | Find the fingerprint of the code a contract runs now | Yes, read only |
| `matcher` | Compare, and choose one result with its reason | No |
| `rebuilds` | Name the public source of the running code, if it is proven | No |
| `report` | Print text or JSON | No |
| `sample` | Invented audits and saved answers | No |

### Decisions and why

- **Compare fingerprints, not source code.** It is exact and cheap. The cost is that a harmless change also counts as a change, which is why we say "changed" and never "unsafe".
- **People record the links.** Reading a contract address out of a PDF by machine would create wrong answers that look official. Each record needs a source and a review.
- **The network is a setting.** The tool asks the server which network it serves before trusting it, because an answer from the wrong network would look convincing and be wrong. It only reads, so it never needs a key or real money.
- **No dependencies.** The tool needs one small piece of Stellar's binary format, so that piece is written out in `internal/stellar/xdr.go` and tested against values from the official Python SDK. If the tool needs much more of the format later, using the official Go SDK will be the better choice.

## Code that another contract controls

Since Protocol 28, a contract can run whatever code *another* contract points to ([CAP-85](https://github.com/stellar/stellar-protocol/blob/master/core/cap-0085.md)). Many contracts can then be upgraded at once, and none of them appears to change.

`auditmatch` follows the pointer, compares the code that really runs, and adds a note:

```text
Example Vault: same code
  ...
  note      another contract can replace this code: CDDDA5VOSEV55FIQCGYMV6JWOGMB55CPXRTNFBR7J4XLETYFYLX7N7QP
```

For such a contract, "same code" can stop being true at any moment through a change made somewhere else.

## What the results mean

| Result | Meaning | It does not mean |
|---|---|---|
| same code | The live fingerprint equals the audited one | That the contract is safe |
| changed since audit | The live code differs from the audited code | That the contract is dangerous |
| unknown | A link, a fingerprint or an answer is missing | That something is wrong |

A known public source is shown next to the result and never changes it. It proves which code runs, and says nothing about whether anybody audited it.

Contract settings and stored data can also change how a contract behaves. This tool compares code only.

## What works and what does not

| Works now | Not yet |
|---|---|
| Checking one or more records, including five real ones | Real records that prove which code was audited |
| All three results, with reasons | Groups of contracts with identical code |
| Mainnet and testnet, read only, including code managed by another contract | History, and a warning when code changes |
| The public source of the running code, where a rebuild proves it | Rebuilds of more contracts |
| Offline sample data | Telling an archived contract from one that never existed |

## Project structure

```text
cmd/auditmatch/      command line and exit codes
internal/links/      audit records and their checks
internal/stellar/    contract addresses, network answers, code hash
internal/matcher/    the comparison
internal/rebuilds/   code that was compiled again from public source
internal/report/     text and JSON
internal/sample/     invented audits and saved answers
```

[docs/architecture.md](docs/architecture.md) explains how the parts work together, what happens when something fails, and which files to change for common tasks.

## Tests

```bash
go vet ./...
go test -race ./...
```

Tests use saved data and local fake servers. They never contact Stellar. On `main`, GitHub also reads two real mainnet contracts to check that the tool still understands the network.

## Roadmap

| Stage | Work |
|---|---|
| 1. One contract (done) | Compare one record with one contract |
| 2. Real data (next) | Prove which code the first five real audits covered |
| 3. Copies | Group contracts with identical code |
| 4. Over time | History of changes and a warning when audited code changes |
| 5. For everyone | [Website](https://github.com/auditmatch/web) and a label other sites can show |

Finding contracts that are *almost* the same is a research problem. It is not planned for now.

## Similar work

- [Report Card](https://github.com/Hovibby/REPORT-CARD) relies on auditors submitting their results.
- [SoroSentinel](https://github.com/SoroSentinel/Sorosentinel-intel) plans to match similar code later.

If you know of another project that does this, please open an issue. We would rather work together than repeat it.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) first. In short: pick an open issue, say you are taking it, keep the pull request to that one issue, and include a test.

We plan to apply to the [Stellar Wave on Drips](https://www.drips.network/wave/stellar), where contributors earn points for finished issues. **This repository is not listed there yet.** Until it is, contributions are welcome but earn no Drips points.

## Security

Please do not open a public issue about a security problem. [SECURITY.md](SECURITY.md) explains what to do.

## Related projects

This is one of six open-source projects that help people check whether the Stellar software they depend on is safe. Each one works alone.

| Project | Problem it looks at |
|---|---|
| [impostorwatch](https://github.com/impostorwatch/impostorwatch) | Fake packages that imitate official ones |
| [domainwarden](https://github.com/domainwarden/domainwarden) | Project websites taken over by attackers |
| [forkready](https://github.com/forkready/forkready) | Apps that break when the network upgrades |
| [ledgersentry](https://github.com/ledgersentry/ledgersentry) | Ledger data that no longer adds up |
| [contractcontact](https://github.com/contractcontact/contractcontact) | Contracts with no way to reach their owner |

## License

[Apache License 2.0](LICENSE)

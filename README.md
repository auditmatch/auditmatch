# auditmatch

**Shows whether the Stellar contract running today is the same code that was audited.**

![Status](https://img.shields.io/badge/status-design%20stage-orange.svg) [![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

> **Status:** design stage. There is no working code yet. This page describes what we are building and what the first version must do.

## Contents

[Problem](#the-problem) · [Solution](#the-solution) · [How it will work](#how-it-will-work) · [Results](#what-the-results-will-mean) · [Try it by hand](#try-the-idea-by-hand) · [Roadmap](#roadmap) · [Contributing](#contributing)

## The problem

People see "audited" and trust a contract. But an audit covers one version of the code. If the contract is upgraded the next day, the word stays on the website while the code underneath is different.

- One study of attacks in the first half of 2026 put [94.4% of losses at audited victims](https://ack3.ai/research/defi-hacks-h1-2026/ack3-h1-2026-research-brief.pdf) outside what the audit had covered. The study is about crypto in general, not only Stellar.
- When we checked the [Stellar Security Portal](https://stellarsecurityportal.com) on 24 December 2026, it returned 88 audit records. None included a contract address or a code fingerprint, so nobody could tell from them which live contract had been audited.

## The solution

Every contract on Stellar has a fingerprint: the SHA-256 hash of its code. If one byte changes, the fingerprint changes. `auditmatch` will compare two fingerprints:

1. the one that was audited
2. the one running now

It will then say "same code", "changed since audit" or "unknown", and show the evidence.

The same fingerprint gives a second feature almost for free: **finding copies**. Contracts with the same fingerprint run identical code, so a flaw found in one affects all of them.

## Who it is for

| Person | Question it answers |
|---|---|
| User | Is the contract I am about to use the one that was audited? |
| Wallet or explorer | Can I show an honest audit label? |
| Auditor | Which contracts still run the code I reviewed? |
| Project team | Did our last upgrade leave our audit out of date? |

## How it will work

```mermaid
flowchart LR
    A[Audit report] -->|a person records the link| B[audit-links<br/>contract, audited fingerprint, source]
    C[Stellar network] -->|read only| D[reader<br/>current fingerprint]
    B --> E[matcher<br/>compare]
    D --> E
    E --> F[same code]
    E --> G[changed since audit]
    E --> H[unknown]
```

| Part | Job | Input | Output |
|---|---|---|---|
| `links` | Load and check audit records | Files from [audit-links](https://github.com/auditmatch/audit-links) | Valid records or a clear error |
| `reader` | Find the code a contract runs now | Contract address, network | Current fingerprint |
| `matcher` | Compare, without using the network | Audited and current fingerprints | One result with its reason |
| `copies` | Group contracts by fingerprint | Many fingerprints | Contracts running identical code |
| `report` | Print the answer | Results | Text or JSON |

### Decisions and why

- **Compare fingerprints, not source code.** It is exact and cheap. The cost is that a harmless change also counts as a change, which is why we say "changed" and never "unsafe".
- **People record the links.** Reading a contract address out of a PDF by machine would create wrong answers that look official. Each record needs a source and a review.
- **The network is a setting.** Tests use testnet or saved data. The tool only reads, so it never needs a key or real money.

## What the results will mean

| Result | Meaning | It does not mean |
|---|---|---|
| same code | The live fingerprint equals the audited one | That the contract is safe |
| changed since audit | The live code differs from the audited code | That the contract is dangerous |
| unknown | A link, a fingerprint or an answer is missing | That something is wrong |

Contract settings and stored data can also change how a contract behaves. This tool compares code only.

## Try the idea by hand

With the [Stellar CLI](https://developers.stellar.org/docs/tools/cli) you can already see a live fingerprint. Replace `<CONTRACT_ID>` with a contract address:

```bash
stellar contract info hash --contract-id <CONTRACT_ID> --network mainnet
```

Compare the result with the hash in the audit report. If the report has no hash, you have just met the problem this project exists for.

## First version

It is finished when all of these are true:

- [ ] One command checks one contract against one audit record.
- [ ] All three results are covered by tests that use saved data.
- [ ] A network failure gives "unknown", never "same code".
- [ ] Five real audits are linked by hand, each with its source.
- [ ] A newcomer can run it from this README in 15 minutes.

Planned layout:

```text
cmd/auditmatch/      command line
internal/links/      load and check audit records
internal/reader/     read current code from the network
internal/matcher/    compare fingerprints
internal/copies/     group identical contracts
internal/report/     text and JSON
testdata/            saved network answers
```

Planned language: Go, because the result is one file that runs anywhere and many Stellar services already use it.

## Roadmap

| Stage | Work |
|---|---|
| 1. One contract | Reader, matcher and three results |
| 2. Real data | Record format and the first five audits |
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

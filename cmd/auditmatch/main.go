// Command auditmatch shows whether a Stellar contract still runs the code that
// was audited.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/auditmatch/auditmatch/internal/links"
	"github.com/auditmatch/auditmatch/internal/matcher"
	"github.com/auditmatch/auditmatch/internal/rebuilds"
	"github.com/auditmatch/auditmatch/internal/report"
	"github.com/auditmatch/auditmatch/internal/sample"
	"github.com/auditmatch/auditmatch/internal/stellar"
)

const usage = `auditmatch shows whether a Stellar contract still runs the code that was audited.

Usage:
  auditmatch check [--json] [--rebuilds FOLDER] [--rpc-url URL] <record.json>...
                                                               compare audits with running code
  auditmatch check --sample [--json]                           try it with saved data, offline
  auditmatch hash [--network NAME] [--rpc-url URL] <contract>  print the hash of the running code

Flags go before file names and contract addresses.
  --sample   use invented audits and saved network answers
  --json     print JSON
  --rebuilds also name the public source of the running code, if a recipe in
             this folder proves it (see github.com/auditmatch/audit-links)
  --network  mainnet (default) or testnet
  --rpc-url  use this Stellar RPC server

Exit codes:
  0  finished; every contract runs its audited code
  1  at least one contract changed since its audit
  2  wrong usage, or at least one answer is unknown
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, usage) }
	rpcURL := flags.String("rpc-url", "", "Stellar RPC server")

	switch args[0] {
	case "check":
		useSample := flags.Bool("sample", false, "use saved data")
		asJSON := flags.Bool("json", false, "print JSON")
		folder := flags.String("rebuilds", "", "folder with rebuild recipes")
		if err := flags.Parse(args[1:]); err != nil {
			return 2
		}
		if *useSample == (flags.NArg() > 0) {
			fmt.Fprint(stderr, usage)
			return 2
		}
		var known rebuilds.Known
		if *folder != "" {
			var err error
			if known, err = rebuilds.Load(*folder); err != nil {
				fmt.Fprintln(stderr, err)
				return 2
			}
		}
		return check(ctx, client(*rpcURL), flags.Args(), *useSample, *asJSON, known, stdout, stderr)

	case "hash":
		network := flags.String("network", "mainnet", "mainnet or testnet")
		if err := flags.Parse(args[1:]); err != nil {
			return 2
		}
		if flags.NArg() != 1 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		id, err := stellar.ParseContractID(flags.Arg(0))
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		code, err := client(*rpcURL).Code(ctx, *network, id)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, code.Hash)
		if code.ManagedBy != "" {
			// On stderr, so that stdout holds only the hash.
			fmt.Fprintf(stderr, "Another contract can replace this code: %s\n", code.ManagedBy)
		}
		return 0

	default:
		fmt.Fprint(stderr, usage)
		return 2
	}
}

func client(rpcURL string) stellar.Client {
	return stellar.Client{RPCURL: rpcURL, HTTP: &http.Client{Timeout: 30 * time.Second}}
}

func check(ctx context.Context, reader matcher.Reader, paths []string, useSample, asJSON bool, known rebuilds.Known, stdout, stderr io.Writer) int {
	var records []links.Record
	if useSample {
		reader = sample.Reader{}
		var err error
		if records, err = sample.Records(); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
	for _, path := range paths {
		rec, err := load(path)
		if err != nil {
			fmt.Fprintf(stderr, "%s:\n%v\n", path, err)
			return 2
		}
		records = append(records, rec)
	}

	var findings []matcher.Finding
	for _, rec := range records {
		f := matcher.Check(ctx, reader, rec)
		f.Sources = known.Find(f.LiveHash)
		findings = append(findings, f)
	}
	print := report.Text
	if asJSON {
		print = report.JSON
	}
	if err := print(stdout, findings); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return exitCode(findings)
}

func load(path string) (links.Record, error) {
	f, err := os.Open(path)
	if err != nil {
		return links.Record{}, err
	}
	defer f.Close()
	return links.Parse(f)
}

// exitCode lets a CI job stop a release. A changed contract outranks an unknown
// one, because it is certain.
func exitCode(findings []matcher.Finding) int {
	code := 0
	for _, f := range findings {
		switch f.Result {
		case matcher.Changed:
			return 1
		case matcher.Unknown:
			code = 2
		}
	}
	return code
}

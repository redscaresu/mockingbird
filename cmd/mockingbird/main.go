// Command mockingbird generates a Docker mock + testcontainers-go module
// for any public HTTP API.
//
// S1 stub: the flag surface is wired so downstream consumers can integrate
// against the intended CLI shape, but every generation path returns
// "not yet implemented" until the matching slice lands:
//
//   --from-openapi  S2
//   --from-har      S6
//   --from-sdk      S7
//
// See docs/plans/mockingbird-arc-plan.md for the founding plan.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	fromOpenAPI := flag.String("from-openapi", "", "path to OpenAPI 2/3 spec (Swagger JSON/YAML or OpenAPI 3 YAML)")
	fromHAR := flag.String("from-har", "", "path to HAR capture (Chrome / mitmproxy / curl-har JSON)")
	fromSDK := flag.String("from-sdk", "", "path to an SDK source tree (Go only in S7; Python/JS deferred)")
	out := flag.String("out", "", "output directory; wiped and rewritten on every run")
	flag.Parse()

	if err := run(*fromOpenAPI, *fromHAR, *fromSDK, *out); err != nil {
		fmt.Fprintln(os.Stderr, "mockingbird:", err)
		os.Exit(1)
	}
}

func run(openAPIPath, harPath, sdkPath, outDir string) error {
	if openAPIPath == "" && harPath == "" && sdkPath == "" {
		return fmt.Errorf("at least one of --from-openapi, --from-har, --from-sdk is required")
	}
	if outDir == "" {
		return fmt.Errorf("--out is required")
	}

	// S2-S10 land the actual pipeline. S1 ships the flag contract only.
	switch {
	case openAPIPath != "":
		return fmt.Errorf("--from-openapi: not yet implemented (lands in S2)")
	case harPath != "":
		return fmt.Errorf("--from-har: not yet implemented (lands in S6)")
	case sdkPath != "":
		return fmt.Errorf("--from-sdk: not yet implemented (lands in S7)")
	}
	return fmt.Errorf("unreachable")
}

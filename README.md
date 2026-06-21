# mockingbird

[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25-blue.svg)](go.mod)

**Generate a Docker mock + `testcontainers-go` module for any public HTTP API.**

Point mockingbird at an OpenAPI spec, a recorded HTTP capture (HAR), or an
SDK client, and it emits:

- A self-contained **Docker image** that serves the API's wire shape locally.
- A **`testcontainers-go` module** your Go tests consume directly — `Start()`,
  `Endpoint()`, `Stop()`.
- An **auto-generated contract test suite** that pins every route, request
  shape, response shape, status code, and idempotency claim the source
  modality declares.

Sibling repos in the same family — each is a hand-built fake for one cloud;
mockingbird is the generator that extracts the pattern those four converged on:

- [mockway](https://github.com/redscaresu/mockway) — Scaleway mock (`:8080`)
- [fakegcp](https://github.com/redscaresu/fakegcp) — GCP mock (`:8081`)
- [fakeaws](https://github.com/redscaresu/fakeaws) — AWS mock (`:8082`)
- [fakegenesys](https://github.com/redscaresu/fakegenesys) — Genesys Cloud CCaaS mock (`:8083`)
- **mockingbird** — meta-mock generator (this repo)
- [infrafactory](https://github.com/redscaresu/infrafactory) — drives all five for deterministic OpenTofu generation validation.

## Status

**Pre-alpha — scaffold only.** S1 of the
[founding arc plan](docs/plans/mockingbird-arc-plan.md) ships the repo
layout, OSS-mature day-one files, and a CLI stub. Adapters (OpenAPI, HAR,
SDK), codegen, container build, and the gauntlet land across S2–S10.

The CLI accepts the eventual flag surface today and returns "not yet
implemented" — useful as a contract for downstream wiring while the
internals fill in.

## Quickstart (eventual; S10 target)

```bash
git clone https://github.com/redscaresu/mockingbird.git
cd mockingbird
go mod download
make install-hooks
make build

# Generate from an OpenAPI spec
./mockingbird --from-openapi ./examples/openapi/petstore/input/petstore.yaml \
              --out ./generated/petstore

# Build the emitted Docker image
docker build -t petstore-mock ./generated/petstore

# Use the emitted testcontainers-go module from a Go test
cd ./generated/petstore
go test ./...
```

See `examples/<modality>/<api>/` for the canonical input fixtures each
adapter consumes, and `examples/<tier>/` for the gauntlet integration
tests.

## Inputs

Mockingbird accepts three input modalities, used singly or combined:

| Modality | Flag | Status | What it captures best |
|---|---|---|---|
| **OpenAPI** (Swagger 2.0 / OpenAPI 3.x) | `--from-openapi <path>` | S2 | Routes, methods, schemas, status codes, auth shape. The authoritative source when present. |
| **HAR** (Chrome / mitmproxy / curl-har) | `--from-har <path>` | S6 | Observed request/response shapes, default values, undocumented headers, error bodies the spec lies about. Augments OpenAPI; doesn't override it. |
| **SDK** (Go AST; Python / JS deferred) | `--from-sdk <path>` | S7 | Client-side invariants the API itself doesn't enforce — idempotency keys, retry-after handling, pagination cursor extraction. |

When multiple `--from-*` flags are present, modalities reconcile in
**spec-first / capture-second / SDK-third** priority. Every augmentation
gets logged to `pitfalls/mockingbird-augment.yaml` as an audit trail —
"here's what the spec didn't tell us".

## Outputs

```
generated/<api>/
├── Dockerfile                  # multi-stage build; final image ~20MB
├── cmd/<api>mock/main.go       # the mock server entry point
├── handlers/                   # one file per resource
├── models/                     # request/response shapes
├── testcontainers/             # testcontainers-go wrapper
│   ├── container.go            # Container type with Start/Stop/Endpoint
│   └── container_test.go       # example usage
├── examples/                   # smoke tests against the running container
└── contract_test.go            # auto-generated 5-axis contract tests
```

Generated output is **write-once**: every `mockingbird` run wipes and
rewrites `--out <dir>`. To customise, vendor the output and edit
downstream. Two-way merge is explicitly out of scope.

## How it works

Three adapters → one in-memory IR → two emitters (Docker image, testcontainers
module). Codegen is deterministic for skeletons; an LLM augments
business-logic shapes (cascade deletes, state machines, default-value
synthesis). Verification is deterministic — contract tests walk the IR and
the emitted code mechanically. No LLM at runtime in mockingbird itself or in
the emitted mock; LLM lives only in the generate-time augmentation layer
behind `MOCKINGBIRD_ENABLE_LLM=1`.

See [`docs/plans/mockingbird-arc-plan.md`](docs/plans/mockingbird-arc-plan.md)
§ "Architectural commitments" for the full design rationale.

## Development

```bash
make test         # go test ./...
make test-race    # go test -race ./...
make test-short   # skips Docker + LLM tests
make vet          # go vet ./...
make build        # ./mockingbird
make install-hooks # gitleaks + go test pre-commit
```

CI runs the full suite. Pre-commit hook blocks accidental credentials
(gitleaks) and runs `go test ./...`.

## Contributing

See [`CONTRIBUTING.md`](CONTRIBUTING.md). AI agents: start with
[`AGENTS.md`](AGENTS.md) and the
[founding arc plan](docs/plans/mockingbird-arc-plan.md).

## License

[Apache-2.0](LICENSE). Same license as every sibling repo in the family.

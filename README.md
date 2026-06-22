# mockingbird

[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25-blue.svg)](go.mod)

**Generate *stateful* Docker mocks + `testcontainers-go` modules for HTTP APIs
where Prism falls down.**

Point mockingbird at an OpenAPI spec, a recorded HTTP capture (HAR), or an
SDK client, and it emits:

- A self-contained **Docker image** that serves the API's wire shape locally
  with **persistent state across requests** — POST a resource, GET it
  back, DELETE cascades.
- A **`testcontainers-go` module** your Go tests consume directly —
  `Start()`, `Endpoint()`, `Stop()`.
- An **auto-generated contract test suite** that pins every route, request
  shape, response shape, status code, idempotency claim, *and stateful
  round-trip behaviour* the source modality declares.

## Why not just use Prism?

If you only need static example responses from a complete OpenAPI spec,
**use Prism** — it's mature, free, and we don't compete on that case.

Mockingbird's wedge is the cases Prism can't handle:

- **Stateful CRUD round-trip.** POST `/x` → GET `/x/{id}` returns the
  *body you POSTed*, not the spec's example. Prism returns the example.
- **Cascade behaviour.** DELETE parent → child resources transition
  state correctly. Prism doesn't model FK relationships.
- **State machines.** POST `/jobs` then GET returns `pending` for 2s
  then `complete`. Prism returns the spec example on every call.
- **Default-value derivation.** Redis endpoint port defaults to `6379`
  if omitted. Prism doesn't synthesise defaults the spec doesn't
  explicitly declare.
- **APIs without specs.** HAR or SDK input. Prism is single-input
  OpenAPI.
- **Multi-modal reconciliation.** Same API described by *both* spec
  and HAR — undocumented headers, error shapes the spec lies about,
  default values the spec doesn't mention.

The four sibling fakes ([mockway](https://github.com/redscaresu/mockway) /
[fakegcp](https://github.com/redscaresu/fakegcp) /
[fakeaws](https://github.com/redscaresu/fakeaws) /
[fakegenesys](https://github.com/redscaresu/fakegenesys)) exist because
running Prism against the published Scaleway / GCP / AWS / Genesys specs
wouldn't have passed the Terraform provider validators that drive
[infrafactory](https://github.com/redscaresu/infrafactory). Those provider
validators require statefulness. Mockingbird generalises the hand-coded
pattern those four arrived at.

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
[founding arc plan](docs/plans/mockingbird-arc-plan.md) shipped the repo
layout, OSS-mature day-one files, and a CLI stub. S2 is the **kill-switch
slice** — IR + OpenAPI adapter + LLM stateful augmentation, end-to-end
against a small sibling-fake subset, with a stateful CRUD round-trip test
that Prism objectively fails. If S2 doesn't ship green, the arc gets
killed. S3–S10 deepen each layer and the gauntlet.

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

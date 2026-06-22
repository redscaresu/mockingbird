# mockingbird Agent Working Agreement

For AI coding agents. Human contributors: see `CONTRIBUTING.md`.

## Fresh-context checklist

If you're picking this repo up cold, read these in order before doing anything else:

1. This file (you're here).
2. `docs/plans/mockingbird-arc-plan.md` — the founding arc plan; explains why this repo exists, the three-inputs / one-IR / two-outputs commitment, the 10-slice table, and the gauntlet win condition.
3. The most recent slice PR description on the default branch — it's where the previous agent recorded "what I learned that wasn't in the plan".
4. Sibling repos when you need a pattern reference: [mockway](https://github.com/redscaresu/mockway), [fakegcp](https://github.com/redscaresu/fakegcp), [fakeaws](https://github.com/redscaresu/fakeaws), [fakegenesys](https://github.com/redscaresu/fakegenesys), [infrafactory](https://github.com/redscaresu/infrafactory).

## Mission

Mockingbird is a generator: given an OpenAPI spec, HAR capture, or SDK source tree, it emits a **stateful** runnable Docker mock + a `testcontainers-go` module. Single binary, LLM-augmented codegen, deterministic verification, write-once output.

**Mission line (do not erode across slices)**: *generate stateful mocks for HTTP APIs where Prism falls down — APIs with weak / no spec, or with business logic the spec can't express.* The four sibling fakes exist because Prism wasn't enough; mockingbird generalises the pattern those four converged on.

Default port for emitted mocks: `:9090` (configurable per-generation). Mockingbird itself is a CLI, not a server — no port.

### Why not Prism? — decision recap, do not relitigate

Reasonable people will ask "can't users just `npm i -g @stoplight/prism-cli` and get this for free?" For OpenAPI-only-stateless mocking, **yes, and that case is not in scope** — we defer to Prism and say so in the README. Mockingbird competes on:

- **Stateful CRUD round-trip** — POST then GET returns the *POSTed* body, not the spec example.
- **Cascade behaviour** — DELETE parent affects child resources.
- **State machines** — resources progress `pending → ready → terminated` over time.
- **Default-value derivation** — synthesised defaults the spec doesn't mention.
- **No-spec APIs** — HAR or SDK input.
- **Multi-modal reconciliation** — spec + HAR + SDK into one IR.

If a slice's framing fits "Prism but in Go", push back. That's not what this is. Recorded in arc plan § "Why not Prism?" as the canonical version.

## Architecture

Single binary, single CLI entry point, three input adapters → one IR → two emitters.

```
cmd/mockingbird/main.go              flag parsing, top-level dispatch
  └─ internal/adapter/
       openapi/        Swagger 2.0 + OpenAPI 3.x → IR (S2)
       har/            Chrome / mitmproxy / curl-har JSON → IR (S6)
       sdk/            Go AST walker; Python/JS deferred (S7)
  └─ internal/ir/
       ir.go           Route, Schema, AuthShape, PaginationShape, StateMachine
       golden_test.go  round-trip tests: adapter output ↔ canonical IR fixtures
  └─ internal/codegen/
       handlers.go     IR → Go handlers (chi router; deterministic, no LLM) (S3)
       container.go    IR + handlers → Dockerfile + multi-stage build (S4)
       testcontainers.go  IR → testcontainers-go Container wrapper (S5)
       augment.go      LLM-augmented business logic synthesis (S8)
  └─ internal/verify/
       contract.go     5-axis verifier (route / req-shape / resp-shape / status / idempotency) (S9)
  └─ pitfalls/
       mockingbird-codegen.yaml   auto-learned codegen failure patterns (S8)
       mockingbird-augment.yaml   per-augmentation audit trail (S6, S8)
  └─ examples/
       <modality>/<api>/{input,expected-ir,expected-handlers}/   round-trip fixtures
       <tier>/                                                    gauntlet integration tests (S10)
  └─ docs/
       plans/mockingbird-arc-plan.md   founding arc plan
       review-passes/passN.md          codex review pass log
```

Standing rule: anything emitted into a generated mock has to be derivable from the IR. If you find yourself wanting the codegen layer to invent a route the IR doesn't declare, fix the IR first.

## CLI surface (S1 stub; full impl by S10)

```
mockingbird --from-openapi spec.yaml --out ./generated/petstore
mockingbird --from-har    capture.har --out ./generated/github
mockingbird --from-sdk    ./vendor/openai --out ./generated/openai
mockingbird --from-openapi spec.yaml --from-har capture.har --out ./generated/github
```

When multiple `--from-*` flags are present, modalities are reconciled per the spec-first / capture-second / SDK-third priority (see arc plan § "Spec-first ... adapter priority"). Every augmentation is logged to `pitfalls/mockingbird-augment.yaml` for the audit trail.

`--out <dir>` is wiped and rewritten on every run. Generated output is write-once (see `feedback_generated_output_writeonce.md` once it lands).

## Conventions

### Code

- Go 1.25. Module path `github.com/redscaresu/mockingbird`.
- `go-chi/chi/v5` for the router *in emitted mocks* — matches every sibling fake. Mockingbird itself is a CLI and has no router.
- `modernc.org/sqlite` is available *as an option for generated mocks* but not the default. Default in-memory map storage in emitted mocks (smallest deps surface in the container).
- `github.com/stretchr/testify` for assertions. `require.NoError` for setup; `assert.Equal` / `assert.Contains` / etc. otherwise. Bare `if x != y { t.Fatalf(...) }` only when the assertion library can't carry the custom message (see `~/.claude/CLAUDE.md` § "Testing (Go)").
- Named constants over magic literals — `http.StatusNoContent` not `204`.

### Tests

- `make test` runs `go test -count=1 ./...`. Pre-commit hook enforces.
- Adapter tests live next to the adapter; round-trip fixtures live under `examples/<modality>/<api>/`.
- Codegen tests are golden-file based: take a canonical IR fixture, run codegen, diff against `examples/.../expected-handlers/`.
- Gauntlet integration tests (S10) live under `examples/<tier>/` and use the emitted testcontainers module from S5. They run real Docker — gated by `MOCKINGBIRD_ENABLE_GAUNTLET=1` and skipped in `make test-short`.

### Contract-coverage convention

Inherited from the sibling fakes (S127 pattern). Every wire-shape invariant we want CI-enforced is paired:

- A `CRITICAL[<id>]:` line in the IR / adapter / codegen docstring noting the invariant.
- A `TestContract_<id>` in `internal/verify/contract_audit_test.go` asserting it.
- `contract_audit_test.go` walks the source tree, collects the `CRITICAL[<id>]:` tags, and asserts every tag has a matching paired test. Empty-state pass is fine — coverage grows as invariants are added.

This is how mockingbird's own correctness is CI-enforced. Generated mocks get their own emitted contract tests (see arc plan § "Deterministic verification harness").

### Stateful by default

Emitted mocks are stateful by default — that's the project's reason to exist (see "Why not Prism?" above). There is no `--stateless` flag and no plan to add one. If a feature would degrade emitted mocks toward Prism-equivalence (returning spec examples instead of POSTed bodies, dropping FK cascade tracking, removing state machines), reject it.

### Generated output is write-once

Mockingbird wipes and rewrites `--out <dir>` on every run. It does NOT merge user edits between runs. Users who want to hand-edit a generated mock should vendor it; that's a feature, not a deficiency. If you find yourself adding two-way-merge logic, stop and re-read the arc plan.

### Fidelity strategy — modality-priority reconciliation

When two modalities are available for the same API, the spec-first / capture-second / SDK-third priority applies. Reverse-fidelity rule (from mockway / fakegenesys): never enforce a constraint a higher-priority modality doesn't declare. If the OpenAPI spec doesn't say a field is required, the generated mock doesn't reject requests that omit it — even if the HAR capture happens to show every observed request including it.

### Adapter additions

When adding a new adapter, follow this pattern (matches the four sibling fakes' resource-handler pattern):

1. Add input fixture under `examples/<modality>/<api>/input/`.
2. Add expected IR under `examples/<modality>/<api>/expected-ir/` (golden file).
3. Write the adapter in `internal/adapter/<modality>/`.
4. Add a `TestAdapter<modality>_<api>` that round-trips input → IR and diffs against expected-ir.
5. If the adapter discovers a class of input the IR can't express, fix the IR first — DO NOT lossy-cast into the closest existing IR field.

### Codegen additions

When extending the codegen (new IR field → new emitted code shape):

1. Add the IR field with a comment explaining what it captures and what it deliberately omits.
2. Update `internal/codegen/handlers.go` to emit for the new field.
3. Add expected-handlers fixture under `examples/<modality>/<api>/expected-handlers/`.
4. Update `internal/verify/contract.go` with the corresponding contract-test axis.
5. Land all four in one PR.

## API conventions in **emitted** mocks

These are the conventions mockingbird-generated mocks follow. They mirror the sibling fakes' conventions because consumers of mockingbird have already learned them from mockway / fakegcp / fakeaws / fakegenesys.

- **Health endpoint**: every emitted mock serves `GET /healthz` returning `{"status":"ok"}` with 200. Testcontainers `WaitFor` strategy uses this.
- **Admin endpoints**: every emitted mock serves `/mock/{reset,snapshot,restore,state}` — same shape as sibling fakes. Reset clears all state; snapshot/restore round-trip in-memory state for test isolation; state is read-only dump for assertions.
- **Auth**: derived from IR `AuthShape`. Bearer token, OAuth2 client_credentials, API key in header, or none — whichever the source modality declared. Mockingbird never invents auth; if the spec/capture/SDK doesn't show auth, the generated mock is open.
- **Pagination**: derived from IR `PaginationShape`. Offset/limit, cursor, or page-number — whichever the modality declared.
- **Errors**: JSON body shape derived from the modality. Mockingbird never reshapes error bodies — if the spec says `{error: {code, message}}`, that's what gets emitted; if the HAR shows `{detail: "..."}`, that's what gets emitted.

## Fidelity strategy — within each adapter

This repo's adapter strategies map onto the four sibling fakes' fidelity strategies (recorded in each sibling's AGENTS.md "Fidelity strategy" section):

| Adapter | Mockingbird stance | Sibling parallel |
|---|---|---|
| OpenAPI | Spec is authoritative for routes + schemas. Reverse-fidelity rule. | mockway (spec-driven from Scaleway OpenAPI). fakegenesys (spec-driven from Genesys OpenAPI). |
| HAR | Captured traffic is authoritative for *observed* shapes only. Augments spec, doesn't override it. | fakeaws (reactive — built from `TF_LOG=DEBUG` HTTP captures). |
| SDK | Client invariants are authoritative for retry/idempotency. Augments spec + HAR. | fakegcp (hybrid — discovery docs + observed traffic). |

## Standing rules

- **Option C arc shape** (variable-length, close-out folded into the final slice).
- **Fix at source** (bugs in generated mocks go back to the codegen / adapter / IR layer in mockingbird; never hand-edit generated output).
- **Per-bundle PR rule** (adapter + IR additions + codegen + examples + audit tests in one PR per slice).
- **Anti-nitpick rule** (see arc plan § "Anti-nitpick rule").
- **No CI nightly LLM-cost jobs without explicit ask** (carried from `feedback_cost_sensitive_ci.md`).
- **Don't propose mock "realism" features** that don't improve the inner generate/test loop — same as `feedback_mock_design.md` for sibling fakes, applies here to emitted mock features. Latency injection, fault injection, "more realistic" defaults: reject unless they improve the inner generate/test loop.

## Operational caveats

- Mockingbird shells out to `docker build` in S4. Tests that exercise the container path are gated by `MOCKINGBIRD_ENABLE_DOCKER=1` and skipped in `make test-short`. CI runs the full set.
- The LLM-augmentation layer (S8) calls the same provider infrafactory uses. Mockingbird never calls an LLM at runtime — only at generate-time, behind `MOCKINGBIRD_ENABLE_LLM=1`. Cold-build path is deterministic and free.
- Mockingbird is a CLI. There is no daemon, no server, no port. Don't propose adding one.

## Sibling crosslinks

- [mockway](https://github.com/redscaresu/mockway) — Scaleway mock (`:8080`); spec-driven; the OpenAPI adapter (S2) borrows mockway's reverse-fidelity rule.
- [fakegcp](https://github.com/redscaresu/fakegcp) — GCP mock (`:8081`); hybrid spec + capture; the multi-modality reconciliation (S6) takes hints from fakegcp.
- [fakeaws](https://github.com/redscaresu/fakeaws) — AWS mock (`:8082`); reactive capture-driven; the HAR adapter (S6) is the closest mockingbird-internal analogue.
- [fakegenesys](https://github.com/redscaresu/fakegenesys) — Genesys Cloud CCaaS mock (`:8083`); spec-driven; the per-resource example tree pattern is borrowed wholesale for the gauntlet (S10).
- [infrafactory](https://github.com/redscaresu/infrafactory) — meta-repo with the LLM-driven-generation / deterministic-verification loop; mockingbird's S8 + S9 layers are the same loop in the codegen direction.

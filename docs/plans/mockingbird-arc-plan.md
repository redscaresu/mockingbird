# Arc: mockingbird — generate mocks + testcontainers for any public API

Status: planning (scaffold + S1 in flight — 2026-06-21)
Owner: next-session claude (designed for autonomous execution)
Follows: `fakegenesys-arc-plan.md` (closed 2026-06-06 with S115) and the testify-conversion cross-repo sweep (closed 2026-06-11 with infrafactory#112).
Shape: goal-named variable-length arc per the sibling-fakes convention (10 slices, ~7-10 days focused effort / ~6-8 weeks calendar).

## Big picture — why this arc

Mockingbird is the fifth sibling repo and the first **meta-mock**: it does not ship a mock for one cloud — it *generates* a Docker mock + a testcontainers-go module for any public HTTP API. Three reasons this is the right next arc:

1. **Generalises the project beyond the four hand-built fakes.** Mockway / fakegcp / fakeaws / fakegenesys each took weeks of bespoke handler work. The IR + codegen pattern we'd extract from those four to bootstrap a fifth has already been informally re-invented three times. Crystallise it.
2. **Strongest end-to-end test of the LLM-driven-generation / deterministic-verification loop the project has built.** Infrafactory uses the loop to drive a *consumer* (OpenTofu) against a known mock. Mockingbird uses the same loop shape to drive a *generator* (LLM emitting handlers) against a known spec / capture / SDK. Different direction, same architecture — proves the loop isn't accidentally specialised to IaaS HCL generation.
3. **No comparable OSS tool exists.** Prism (Stoplight) replays from OpenAPI only and has no testcontainers integration; WireMock generates skeletons but is record-replay-centric and JVM-bound; mocks.dev is closed-source. Mockingbird's three-input → one-IR → Docker + testcontainers-go shape is novel.

Sibling repos in the same family (port allocations updated):

- [mockway](https://github.com/redscaresu/mockway) — Scaleway mock (`:8080`)
- [fakegcp](https://github.com/redscaresu/fakegcp) — GCP mock (`:8081`)
- [fakeaws](https://github.com/redscaresu/fakeaws) — AWS mock (`:8082`)
- [fakegenesys](https://github.com/redscaresu/fakegenesys) — Genesys Cloud CCaaS mock (`:8083`)
- **mockingbird** — meta-mock generator (no fixed port; generated mocks default to `:9090`)
- [infrafactory](https://github.com/redscaresu/infrafactory) — meta-repo driving all five.

## Win condition

A **reference-API gauntlet** runs three consecutive clean times. Three APIs of increasing complexity (chosen 2026-06-21):

| Tier | API | Modality | Why this one |
|---|---|---|---|
| Small | **Petstore** (Swagger 2.0 reference spec, 8 routes) | OpenAPI | Industry-standard sanity check; smallest non-trivial spec; CRUD + auth flow. |
| Medium | **GitHub REST API subset** (issues + pulls + repos, ~30 routes) | OpenAPI (GitHub publishes one) **and** HAR (capture `gh issue create` traffic) | Cross-modality consistency: same API generated two ways must produce wire-compatible mocks. |
| Large | **OpenAI API subset** (chat completions + embeddings + files, ~12 routes) | SDK (parse `github.com/sashabaranov/go-openai`) | Streaming responses + multipart upload + the SDK adapter's hardest case. Mocks the OpenAI surface most CI suites burn money on. |

Each tier must, in a single `make gauntlet`:

1. Generate IR from the declared input modality.
2. Build a Docker image that boots clean and serves `/healthz`.
3. Emit a testcontainers-go module whose `Container.Endpoint()` a sample Go test in `examples/<tier>/` consumes successfully.
4. Pass the auto-generated contract tests (route-existence + request-shape + response-shape).
5. Pass an LLM-driven smoke test (LLM writes a small client against the mock; deterministic verifier asserts behaviour matches the real API's published examples).

**Sustain rule** (inherited from the four sibling fakes): 3 consecutive clean `make gauntlet` runs gate close-out, same as fakegenesys S121.

## What this arc tests in the learning system

Distinct from the mockingbird deliverable: **this is the first time the project's LLM-driven-generation / deterministic-verification loop runs in the codegen direction.** The four existing arcs run it in the consumer direction (LLM writes HCL → real Terraform provider validates → mockway/fakegcp/fakeaws/fakegenesys serves). Mockingbird inverts: LLM writes mock handlers → generated contract tests validate → real API spec / capture / SDK serves as ground truth.

This tests:

1. **Generation-direction prompt sufficiency.** The phase-2 prompt template was tuned for HCL emission. Does the same template shape work for Go handler emission against an OpenAPI route? Likely needs a sibling prompt; this is S8's first finding to record.
2. **Deterministic verification in a richer modality.** Contract tests against HCL boil down to "does `terraform plan -detailed-exitcode` return 0". Contract tests against a generated mock are route-existence + request-shape + response-shape + status-code + idempotency — five orthogonal axes. The S9 verifier needs to surface which axis failed cleanly enough for the LLM-augmentation step in S8 to self-correct.
3. **Pitfall-style learning across APIs.** When generation against Petstore (S10-T1) surfaces a class of LLM failure ("forgets to wire pagination tokens through to response"), that pitfall should help GitHub (S10-T2) and OpenAI (S10-T3) generations. Different repos, same auto-learning shape as `pitfalls/<cloud>.yaml`. Codified in S8 as `pitfalls/mockingbird-codegen.yaml`.
4. **Mock-server-bug classifier on a meta-mock.** When a generated mock has a wire-shape bug, the failure surfaces inside the generated container, not in mockingbird itself. The classifier needs to route "bug in generated handler" vs "bug in mockingbird codegen" — analogous to but distinct from the `IsMockServerBug` substring list in infrafactory. This is the load-bearing S9 design.

**Implication for gauntlet results:** tier 1 (Petstore) failing on the first run is diagnostic data, not arc failure. The structural win condition (3/3 tiers in 3 consecutive runs) is still the gate, but a tier-1-fails / tier-1-passes-after-pitfall-add / tier-2-clean-first-try trajectory is itself a positive signal — it proves the loop closes across APIs.

## Standing rules inherited

- **Option C arc shape**: goal-named, variable-length, close-out folded into the final slice.
- **Fix at source**: any bug surfaced in a generated mock goes back to the codegen / IR / adapter layer in mockingbird, never hand-patched in the emitted output. Generated artifacts are write-once.
- **Smoke harness pattern (canonical across the four siblings)**: every adapter ships with `examples/<modality>/<api>/{input,expected-ir,expected-handlers}/` directories. The generator round-trips through these on `go test`. The Dockerfile + testcontainers module emit gets its own `examples/<tier>/` integration test.
- **Per-slice PR rule**: adapter + IR additions + codegen updates + examples + contract-audit additions land in one PR per slice.
- **Renamed-vocab consistency** (post-S104): any pitfall entries surfacing organically during the arc use `descriptive` / `fix` / `avoid` source values. `pitfalls/mockingbird-codegen.yaml` inherits the ratchet tests.
- **OSS-mature day one**: full 13-item checklist (see `feedback_oss_mature_day_one.md`) — Apache-2.0, AGENTS.md / README / CHANGELOG / CONTRIBUTING / SECURITY / CODE_OF_CONDUCT / CI / pre-commit hooks / examples-as-tests / etc. S1 lands all 13.
- **testify-first testing convention** (post-2026-06-11 cross-repo sweep): `github.com/stretchr/testify` for assertions where it improves readability. `require.NoError` for setup; `assert.Equal` / `assert.Contains` otherwise. Bare `if x != y { t.Fatalf(...) }` only when the assertion library can't carry the custom error message.

## Architectural commitments

These are decided now, before S1, so future slices don't relitigate.

### Three inputs → one IR → two outputs

```
                    ┌──────────────────┐
   OpenAPI spec ───►│                  │
                    │                  │      ┌──► Docker image (mock server)
   HAR capture ────►│  Mockingbird IR  │─────►│
                    │                  │      └──► testcontainers-go module
   SDK client ─────►│                  │
                    └──────────────────┘
                            │
                            ▼
                  Auto-generated contract tests
                  (route-existence, request-shape,
                   response-shape, status, idempotency)
```

- **IR is the load-bearing artifact.** All three adapters target it; both emitters consume it; all contract tests are derived from it. Adapter changes must round-trip through the IR; emitter changes must round-trip from it.
- **IR is a Go struct tree, not a wire format.** No YAML/JSON IR file ships in the generated output (unlike Prism's bundle.json). Reproducible builds via golden-file tests on the in-memory IR.
- **IR is intentionally lossy.** It captures what a mock needs (routes, methods, schemas, status codes, state-transitions, auth shape, pagination shape). It deliberately does NOT capture documentation, examples-as-text, SLA hints, or rate-limit metadata. Lossy-by-design keeps the IR small and the contract tests focused.

### LLM-driven generation, deterministic verification

- **Codegen path uses the LLM.** Adapter → IR is deterministic; IR → handler skeletons is deterministic; handler-business-logic synthesis (cascade deletes, state transitions, default-value synthesis, error-shape fidelity) is LLM-driven. Bounded by the IR — LLM never invents routes the IR doesn't declare.
- **Verification path is deterministic.** Contract tests are mechanical: walk the IR, walk the generated handlers, assert every IR route has a handler, every handler request/response shape matches the IR schema, every declared status code is reachable. No LLM at verification time.
- **This mirrors infrafactory's loop** but in the codegen direction. Same shape, different artifact.

### Generated output is write-once

- Mockingbird emits a fresh directory tree per generation. It does NOT preserve user edits between runs.
- This is intentional: users who want to hand-edit a generated mock should vendor it. The generator's contract is "deterministic input → deterministic output". Two-way merge is a feature explicitly out of scope.
- Recorded in `feedback_generated_output_writeonce.md` (to be written in S1).

### Spec-first, capture-second, SDK-third — adapter priority

When two modalities are available for the same API, modalities are reconciled in this priority order:

1. **OpenAPI spec** (S2 — first adapter): authoritative for routes, methods, and schemas. Reverse-fidelity rule: if the spec doesn't declare a constraint, the generated mock doesn't enforce it (same rule as mockway / fakegenesys).
2. **HAR capture** (S6 — second adapter): authoritative for *observed* request/response shapes when the spec is incomplete or wrong. Captures undocumented headers, default-value behaviour, error response shapes the spec lies about.
3. **SDK** (S7 — third adapter): authoritative for client-side invariants the API itself doesn't enforce (idempotency keys, retry-after handling). Last because SDK code is the most ambiguous input.

When all three are present for one API (the GitHub gauntlet tier), the IR is built from the OpenAPI spec then *augmented* (not overwritten) by HAR-observed shapes, then SDK-observed invariants. Mockingbird logs each augmentation as a `pitfalls/mockingbird-augment.yaml` entry — auditable trail of "what the spec didn't tell us".

## Anti-nitpick rule

Same as the fakegenesys arc:

- ✅ **Act on**: wire-shape correctness, missing contract-test coverage that hides a behavioural assumption, broken auth/security in generated mocks, generated handlers that 200-on-error, idempotency violations the IR says should hold, adapter bugs that drop spec content.
- ❌ **Ignore**: "could be more idiomatic", repeat findings on patterns matching sibling-fakes conventions, suggestions to add tests that don't pin a behaviour we'd accept changing later, codegen-style nitpicks that don't change the wire shape of the emitted mock.

Stop iterating when codex returns either (a) two consecutive `NOTHING_TO_IMPROVE`, or (b) two consecutive passes where every finding is in the "Ignore" category. Document declined findings in `docs/review-passes/passN.md`.

## Slice table

| Slice | Title | Effort | PRs |
|---|---|---|---|
| S1 | Repo scaffold + OSS-mature layout + arc plan + initial AGENTS.md | ~3-4 hr | mockingbird (this PR) |
| S2 | Core IR types + OpenAPI adapter (Swagger 2.0 + OpenAPI 3.x) + IR golden tests | ~6-8 hr | mockingbird |
| S3 | Deterministic handler codegen from IR (routes only, no business logic yet) + chi-router emission | ~6-8 hr | mockingbird |
| S4 | Container build pipeline — Dockerfile emit + multi-stage build + image tagging | ~4-6 hr | mockingbird |
| S5 | testcontainers-go module emit — `Container` type, `Start/Stop/Endpoint`, sample consumer test | ~4-6 hr | mockingbird |
| S6 | HAR adapter — parse Chrome / curl-har / mitmproxy captures into IR; reconcile against OpenAPI when both present | ~6-8 hr | mockingbird |
| S7 | SDK adapter — Go AST walker (`go/parser` + `go/types`), Petstore SDK as fixture; defer Python/JS to follow-up arc | ~8-10 hr | mockingbird |
| S8 | LLM augmentation layer — business-logic synthesis (cascade deletes, state machines, default-value derivation); `pitfalls/mockingbird-codegen.yaml` bootstrap | ~6-8 hr | mockingbird |
| S9 | Deterministic verification harness — 5-axis contract tests (route / request-shape / response-shape / status / idempotency); `handlers/contract_audit_test.go` analogue for emitted mocks | ~6-8 hr | mockingbird |
| S10 | Reference API gauntlet (Petstore + GitHub subset + OpenAI subset) + sustain close-out + v0.1.0 tag | ~8-10 hr | mockingbird (+ infrafactory cross-link only) |

## Per-slice detail (S1 only — others fleshed out as the arc lands)

### S1 — Repo scaffold

**Inputs**: empty `redscaresu/mockingbird` repo (created 2026-06-21).

**Deliverables**:

- `LICENSE` (Apache-2.0, copied from fakegenesys) ✅ already landed in this PR
- `go.mod` (`github.com/redscaresu/mockingbird`, go 1.25)
- `AGENTS.md` — mission, sibling crosslinks, conventions placeholder (architecture section grows in S2-S9)
- `README.md` — quickstart skeleton; placeholder until S2 ships the OpenAPI adapter
- `Makefile` — `build / test / test-race / vet / install-hooks / clean` plus mockingbird-specific `generate` target (no-op until S2)
- `CHANGELOG.md` — empty `## [Unreleased]` section
- `CODE_OF_CONDUCT.md`, `CONTRIBUTING.md`, `SECURITY.md` — sibling-parity copies, mockingbird-specific scope adjustments
- `.gitignore` — anchored to repo root (lessons from fakegenesys/.gitignore's `/fakegenesys` comment)
- `.githooks/pre-commit` — gitleaks + `go test ./...` (will be no-op for tests until S2)
- `.github/workflows/ci.yml` — go vet + go test + gitleaks; sibling-parity shape
- `docs/plans/mockingbird-arc-plan.md` (this doc) ✅ landed in this PR
- `cmd/mockingbird/main.go` — flag-parsing stub: `--from-openapi <path>`, `--from-har <path>`, `--from-sdk <path>`, `--out <dir>`. Returns non-zero with "not yet implemented" until S2.

**Win**: `make test` passes (zero tests until S2). `make build` produces `./mockingbird` binary. Repo passes the OSS-mature 13-item checklist.

### S2-S10

Sketched in the slice table above. Per-slice details land as design docs alongside each slice's PR (same shape as `slices-33-42-plan.md`'s incremental detail-add). This keeps the founding plan small enough to read in one sitting; per-slice nuance lands when it's the next slice's turn.

## Open questions deferred to in-slice decisions

These are real questions that don't need answering now but are recorded so they don't get forgotten:

1. **Storage backend in generated mocks.** Siblings use SQLite (modernc.org/sqlite). Generated mocks could use SQLite, in-memory maps, or BoltDB. Decision deferred to S3; default leaning is in-memory maps for the smallest deps surface in the emitted container.
2. **testcontainers-go version pin.** `github.com/testcontainers/testcontainers-go` v0.32+ has the `Run`/`Customize` API. Decision deferred to S5.
3. **Streaming response support in S10 tier 3 (OpenAI).** Generated chi handlers can emit SSE if the IR captures `responseContentType: text/event-stream`. IR addition deferred to S2 with a `Streaming bool` field on the Route struct.
4. **Multi-language testcontainers wrappers** (Python, Java, Node). Asked at scoping time; deferred. Go-only in this arc; sibling-arc material if there's demand.
5. **Hot-reload of generated mocks during iterative editing.** Out of scope per the "generated output is write-once" commitment. If a user needs hot reload, they vendor the generated tree and add `air` themselves.

## Cross-cutting touch points with infrafactory

- Infrafactory dispatches to four sibling mocks today. Mockingbird is NOT a sixth cloud — it's a tool that *generates* clouds. Infrafactory does not gain a new cloud dispatcher.
- The S10 OpenAI gauntlet, if it ships clean, is a candidate for infrafactory's CI to use as a free local OpenAI mock (replacing the current closed-paid-API skip-in-CI dance). That's a follow-up arc, not in this one.
- Reference docs in infrafactory's `AGENTS.md` get a sibling-repo bullet added during S10 close-out.

## Naming

"Mockingbird" because it learns what an API sounds like from three different sources (spec, observed traffic, SDK) and sings the same song back from a container. The library tradition of naming Go mocks after birds (`gomock`, `mockingjay`) is a coincidence and not the reason — the metaphor came first.

The binary is `mockingbird`. The Go module is `github.com/redscaresu/mockingbird`. The emitted testcontainers package defaults to `package <api-name>mock` (e.g. `package petstoremock`) — never `package mockingbirdmock`, because the emitted code is the user's, not mockingbird's.

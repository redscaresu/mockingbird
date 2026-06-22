# Arc: mockingbird — generate stateful mocks where Prism falls down

Status: planning (scaffold + S1 landed 2026-06-21; framing revised 2026-06-22 — see "Why this arc" below)
Owner: next-session claude (designed for autonomous execution)
Follows: `fakegenesys-arc-plan.md` (closed 2026-06-06 with S115) and the testify-conversion cross-repo sweep (closed 2026-06-11 with infrafactory#112).
Shape: goal-named variable-length arc per the sibling-fakes convention (10 slices, ~7-10 days focused effort / ~6-8 weeks calendar). **S2 is the vertical proof-of-wedge slice — if it doesn't ship green, the arc gets killed.**

## Big picture — why this arc

**The honest competitive landscape**: Prism (Stoplight), Mockoon, WireMock, and microcks all generate a mock server from an OpenAPI spec, today, for free, more maturely than anything mockingbird could ship at S2. **"Generate a mock from OpenAPI" is commoditised.** If the project's pitch were that, killing it would be the right call.

Mockingbird's actual wedge is what Prism *can't* do — recorded here so future-me doesn't relitigate it:

1. **Stateful business logic.** Prism returns the spec's `examples:`. It does not model cascade deletes (`DELETE /lb/{id}` should release the attached IP), state machines (`POST /jobs` then GET returns `pending` for 2s then `complete`), FK integrity (`POST /redis-cluster` referencing a non-existent VPC returns 404, not 201), or default-value derivation (Redis endpoint port defaults to 6379 if omitted). **This is exactly why we hand-coded four sibling fakes instead of running Prism against the published Scaleway/GCP/AWS/Genesys specs** — those provider validators require statefulness. Prism mocks would have failed infrafactory's loop on day one. The mockway / fakegcp / fakeaws / fakegenesys handler code is what makes infrafactory work — and it's the pattern mockingbird generalises. LLM-augmented codegen is the only way to scale that pattern beyond one-hand-built-fake-per-cloud.

2. **APIs without specs.** HAR + SDK adapters. Most internal/private APIs and a meaningful chunk of public ones don't publish OpenAPI. Prism gives you nothing; mockingbird gives you "point at a curl trace or an SDK source tree, get a mock." This is where the multi-modal input architecture pays off.

3. **(Not a wedge — testcontainers-go ergonomics.)** `testcontainers-go`'s `GenericContainer` wraps any image in three lines. Emitted-module convenience is a tiny ergonomics win, not a justification. Recorded here so future agents don't lean on this in design arguments.

Sibling repos in the same family — each is a hand-built fake for one cloud; mockingbird is the generator that extracts the pattern those four converged on:

- [mockway](https://github.com/redscaresu/mockway) — Scaleway mock (`:8080`)
- [fakegcp](https://github.com/redscaresu/fakegcp) — GCP mock (`:8081`)
- [fakeaws](https://github.com/redscaresu/fakeaws) — AWS mock (`:8082`)
- [fakegenesys](https://github.com/redscaresu/fakegenesys) — Genesys Cloud CCaaS mock (`:8083`)
- **mockingbird** — meta-mock generator (no fixed port; emitted mocks default to `:9090`)
- [infrafactory](https://github.com/redscaresu/infrafactory) — meta-repo driving all five.

## Mission (one line)

**Generate stateful, runnable mocks for HTTP APIs where Prism falls down — APIs with weak / no spec, or with business logic the spec can't express.**

If a future PR's framing fits "Prism but in Go" — push back. That's not what this is.

## Why not Prism? (decision recap, do not relitigate)

Reasonable people have asked: "can't users just `npm i -g @stoplight/prism-cli` and get this for free?" Yes, for the OpenAPI-only-stateless case. The mockingbird value proposition explicitly cedes that case to Prism and competes on:

- **Stateful CRUD round-trip** (POST `/x` returns body `B`, GET `/x/{id}` returns the same body `B` — Prism returns the spec example, not `B`).
- **Cascade behaviour** (delete-parent → child resource state changes accordingly).
- **State machines** (resource progresses through `pending → ready → terminated` over time / requests).
- **Multi-modal input** (OpenAPI + HAR + SDK reconciled into one IR; Prism is single-input).
- **No-spec APIs** (HAR-only or SDK-only generation).

Static-example mocking is Prism's job. We don't compete with Prism on that — we *defer* to it. Slice planning should always ask "would Prism handle this case fine?". If the answer is yes, that scenario is not in mockingbird's gauntlet.

## Win condition

A **three-tier reference-API gauntlet** runs three consecutive clean times.

| Tier | API | Modality | Why this one | What Prism gets wrong here |
|---|---|---|---|---|
| **Small** | **mockway `lb_with_ip` subset** — `POST /lb/v1/zones/{z}/ips`, `POST /lb/v1/zones/{z}/lbs`, GET both, DELETE LB (cascades IP release). ~5 routes. | OpenAPI (mockway's Scaleway spec) | Smallest stateful surface in the sibling-fake family. **Dogfood proof: can mockingbird regenerate (a subset of) a hand-built sibling fake?** | Doesn't track FK between LB and IP; doesn't cascade on delete; returns spec example instead of the actually-created LB body. |
| **Medium** | **GitHub REST subset** — issues + pulls + repos, ~30 routes | OpenAPI **and** HAR (capture `gh issue create` traffic and reconcile against the published spec) | Tests cross-modality reconciliation. The GitHub spec is *partially correct*; HAR shows undocumented headers, default-value behaviour, error shapes the spec lies about. | Reads the spec only; misses everything HAR observes. Augmentations get audited into `pitfalls/mockingbird-augment.yaml`. |
| **Large** | **OpenAI subset** — chat completions (streaming) + embeddings + files + threads, ~12 routes | SDK (`github.com/sashabaranov/go-openai`) | (a) Streaming SSE — public spec underspecifies. (b) Multipart upload for files. (c) Threads / files persist across requests — Prism whiffs on this. (d) Every CI suite hitting real OpenAI is bleeding money — direct utility. | Doesn't model streaming responses meaningfully; doesn't persist files; doesn't carry conversation state across thread messages. |

Each tier, in a single `make gauntlet`:

1. Generate IR from the declared input modality.
2. Build a Docker image that boots clean and serves `/healthz`.
3. Emit a testcontainers-go module whose `Container.Endpoint()` a sample Go test consumes successfully.
4. Pass auto-generated **5-axis contract tests** — route-existence + request-shape + response-shape + status + idempotency.
5. Pass the **stateful round-trip test** — created resources are retrievable; deletes cascade; state transitions advance; default values appear. **This is the test Prism cannot pass.**

**Sustain rule** (inherited from the four sibling fakes): 3 consecutive clean `make gauntlet` runs gate close-out.

## What this arc tests in the learning system

Distinct from the deliverable: **this is the first time the project's LLM-driven-generation / deterministic-verification loop runs in the codegen direction.** The four existing arcs run it in the consumer direction (LLM writes HCL → real Terraform provider validates → mockway/fakegcp/fakeaws/fakegenesys serves). Mockingbird inverts: LLM writes mock handlers → generated 5-axis contract tests + stateful round-trip tests validate → real API spec / capture / SDK serves as ground truth.

This tests:

1. **Generation-direction prompt sufficiency.** The phase-2 prompt template was tuned for HCL emission. Does the same template shape work for Go handler emission with stateful augmentation? Likely needs a sibling prompt; first finding to record in S2.
2. **Stateful business logic synthesis from spec hints.** Can an LLM reliably derive "DELETE /lb/{id} should cascade-release the IP" from the OpenAPI spec + a few examples + the auto-learned pitfalls? This is the load-bearing question for S2 and re-tested in every tier of S10.
3. **Pitfall-style learning across APIs.** When generation against the mockway subset (S10 tier 1) surfaces a class of LLM failure ("forgets to wire pagination tokens through to response"), that pitfall should help GitHub (S10 tier 2) and OpenAI (S10 tier 3) generations. Same auto-learning shape as `pitfalls/<cloud>.yaml`. Codified in S8 as `pitfalls/mockingbird-codegen.yaml`.
4. **Mock-server-bug classifier on a meta-mock.** When a generated mock has a wire-shape bug, the failure surfaces inside the generated container, not in mockingbird itself. The classifier needs to route "bug in generated handler" vs "bug in mockingbird codegen" — analogous to but distinct from `IsMockServerBug` in infrafactory.

**Implication for gauntlet results:** the small-tier sibling-fake subset failing on first run is diagnostic, not arc failure. A tier-1-fails / tier-1-passes-after-pitfall-add / tier-2-clean-first-try trajectory is itself a positive signal — it proves the loop closes across APIs.

## Architectural commitments

Decided now, before S2, so future slices don't relitigate.

### Three inputs → one IR → two outputs

```
                    ┌──────────────────┐
   OpenAPI spec ───►│                  │
                    │                  │      ┌──► Docker image (stateful mock server)
   HAR capture ────►│  Mockingbird IR  │─────►│
                    │                  │      └──► testcontainers-go module
   SDK client ─────►│                  │
                    └──────────────────┘
                            │
                            ▼
                  Auto-generated tests:
                  - 5-axis contract (route / req / resp / status / idempotency)
                  - Stateful round-trip (the Prism-fails-here test)
```

- **IR is the load-bearing artifact.** All three adapters target it; both emitters consume it; all tests are derived from it.
- **IR is a Go struct tree, not a wire format.** No YAML/JSON IR file ships in the generated output. Reproducible builds via golden-file tests on the in-memory IR.
- **IR carries state, not just routes.** Beyond `Route`, `Method`, `Schema`, the IR has `StateMachine`, `CascadeRule`, `DefaultValueRule`, `IdempotencyKey`. These are what make the output *not Prism*. Adapters that can't infer these emit empty defaults; the LLM augmentation layer (S8) fills them.

### Stateful by default

Emitted mocks **are stateful by default**. There is no `--stateless` flag and no plan to add one. If a user wants a stateless mock, they should use Prism — and we tell them so in the README. This commitment is what justifies the project's existence; do not erode it across slices.

### LLM-driven generation, deterministic verification

- **Codegen path uses the LLM.** Adapter → IR is deterministic; IR → handler skeletons is deterministic; **handler business-logic synthesis is LLM-driven** (cascade deletes, state transitions, default-value synthesis, error-shape fidelity). Bounded by the IR — LLM never invents routes the IR doesn't declare.
- **Verification path is deterministic.** Contract tests + stateful round-trip tests are mechanical. No LLM at verification time.
- **Pure-OpenAPI codegen never ships in isolation.** S2 ships OpenAPI adapter + stateful LLM augmentation together. Shipping the deterministic codegen alone (no LLM augmentation) would be Prism-with-extra-steps and we explicitly refuse.

### Generated output is write-once

- Mockingbird emits a fresh directory tree per generation. Does NOT preserve user edits between runs.
- This is intentional: users who want to hand-edit should vendor it. Two-way merge is OUT OF SCOPE.

### Spec-first, capture-second, SDK-third — adapter priority

When two modalities are available for the same API, modalities reconcile in this priority:

1. **OpenAPI spec** (S5): authoritative for routes, methods, and schemas. Reverse-fidelity rule: if the spec doesn't declare a constraint, the generated mock doesn't enforce it.
2. **HAR capture** (S6): authoritative for *observed* request/response shapes when the spec is incomplete or wrong.
3. **SDK** (S7): authoritative for client-side invariants the API doesn't enforce (idempotency keys, retry-after handling).

Every augmentation logged to `pitfalls/mockingbird-augment.yaml` — auditable trail of "what the spec didn't tell us".

## Anti-nitpick rule

Same as the fakegenesys arc:

- ✅ **Act on**: wire-shape correctness, missing contract-test coverage, broken auth/security in generated mocks, generated handlers that 200-on-error, **statefulness failures** (POST then GET round-trip diverges, cascade doesn't fire, default value missing), idempotency violations, adapter bugs that drop spec content.
- ❌ **Ignore**: "could be more idiomatic", repeat findings on patterns matching sibling conventions, suggestions to add tests that don't pin behaviour we'd accept changing later, codegen-style nitpicks that don't change the emitted mock's wire shape OR statefulness.

Stop iterating when codex returns two consecutive `NOTHING_TO_IMPROVE` or two consecutive passes where every finding is in the "Ignore" category. Document declined findings in `docs/review-passes/passN.md`.

## Slice table

The revised table puts the **vertical proof-of-wedge** in S2. If S2 doesn't ship green, the arc gets killed. Horizontal depth lands in S3-S9.

| Slice | Title | Effort | PRs |
|---|---|---|---|
| S1 ✅ | Repo scaffold + OSS-mature layout + arc plan | ~3-4 hr | mockingbird (commit `91b2507`, shipped 2026-06-21) |
| **S2** | **Vertical proof-of-wedge** — IR struct types + minimal OpenAPI adapter + deterministic codegen skeleton + minimal LLM stateful augmentation, end-to-end against the mockway `lb_with_ip` subset. Generated mock passes CRUD round-trip + cascade-delete test that Prism objectively fails. **Kill-switch slice.** | ~10-12 hr | mockingbird |
| S3 | Container build pipeline — Dockerfile emit + multi-stage build + image tagging | ~4-6 hr | mockingbird |
| S4 | testcontainers-go module emit — `Container` type, `Start/Stop/Endpoint`, sample consumer test | ~4-6 hr | mockingbird |
| S5 | Deeper OpenAPI adapter — full Swagger 2 + OpenAPI 3.x coverage, `$ref` resolution, `oneOf`/`allOf`/`anyOf`, parameter styles | ~6-8 hr | mockingbird |
| S6 | HAR adapter — parse Chrome / curl-har / mitmproxy captures into IR; reconcile against OpenAPI when both present; emit `pitfalls/mockingbird-augment.yaml` entries | ~6-8 hr | mockingbird |
| S7 | SDK adapter — Go AST walker (`go/parser` + `go/types`), `go-openai` fixture; Python/JS deferred to follow-up arc | ~8-10 hr | mockingbird |
| S8 | Deeper LLM augmentation — cascade deletes, complex state machines, default-value derivation, error-shape fidelity; `pitfalls/mockingbird-codegen.yaml` bootstrap + ratchet tests | ~6-8 hr | mockingbird |
| S9 | Deterministic verification harness — 5-axis contract tests + stateful round-trip generator + `contract_audit_test.go` analogue (paired-coverage convention) | ~6-8 hr | mockingbird |
| S10 | Reference API gauntlet + sustain close-out — mockway `lb_with_ip` (Docker + testcontainers-wrapped) + GitHub subset (spec+HAR) + OpenAI subset (SDK + streaming). 3 consecutive clean runs. v0.1.0 tag. | ~8-10 hr | mockingbird (+ infrafactory cross-link only) |

## S2 detail — the kill-switch slice

S2 is the slice that decides whether mockingbird is real. Its job is **proof of wedge**: build the smallest end-to-end thing that does what Prism can't.

### Inputs

- mockway's published OpenAPI spec for the LB API (subset).
- The `lb_with_ip` example surface: `POST /lb/v1/zones/{zone}/ips`, `GET /lb/v1/zones/{zone}/ips/{id}`, `POST /lb/v1/zones/{zone}/lbs`, `GET /lb/v1/zones/{zone}/lbs/{id}`, `DELETE /lb/v1/zones/{zone}/lbs/{id}` (cascades the IP).

### Deliverables (all in one PR)

- `internal/ir/ir.go` — `Route`, `Schema`, `AuthShape`, `CascadeRule`, minimal initial IR fields. Other fields (`StateMachine`, `DefaultValueRule`, etc.) deferred to S8.
- `internal/adapter/openapi/openapi.go` — minimal Swagger 2.0 parser. Just enough to handle the `lb_with_ip` subset; full coverage is S5's job.
- `internal/codegen/handlers.go` — deterministic IR → chi handler emission. Skeletons only; no business logic yet.
- `internal/codegen/augment.go` — first LLM augmentation pass. Behind `MOCKINGBIRD_ENABLE_LLM=1`; falls back to a baked-in "remembered" augmentation for the `lb_with_ip` subset when the flag is off (so CI doesn't need LLM credentials).
- `examples/openapi/mockway-lb/{input,expected-ir,expected-handlers}/` — round-trip golden files.
- `examples/openapi/mockway-lb/roundtrip_test.go` — **the test that justifies the project.** Generates the mock, boots it as an in-process `httptest.Server`, POSTs an IP, POSTs an LB referencing the IP, GETs both back (asserts the round-trip), DELETEs the LB, asserts the IP transitions to released state. **Prism would fail this test by design.**

### Win

- `make test` green.
- `roundtrip_test.go` passes.
- Diff against a Prism mock of the same spec (run in CI as a comparison fixture) shows the diverging behaviour explicitly — "Prism returns X, mockingbird returns Y, real mockway returns Y." This diff IS the wedge artifact; commit it under `docs/wedge-diff-s2.md`.

### Lose

- If S2 ends with `roundtrip_test.go` red and we can't see a clean LLM-augmentation path to green, **kill the arc.** Close the GitHub repo as archived; record in MEMORY that the wedge couldn't be cleared. Do not slow-march into S3-S10.

## S3-S10

Per the table above. Per-slice detail lands as design docs alongside each slice's PR (same shape as `slices-33-42-plan.md`'s incremental detail-add).

## Open questions deferred to in-slice decisions

1. **Storage backend in generated mocks.** Default leaning: in-memory maps (smallest deps surface). Decision finalised in S3.
2. **testcontainers-go version pin.** Decision deferred to S4.
3. **Streaming response support** in S10 tier 3 (OpenAI). IR field `Streaming bool` added in S5.
4. **Multi-language testcontainers wrappers** (Python, Java, Node). Deferred to a follow-up arc.
5. **Hot-reload of generated mocks.** Out of scope per the "generated output is write-once" commitment.
6. **Prism-comparison fixture in CI.** S2 ships the first one (`docs/wedge-diff-s2.md`). Each gauntlet tier in S10 emits a refreshed one — these are the canonical "what we add over Prism" artifacts for marketing / talks.

## Cross-cutting touch points with infrafactory

- Infrafactory dispatches to four sibling mocks today. Mockingbird is NOT a sixth cloud. Infrafactory does not gain a new cloud dispatcher.
- The S10 OpenAI gauntlet, if green, is a candidate for infrafactory's CI to use as a free local OpenAI mock — follow-up arc, not in this one.
- Sibling crosslinks in infrafactory's `AGENTS.md` get a mockingbird bullet during S10 close-out.

## Naming

"Mockingbird" because it learns what an API sounds like from three different sources (spec, observed traffic, SDK) and sings the same song back from a container — *with the same state across calls*, which is what the Prism comparison fixture pins.

The binary is `mockingbird`. The Go module is `github.com/redscaresu/mockingbird`. The emitted testcontainers package defaults to `package <api-name>mock` (e.g. `package petstoremock`) — never `package mockingbirdmock`, because the emitted code is the user's, not mockingbird's.

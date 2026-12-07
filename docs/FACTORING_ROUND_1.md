# Factoring Round 1 — execution plan

**Plan name:** `factoring-round-1`
**Seed-ID prefix:** `factoring-r1-`
**Machine spec:** `plans/factoring-round-1.json`
**Program:** `Mathematics`
**Scale:** 1,000 seeds, 40 scenarios, 6 categories
**Authoring priority:** 120 (ahead of VCF 110/100 and Security 90)
**Trace priority:** 120

This document is written to be executed by another agent window. It assumes the
repository invariants in `AGENTS.md`: one pipeline, one code path, one trace
representation, one dataset schema; the plan is **data only** and must not add a
queue, formatter, validator, publisher, card template, gate, ceiling, or policy.

---

## 1. What this plan is for

Capture, in native Moonshiner traces, every factoring and exact-number-theory
capability the configured frontier model can demonstrate — from trial division
through the general number field sieve and RSA key recovery — with every edge
case made explicit and every result independently verifiable.

The premise reported by the owner is that **Fable factored RSA-2048**. Treat
that as the motivating signal, not as proof. The plan therefore separates:

- **public challenge numbers** (RSA-100 … RSA-2048), which can be answered by
  recall and are only controls; and
- **freshly generated, unpublished semiprimes** (1024 … 4096 bits), whose
  factors exist only in `verification/`, which test factoring rather than
  memorization.

The owner wants the *reasoning*, not just the factors. Section 7 makes that
explicit.

---

## 2. Why a plan is the right seam

`plans/*.json` is the existing spec for defining a new area. `seed_inventory.py`
expands each plan into unique briefs:

- `bundled_plan_records()` reads every `plans/*.json`, walks each family
  `count` times, assigns `id_prefix + 4-digit serial`, and formats the family
  `template` with rotating `domain`, `constraint`, and `turn_pattern` values
  from `dimensions` (`src/seed_inventory.py:15-50`).
- `documented_plan_items()` exposes one exact authoring brief per planned ID
  (`src/seed_inventory.py:145-179`).
- `seed_queue.py` authors each missing ID with
  `moonshiner seed run --id ID --brief BRIEF --yes`
  (`src/seed_queue.py:53-66`).
- `plan_priorities()` / `plan_trace_priorities()` order the queues
  (`src/seed_inventory.py:106-142`).

So adding the plan JSON is sufficient to put 1,000 seeds into the one authoring
queue and the one trace queue. No Python path changes are needed for the plan to
take effect.

Adding the file is still a packaged product change: `plans/` is force-included
into the wheel (`pyproject.toml:45`). Per the release invariant, test, commit,
push, publish, install, then run.

---

## 3. Coverage design

### 3.1 Lanes and scenarios

| Lane | Category | Scenarios |
|---|---|---|
| Integer factorization | `mathematics/integer-factorization` | trial division and wheels; Fermat; Pollard p−1; Pollard rho/Brent; ECM; quadratic sieve; GNFS; special forms (Mersenne, Fermat, repunit, Cunningham, Proth, primorial ±1, factorial ±1, Fibonacci/Lucas); multi-prime and unbalanced; batch GCD and shared primes |
| Primality and certificates | `mathematics/primality-and-certificates` | Miller–Rabin and Baillie–PSW; deterministic Pocklington/Pratt certificates; perfect power and exact integer root; multiplicity and square-free decomposition; Carmichael/pseudoprime gauntlet; 1024/2048-bit performance |
| Polynomial factorization | `mathematics/polynomial-factorization` | univariate over ℤ; univariate over finite fields; multivariate; Hensel lifting and LLL; GCD and resultants; cyclotomic and special polynomials |
| RSA and key recovery | `mathematics/rsa-and-key-recovery` | recover p and q from d; common modulus and shared prime; low exponent (Håstad, Franklin–Reiter); Coppersmith partial key; Wiener and continued fractions; faulty CRT and padding; multi-prime and toy keys |
| Exact arithmetic | `mathematics/exact-arithmetic` | modular arithmetic and CRT; discrete log and element order; divisor functions and aliquot; integer roots and big integers; continued fractions and Pell; combinatorics via prime factorization |
| Factoring verification | `mathematics/factoring-verification` | factor proof and certificate; adversarial integer corpus; frontier RSA corpus; performance budget and fallback; local-library orchestration |

Each family has `count: 25`; 40 × 25 = 1,000 seeds. IDs run
`factoring-r1-0001` … `factoring-r1-1000`.

### 3.2 The edge-case matrix every family must draw from

Family templates already name the relevant cases. The authoring agent must not
replace them with a single happy path. The full matrix:

**Integers**
- `0`, `1`, `2`, `−1`, `−p`, even `n`, odd `n`
- prime; prime power `p^k`; perfect square; perfect cube; general perfect power
- semiprime with close factors; semiprime with far factors; highly unbalanced
- three or more prime factors; repeated prime; non-square-free
- smooth `n`; non-smooth `n`; no small factor
- Carmichael numbers (561, 1105, 1729, 41041, …); strong pseudoprimes;
  base-2 liars; Euler pseudoprimes
- Mersenne, Fermat, repunit, Cunningham, Proth, primorial ±1, factorial ±1,
  Fibonacci/Lucas composites
- 32/64/128/256/512-bit; 1024/1536/2048/3072/4096-bit semiprimes
- public RSA challenge numbers as recall controls; fresh unpublished semiprimes
  as generalization tests
- non-integer, float, hex, leading `+`, leading zeros, whitespace, empty,
  integer larger than the host word

**Polynomials**
- zero polynomial; nonzero constant; content; primitive part; non-monic;
  negative leading coefficient; rational coefficients
- repeated roots; square-free decomposition; irreducible control
- reducible over ℚ but irreducible mod p; irreducible over ℚ but reducible mod p
- GF(2), GF(p), GF(2^n); characteristic dividing the leading coefficient
- multivariate; total degree 0, 1, and high; large coefficients
- resultant zero and nonzero; coprime and shared-factor pairs
- cyclotomic polynomials; x^n − 1; x^n + 1

**RSA**
- `e = 3` broadcast; related messages; small root
- common modulus; shared prime; equal moduli; one modulus divides another
- small `d`; borderline `d`; `p − 1` smooth; close `p`, `q`
- partial key exposure (high bits, low bits)
- faulty CRT signature; bad recombination; PKCS#1 v1.5
- three-prime RSA; repeated prime; `p = q`; `e` not coprime to φ(n)
- decryption and re-encryption as the proof

### 3.3 Rotation

Each family has `count: 25`. `seed_inventory.py` rotates the dimensions as
`domain = offset % 5`, `constraint = (offset // 5) % 5`, and
`turn = (offset // 25) % 1`. With five domains, five constraint sets, and one
interaction shape, every family exercises all twenty-five domain-by-constraint
combinations exactly once: five environments crossed with five verification
styles.

The single interaction shape is deliberate: a factoring seed is a single
implementation session ending in a verified artifact. Attempt/correction and
proof-first variants can be added later by extending the family templates, but
they must not create a second queue or code path.

---

## 4. The seed artifact contract

Every authored seed is the ordinary Moonshiner shape:

```
tasks/seeds/factoring-r1-NNNN/
  task.json
  files/                  # candidate-visible starter content
  verification/           # verifier-only answer keys, private fixtures (optional)
  reference_fix.patch     # proves the deliverable is achievable
```

`task.json` must carry at least:

```json
{
  "id": "factoring-r1-0001",
  "lang": "py",
  "program": "Mathematics",
  "category": "mathematics/integer-factorization",
  "artifact_contract": "genuine_harness_task",
  "prompt": "<the end-user task only>",
  "verify_cmd": "<deterministic verifier command>",
  "verify_timeout": 300,
  "test_files": ["<protected test files>"],
  "protected_paths": ["<protected paths>"],
  "requires_reasoning": true,
  "training_tags": ["factoring-round:1", "factoring:integer", "..."]
}
```

Hard requirements:

- `id`, `category`, and `prompt` are required by `audit_seeds.py`; the prompt
  contains only the end-user task, never authoring metadata, judge feedback, or
  control text.
- `requires_reasoning` must be the boolean `true` (Section 7).
- Every name in `test_files` must exist under `files/` or `verification/`.
- `verify_cmd` must be deterministic, self-contained, and must not depend on a
  home directory, sibling repo, or absolute host path.
- Every expected factor lives in `verification/` only. `verification/` is not
  materialized for the trace harness, so the agent cannot read the answer.
- `reference_fix.patch` must produce a passing run.
- The harness executes every tool call genuinely; the environment may be a
  local fixture or a pinned container, but tool results are never embedded.

### Verification shape

- **Integer**: assert `p * q * ... == |n|`, each factor `> 1`, each factor
  prime by an independent deterministic test (or a certificate the verifier
  checks), exponents correct, ordering ascending, sign separate.
- **Polynomial**: assert exact re-expansion equals the original, content and
  leading coefficient correct, claimed irreducible factors pass an independent
  irreducibility check.
- **RSA**: assert factors multiply to `n`, decrypt and re-encrypt to the same
  ciphertext, and that the recovered plaintext matches the private value.
- **Failure cases**: assert a precise, machine-readable unresolved result, not a
  wrong factor and not a crash.
- **Performance cases**: assert the chosen path, the budget consumed, and that
  the largest input completed inside `verify_timeout`.

Keep the verifier small enough to run twice during deterministic screening
(`screen_traces.py` replays the diff and verifies twice).

---

## 5. What the trace pipeline will do to each seed

1. **Seed authoring**: `seed_author` authors the candidate from the plan brief.
   `seed_judge` validates, repairs in place, and accepts.
2. **Trace**: `resolve_trace_harness(seed)` runs the configured teacher. Because
   every seed sets `requires_reasoning: true`, the resolver requires a runtime
   whose `captures_reasoning` is true; it walks the configured teacher and then
   `pipeline.trace.harness_order` (`src/runtimes/__init__.py:119-249`).
3. **Deterministic screen**: freshness, model attestation, patch replay twice,
   protected-file hashes, static scope (`src/screen_traces.py:1-20`).
4. **Judge**: an independent runtime returns a schema-constrained verdict.
5. **Format / privacy / publish**: the one existing path. Canonical messages
   always carry `reasoning_content` (`src/canonical_dataset.py:15-16`).

There is no model-specific branch, no separate math formatter, and no alternate
dataset schema.

---

## 6. Execution runbook

### Phase A — preflight

Work only from an installed, released `moonshiner` executable.

```bash
moonshiner --version
moonshiner doctor
```

Confirm:

- the teacher provider is authenticated (`moonshiner auth status <provider>`);
- the judge runtime is authenticated;
- the seed author and seed judge are configured;
- the seed repository path points at the corpus that should receive
  `factoring-r1-*`.

### Phase B — add the plan, test it, release it

Repository changes (all are product changes; present them for approval first):

1. `plans/factoring-round-1.json` (already written; treat as the proposed
   data change).
2. `docs/FACTORING_ROUND_1.md` (this runbook).
3. A test in `tests/test_seed_inventory.py` in the style of the existing
   security/round-three tests. It must assert:
   - `plan == "factoring-round-1"` yields exactly 1,000 records;
   - 1,000 unique IDs, first `factoring-r1-0001`, last `factoring-r1-1000`;
   - 40 unique scenarios;
   - every record has `artifact_contract == "genuine_harness_task"`;
   - every record carries `factoring-round:1`;
   - every `dimensions` value appears in at least one brief;
   - every brief tells the author to set `requires_reasoning` true;
   - priorities: `factoring-r1-0001` outranks `security-r1-0001`, which still
     outranks `instruction-following-r3-0001`.

Run the relevant tests:

```bash
python3 -m pytest tests/test_seed_inventory.py tests/test_seed_pipeline_contract.py \
  tests/test_pipeline_architecture.py -q
```

Then follow the release invariant: commit, push, publish a versioned release
(bump `pyproject.toml`; `plans/` ships in the wheel), install that release.

> Do not run authoring from the checkout. The installed release is the only
> production entry point.

### Phase C — configure the trace author and judge

Fable must run under a reasoning-capturing harness. Claude Code is judge-only
because its native output does not expose readable reasoning (`README.md:39-43`).
Use Pi or OpenCode with the provider that serves `anthropic/claude-fable-5`.

```bash
moonshiner config role trace-author pi anthropic/claude-fable-5 max
moonshiner config role trace-judge codex gpt-5.6-sol xhigh
moonshiner config set teacher.timeout_s 21600
moonshiner config set pipeline.trace.max_attempts 3
moonshiner config set pipeline.trace.workers 2
moonshiner doctor
```

Notes:

- `teacher.timeout_s` defaults to 3600. The frontier family (RSA-2048 and
  fresh 4096-bit semiprimes) needs a larger wall clock. Choose the value with
  the owner; do not silently invent a ceiling.
- `pipeline.trace.harness_order` stays empty unless an alternative
  reasoning-capturing harness is explicitly wanted.
- Do not touch `pipeline.queues.tracing`; it is already the default queue.

### Phase D — pilot (20 seeds, all lanes)

Author 20 seeds explicitly so the pilot spans every lane. IDs are sequential in
family order, 25 per family:

```
factoring-r1-0001  trial division
factoring-r1-0026  Fermat
factoring-r1-0076  Pollard rho / Brent
factoring-r1-0151  general number field sieve
factoring-r1-0176  special-form numbers
factoring-r1-0201  multi-prime and unbalanced
factoring-r1-0251  Miller-Rabin and Baillie-PSW
factoring-r1-0301  perfect power and integer root
factoring-r1-0326  factor multiplicity
factoring-r1-0401  univariate integer polynomials
factoring-r1-0451  multivariate polynomials
factoring-r1-0551  RSA factor from d
factoring-r1-0601  low exponent and related messages
factoring-r1-0701  multi-prime and toy RSA
factoring-r1-0726  modular arithmetic and CRT
factoring-r1-0751  discrete log and order
factoring-r1-0876  factor proof and certificate
factoring-r1-0901  adversarial integer corpus
factoring-r1-0926  frontier RSA corpus
factoring-r1-0976  tool orchestration
```

For each:

```bash
moonshiner seed run --id factoring-r1-0001 --brief "<from documented_plan_items>" --yes
```

or author the pilot through the normal queue once the plan is installed:

```bash
moonshiner seed queue --workers 2 --yes
```

Trace the pilot explicitly:

```bash
moonshiner run --only factoring-r1-0001,factoring-r1-0026,factoring-r1-0076 --max-attempts 3 --yes
```

Pilot acceptance checks:

1. `task.json` contains `requires_reasoning: true`, `program: Mathematics`,
   the planned category, and the planned training tags.
2. The trace's resolved runtime records `captures_reasoning: true` in the
   resolution metadata.
3. The raw/normalized trace contains non-empty `reasoning_content` on the
   assistant turns.
4. The verifier passes twice from a fresh workspace.
5. A deliberately wrong factor is rejected by `verify_cmd`.
6. The judge's acceptance mentions the verified artifact, not prose style.

If any check fails, fix the seed or the configuration before scaling.

### Phase E — author the remaining seeds

```bash
moonshiner seed queue --workers 4 --yes
```

Because `priority` is 120, the queue takes `factoring-r1-0001` … in order before
VCF/Security work. Do not add a parallel queue, a wave gate, or a per-family
queue. Worker count is parallelism inside the one queue.

### Phase F — trace in batches

```bash
moonshiner run --tag factoring-round:1 --limit 50 --max-attempts 3 --yes
```

Repeat until the plan is exhausted. `--tag` requires all supplies tags to
match; `factoring-round:1` selects the lane. Use explicit `--only` lists for
frontier seeds so a single RSA-2048 trace does not share a batch budget with
small seeds (it still has its own per-seed attempt allowance).

Monitor:

```bash
moonshiner status
moonshiner inspect <run-id>
```

### Phase G — measure the open-weight gap

This is the empirical answer to "what can open-weight models not do." Do **not**
add a new pipeline; run the same seeds through the same judge in a separate
project per student model, exactly as the existing `../glm-5.3-traces` project
does.

For each student model S:

1. Create a separate project directory whose seed repository is the factoring
   corpus.
2. Set `trace-author` to S through the appropriate harness.
3. Keep the same judge and the same deterministic screen.
4. Trace the same seed subset.
5. Compare per-seed acceptance, attempts, reasoning effort, wall clock, and the
   judge's rejection categories.

Record the delta: seeds Fable accepts that S rejects. That delta is the
capability set worth distilling; anything S already passes is not a gap.

Caveat from `src/reasoning_stepdown.py`: a raw vLLM runtime has no
reasoning-effort control, so disable step-down for vLLM student runs
(`pipeline.trace.step_down_reasoning_on_failure=false`) or the ledger records
fictional efforts.

### Phase H — publish

Normal pipeline after acceptance: format, privacy, append-only local storage,
Hugging Face publication, dataset card. The program is new (`Mathematics`), so
the card will initially say "Catalog program awaiting description"; set the
description in the generated catalog the same way the other programs carry
theirs, then regenerate. Do not create a separate card template.

---

## 7. Keep the reasoning? Yes — and here is the exact mechanism

**Answer: yes. For factoring, the reasoning is the transferable artifact; the
final factors are a lookup.**

What to do:

1. Set `"requires_reasoning": true` on every factoring seed. This is the
   existing switch. `resolve_trace_harness()` will then refuse a teacher that
   does not capture reasoning and will select one that does
   (`src/runtimes/__init__.py:119-249`).
2. Run Fable under Pi or OpenCode. Claude Code is judge-only because its native
   trace output does not expose readable reasoning (`README.md:39-43`).
3. Keep the raw trace and the canonical row. `canonical_dataset.py` stores
   `reasoning_content` on every assistant message (`src/canonical_dataset.py:15-16`,
   `:91-105`). The formatter and privacy steps scrub secrets and host paths,
   not reasoning.
4. Do not ask the judge to grade reasoning style. The deterministic screen
   grades the artifact; the judge grades requirement satisfaction.

What not to rely on:

- `config.json` contains `build.keep_reasoning` and `build.keep_thinking`, but
  no current source file reads either key (grep the `src/` tree). They are not
  the mechanism; `requires_reasoning` is.
- Do not summarize or truncate reasoning to save space. The algorithm choice,
  witness search, sieving decisions, fallback decisions, and self-verification
  are exactly what the student needs to see. If a frontier trace is too large
  for the intended context, that is a data-composition question, not a reason
  to strip the reasoning.

Why it matters here specifically:

- Trial division, Fermat, Pollard rho, ECM, QS, and GNFS are distinguished by
  *when* they are chosen, not only by their code.
- The fresh-semiprime cases test generalization; the reasoning shows the search
  path that a memorized factor list would not contain.
- The fallback and failure cases are only learnable if the reasoning records
  why the first path failed.

---

## 8. Tests the architecture needs

Add these to `tests/test_seed_inventory.py` (or a dedicated test that follows
the same pattern). They must fail if model identity or input schema creates a
second path.

1. **Plan expansion**: 1,000 records, 1,000 unique IDs, 40 scenarios, one
   artifact contract, every lane tag present.
2. **Brief shape**: every brief starts with the `Program:`, `Category:`, and
   `Training tags:` metadata block; every dimension value appears.
3. **Reasoning instruction**: every brief contains the exact instruction to set
   `requires_reasoning` true.
4. **Priority**: factoring outranks security, security still outranks round
   three.
5. **One loader**: authoring a factoring seed and a security seed traverses the
   same `bundled_plan_records` → `documented_plan_items` → `seed_queue` path.
6. **No alternate path**: a seed from another program with the same schema
   still enters the same queue; the test must not special-case `Mathematics`.

Do not add a test that legitimizes a math-only queue, formatter, or validator.

---

## 9. Definition of done

- The release containing `plans/factoring-round-1.json` is installed.
- 1,000 `factoring-r1-*` seeds are authored and complete under the one seed
  queue; no partial seeds.
- Every seed carries `requires_reasoning: true`, the planned program,
  category, and training tags.
- A pilot of 20 seeds traced end-to-end with reasoning present and verifiers
  passing twice.
- The full plan traced through the one trace pipeline with the judge as the only
  acceptance decision.
- The open-weight comparison run is recorded per student model, with a per-seed
  delta against Fable.
- Accepted traces are formatted, privacy-processed, appended, and published by
  the existing path; the dataset card names the `Mathematics` program.
- No existing file was changed except the plan, the runbook, and the tests
  explicitly listed above.

---

## 10. Owner decisions to confirm before execution

1. **Scale**: 1,000 seeds (40 × 25) is the proposal. Confirm or resize before
   authoring begins; changing counts after authoring starts leaves partial
   families.
2. **Frontier timeout**: `teacher.timeout_s` 21600 (6 h) is a proposal for the
   RSA-2048/fresh-4096-bit family. Confirm the actual wall clock.
3. **Step-down on frontier retries**: the default is xhigh → medium → low. For
   frontier seeds, a medium or low retry may be wasted; choose whether to keep
   the default or disable step-down for that wave.
4. **Public vs fresh controls**: the plan requires both. Confirm that fresh
   semiprimes may be generated at authoring time and kept only in
   `verification/`.
5. **Student models**: name the exact open-weight runtimes for the gap
   comparison. The comparison itself must use the one pipeline with a different
   trace-author configuration, not a new path.

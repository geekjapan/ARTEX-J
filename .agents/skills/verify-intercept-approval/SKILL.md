---
name: verify-intercept-approval
description: Verify ARTEX approval decision races after changes to HandleAsk, Decide, pendingManager, ResolveIntercept, or their guard callers. Check first-decision immutability, permission returns, and delivery of early decisions using TLC and real Go/PostgreSQL probes.
---

# Verify intercept approval races

The first successful database decision must remain authoritative, and
`HandleAsk` may return true only when that decision permits the call. A violation
can execute a tool after a reviewer has denied it. An early decision must also
reach its waiting caller; losing it can leave a task stuck indefinitely.

This is a bounded TLA+ model check with executable correspondence checks against
the real Go code and PostgreSQL. It is not a proof of the Go program or the entire
interception system.

## Run from the repository root

```bash
python3 .agents/skills/verify-intercept-approval/scripts/check.py
```

Prerequisites: Python 3, Java 11 or newer, the Go toolchain required by `go.mod`,
and a running local Docker daemon. For example, on Debian, Java can be installed
with `sudo apt-get install --no-install-recommends default-jre-headless`.
The command downloads the SHA-256-checked TLC 1.7.4 distribution to
`$XDG_CACHE_HOME/artex-formal` (or `~/.cache/artex-formal`) on first use. This
distribution reports **TLC2 2.19, 08 August 2024**. It uses the pinned PostgreSQL
16 Alpine image digest in `scripts/check.py`; Docker may download that image.
The first Go build may download the repository's existing dependencies.

No application configuration or live database is read. A disposable local
PostgreSQL container uses an ephemeral loopback port and temporary storage. Each
probe gets its own database. The runner removes its container on success or
failure. Missing dependencies, a stale coverage hash, compiler errors, and
database startup failures are failures, never skipped passes. After a hard kill,
inspect `docker ps -a --filter name=artex-formal-` and remove only the abandoned
container from that run.

For changes to the model or runner, replay the sensitivity checks as well:

```bash
python3 .agents/skills/verify-intercept-approval/scripts/check.py --self-test
```

That command disables three safeguards separately in the model and in temporary
Go source overlays, expects the corresponding failures, then reruns the restored
Go implementation. It never changes the checked-out product files. Source
overlays add two scheduling callbacks to `HandleAsk`, immediately before channel
registration and the timeout UPDATE, so the probes force those interleavings
without depending on timing. They do not change the baseline decision logic.

## Coverage and synchronization

Last confirmed source commit: `91e65c25a694cce30d40b63ab52bd1e5634ec968` (2026-10-23 UTC).
The hashes in [coverage.json](coverage.json) match this committed source and the
source exercised by the passing verification. The runner rejects later changes
until the model and probes have been reviewed.

| Production code | Model / probe coverage |
| --- | --- |
| `db/intercept.go`: `CreateInterceptPending`, approval query columns/joins | `Insert`; one new pending row, joined detail read; probes create real rows. |
| `db/intercept_detail.go`: `ResolveIntercept`, `GetInterceptDetail` | `Resolve`, `HumanResolve`, `TimeoutResolve`, `CancelResolve`, `Read`, `TimeoutRead`; one SQL UPDATE is atomic, with `status='pending'` as compare-and-set. Probes cover all 24 serial orders of four attempted resolutions and 20 concurrent four-writer races. |
| `intercept/intercept.go`: `pendingManager.add/resolve/remove` | `Register`, `HumanTake`, `HumanSend`, `Cleanup`. Mutex-protected take/delete is separate from the buffered-channel send after unlock. |
| `intercept/intercept.go`: `Decide` | Only a successful resolution publishes a notification. Duplicate decisions return `ErrAlreadyDecided`; real probes check this. |
| `intercept/intercept.go`: `HandleAsk` | `Read`/`AfterRead`, `Receive`, timeout and cancellation steps. The read after registration recovers early decisions; a losing timeout reads the winner. Real probes force early allow/deny and denial immediately before a timeout-allow UPDATE. |
| `guard/guard.go`: `applyIntercept` ask branch | Reviewed caller: false blocks, true permits proceeding. This caller is hash-tracked but not executed by the probes. |

`coverage.json` is checked before execution. On a mismatch, inspect the diff of
the covered functions, their callers, and the SQL before changing any hash. Update
the model, probes, and this table to describe intended changes. Recompute hashes
with Python's `hashlib.sha256(Path(path).read_bytes()).hexdigest()` only after that
review. Run the normal command and `--self-test`. Move `sync_commit` in
`coverage.json` and the commit above forward only after confirming the model
describes that commit. If verification uses uncommitted code, keep that fact and
record its hashes rather than claiming the commit alone was verified.

## Bounds and assumptions

- One newly inserted approval row, one waiting `HandleAsk`, and two human
  `Decide` calls (one allow, one deny), each called once. The worker can choose
  its timeout or cancellation branch once. Initial states cover timeout disabled,
  timeout-allow, timeout-deny, and cancellation enabled/disabled.
- `FirstDecisionWins`: at most one successful settlement; stored status and
  effective action remain those of that first settlement. “First” means the
  successful SQL UPDATE, not the earliest click or request arrival.
- `NoUnapprovedReturn`: an allow return requires a winning allow action, which
  can be a configured timeout-allow policy. This does not require human consent
  for every allow. Cancellation can conservatively return false even after a
  winning approval; equal return/database decisions are not required.
- `Terminates` and deadlock checking assume eventual human participation or a
  timeout/cancellation, weak fairness, and completion of all supporting calls.
  The model makes both human calls available. Production intentionally waits
  indefinitely if no one decides and timeout/cancellation are absent.
- One live interceptor instance shares one channel registry with both decision
  handlers. PostgreSQL statements finish successfully and observe committed
  state; its UPDATE predicate serializes competing row changes. The model splits
  SQL, registration, re-read, mutex-protected channel capture, and channel send
  into separate steps. Combining local operations between them removes no shared
  approval-state access.

Excluded: process crashes/restarts, errors or indefinitely blocked database or
activity-publication calls, decisions routed to another process, row deletion or
archive restore, legacy writers, malformed persisted audits, other isolation
levels, multiple approvals, rule matching/LLM judgement, authentication, actual
tool side effects, and execution-result correlation (`CompleteIntercept`). In
particular, `DecideInterceptPending` is an unconditional legacy setter with no
current callers; it is outside this protocol. Adding a caller to it requires
reassessing the model. Cancellation is not an atomic guarantee that no subsequent
tool execution occurs.

## Diagnose a failure

Read the failing transition and corresponding production method before deciding
whether it is a product bug or an incorrect model. Keep a product-code violation
as a finding; do not weaken a property or fix product code without authorization.
An intentional protocol change needs a justified new property and fresh mutation
evidence, not merely a passing model.

The three known broken variants provide readable counterexamples:

1. Remove `AND status='pending'`: a reviewer denies, then another actor allows
   the same row. Both settlements report success; `FirstDecisionWins` fails.
2. Remove the re-read after channel registration: a decision commits and tries
   to notify before registration, finds no channel, then the worker registers
   and waits forever with timeout/cancellation disabled. TLC detects deadlock;
   the real-code probe detects the lost early decision using a watchdog.
3. Let a losing timeout return its own configured action: a timeout-allow branch
   is selected, a reviewer commits denial, then the timeout UPDATE loses. If the
   worker returns its local allow instead of reading the winner,
   `NoUnapprovedReturn` fails.

Unexpected runtime failures preserve logs, overlays, and TLC output in the
reported `/tmp/artex-formal-failure-*/evidence` directory. Expected mutation
failures count as success only when the specific invariant/deadlock marker or
runtime assertion is present; a parse or compile error never counts.

See [verification.md](verification.md) for the initial run evidence. Use
`/maintain-formal-verification-skill` to reconcile this verification after changes
that did not recheck it.

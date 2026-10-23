# Verification evidence

Initial run: 2026-10-21 UTC. Latest confirmed run: 2026-10-23 UTC.
Current source identity is recorded in `coverage.json`. The initial run used
uncommitted source, which was subsequently committed as recorded below.
Verification work has not changed the covered production files.

## Target and tool

The approval gate controls whether an autonomous tool action may proceed. A
reviewer/timeout race can therefore cause a more consequential failure than
duplicated streaming output or a delayed notification. The selected property is
that the first successful approval settlement cannot be overwritten and a worker
cannot return allow after a winning denial. Recovery of pre-registration
decisions is also checked.

TLA+ models the small concurrent protocol rather than arbitrary Go execution.
[TLC](https://github.com/tlaplus/tlaplus) explores its interleavings. The runner
pins the [1.7.4 tool distribution](https://github.com/tlaplus/tlaplus/releases/tag/v1.7.4)
by SHA-256. This avoids introducing a Go verifier that cannot cover the actual
PostgreSQL/channel boundary. Go/PostgreSQL probes check the production methods,
and source overlays provide controlled counterexamples. They are evidence for
the manual correspondence, not a mechanically proven refinement relationship.

## Results

`python3 .agents/skills/verify-intercept-approval/scripts/check.py --self-test`
completed successfully using OpenJDK 21.0.12.1, Go 1.27.1, and the pinned
PostgreSQL 16 image.

| Check | Observed result |
| --- | --- |
| Baseline TLC | 6 initial states; 4,838 generated states; 2,173 distinct reachable states; complete state graph depth 15; no invariant, deadlock, or temporal error. |
| Serial database settlements | All 24 permutations of four actors preserved the first decision and rejected subsequent settlements. |
| Concurrent PostgreSQL settlements | 20 four-writer races each produced exactly one winner and matching stored status/action. These are runtime probes, not exhaustive scheduler exploration. |
| Actual `HandleAsk` / `Decide` | Allow, deny, and conflicting duplicate decisions behaved as expected. |
| Forced early decision | Both allow and deny committed before channel registration reached the caller without waiting for its watchdog. |
| Forced timeout race | Manual denial committed immediately before a timeout-allow UPDATE; the caller returned false. |
| Restored baseline | All Go/PostgreSQL probes passed again after the three overlay mutations. |

Each modeled property was also seen to fail:

| Deliberate real-code mutation and corresponding model switch | TLC failure | Go/PostgreSQL failure |
| --- | --- | --- |
| Remove `AND status='pending'`; `GuardPending=FALSE` | `FirstDecisionWins` invariant violated | `FIRST_DECISION_CHANGED` |
| Disable the saved-decision re-read; `ReadAfterRegister=FALSE` | Deadlock reached | `LOST_EARLY_DECISION` |
| Return local timeout action after losing settlement; `TimeoutReadsWinner=FALSE` | `NoUnapprovedReturn` invariant violated | `NO_UNAPPROVED_RETURN` |

All mutations were in temporary compiler overlays. Each model mutation used a
temporary configuration. No product source needed restoring on disk, and the
owned test container was removed. The initial runner caught a test-environment
startup race (PostgreSQL's temporary initialization server became ready before
the final TCP server); readiness now checks the final TCP endpoint. That was a
harness failure, not an application finding.

## Findings and limits

No violation was found within the documented model and runtime probe scope.
This does not cover crashes, database errors, multi-process notification routing,
arbitrary numbers of requests, or actual tool execution. In particular, liveness
assumes a decision eventually occurs and supporting calls return. Read
`SKILL.md` for the complete assumptions before using these results to assess a
change.

A read-only independent review checked model/source correspondence and identified
these necessary qualifications: eventual human participation, a shared
interceptor instance, completing support calls, and the distinction between a
winning timeout-allow policy and human consent. Those qualifications are recorded
in the skill; the reviewer did not independently execute the checks.

The final harness review also caught a possible false pass when a lost denial
notification returned false only after watchdog cancellation, and gaps in
failure-evidence preservation and failed-startup cleanup. These were corrected.
The full self-test passed again. Injected runner failures separately confirmed
that model-failure evidence survives and a partially started owned container is
removed.

## Comment-only maintenance on 2026-10-21

The no-comments pass removed comments from `intercept/intercept.go` and
`guard/guard.go`. Their Go non-comment token sequences are identical to the
previous verified working-tree snapshot. The other covered files are unchanged.
The initial rerun correctly stopped with `STALE COVERAGE`; this was verification
metadata drift, not a protocol finding. After reviewing the token comparison,
the source hashes were updated without advancing the base commit or changing
any property, model transition, or bound. The full self-test passed again,
including all three model mutations, all three real-code mutations, and the
restored baseline. Status: in sync.

The verified source was subsequently committed as `ac670b2c5baf5359faab6c7c9d660745ae0ca442`. The committed
blobs match the verified hashes, so the synchronization record now names that
commit. No model, property, bound, or executable probe changed in this update.

## Revalidation on 2026-10-23

The approval gate remains the highest-consequence target: a losing timeout must
not authorize a tool after a winning denial. The existing skill already covers
that protocol, so this run revalidated it instead of adding a duplicate skill.

Compared all four covered files between `ac670b2c5baf5359faab6c7c9d660745ae0ca442`
and `91e65c25a694cce30d40b63ab52bd1e5634ec968`: no changes. Re-read
`HandleAsk`, `Decide`, `pendingManager`, `ResolveIntercept`, and the guard's ask
branch against the model's atomic steps. All recorded SHA-256 values also match
the working tree and the committed blobs. Advanced the synchronization commit
only after this correspondence review and the successful self-test.

The full `--self-test` passed with OpenJDK 21.0.12.1 and Go 1.27.1. Baseline TLC
again explored 2,173 distinct states from six initial states (4,838 generated,
depth 15). All three model mutations and corresponding actual Go mutations
failed with their expected property-specific markers. The restored implementation
passed the 24 serial orders, 20 concurrent four-writer races, early allow/deny,
and losing-timeout probes. The normal one-command check also passed after the metadata update. Skill
frontmatter validation and `git diff --check` passed. The disposable PostgreSQL
containers were removed.
No product finding was discovered within this scope; properties, bounds, model,
and executable probes are unchanged. This is not a verification of the Azure
deployment, authentication, LLM decisions, or actual tool side effects.

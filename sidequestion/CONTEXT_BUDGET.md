# Side-question history and context budgets

Updated 2026-09-11. The previous implementation treated request JSON character counts as token counts and inherited the main task's 32K output reservation. This rejected valid side questions early when contexts contained substantial HTML, JavaScript, or tool output.

This English document translates the upstream technical guidance previously provided in Chinese and Korean. Validation below records historical results, not a new test run.

## Open-source references

- [Grok CLI side-question context](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/agent/agent.ts#L739) extracts recent user and assistant text within an approximately 2,000-character budget, truncating each item to 400 characters. This path does not retain a continuous side-question history.
- [Grok CLI independent requests](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/utils/side-question.ts) use a separate cancellation signal, an output cap of 2,048 tokens when supported, and no tools.
- [Grok CLI main-session compaction](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/agent/compaction.ts) estimates tokens, retains recent content, merges new content into an earlier summary, and handles truncation across turn boundaries.
- [OpenCode session compaction](https://github.com/anomalyco/opencode/blob/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b/packages/core/src/session/compaction.ts) estimates the entire request, reserves output and a buffer, combines recent content with a rolling summary, and sends summary requests without tools. Its defaults reserve 8,000 tokens for recent content and cap summary output at 4,096 tokens.
- [OpenCode overflow recovery](https://github.com/anomalyco/opencode/blob/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b/packages/core/src/session/runner/llm.ts) runs only before assistant output starts. A recovered call does not enter the same recovery path again.

ARTEX draws on independent output budgets, recent content with rolling summaries, and bounded recovery. It retains norma v0.3.6 structured messages and tool pairing. It does not copy Grok's text-extraction approach or write OpenCode-style compaction events into ARTEX's main transcript.

## Request budgets and execution

- Message estimates follow norma's content-block approach, using UTF-8 bytes with a 4/3 margin. System prompts, tool schemas, and message framing add overhead. This is an estimate, not the model's exact token count.
- Side-question output defaults to a maximum of 8,192 tokens and does not exceed the main configuration's existing output cap. `ARTEX_BTW_MAX_OUTPUT_TOKENS` accepts 256 through 32,768. It does not change the product default model or main-task parameters.
- The input budget is the context window minus the output cap and safety margin. An unknown window uses the platform default of 200K. The margin is 5% of the window, with a minimum of 128 and maximum of 8,192 tokens.
- Successful exchanges load in increasing ordinal order, at most 20 per batch. At most 20 exchanges remain verbatim, using no more than one quarter of the input budget or 16K tokens.
- Exchanges beyond the budget enter a rolling summary with provenance and context timestamps. Earlier assistant answers are not fresh tool evidence. The latest main snapshot takes precedence in a conflict.
- If the main context remains too large, only older messages in the copy are summarized. Up to 8K recent tokens remain. A cut never splits a tool call from its result. If one group is too large, the entire group enters the summary.
- Summary inputs are split safely at UTF-8 boundaries to fit the remaining window. Summary output is capped at 2,048 tokens. Empty, truncated, tool-calling, or over-budget summaries are not cached. Each side question permits at most 12 summary calls within the same 120-second timeout. Reaching the cap produces an explicit failure.
- The first context-overflow response can trigger one compaction and retry, only before any text or tool call is emitted. Recovery stops if the estimate does not shrink. Other model errors and partially streamed responses do not trigger recovery.
- All reported usage accumulates on the same side-question request, including summaries, failed attempts, and cancellation. If the provider omits usage, it is recorded as zero. Estimates are not presented as measured usage.

## Persistence and UI

`side_question_sessions.memory` stores the rolling history summary, summarized ordinal, and main-context summaries cached by snapshot identity. `side_question_requests.context_info` stores the preparation stage, replayed exchange count, summary use, and budget estimates.

Summaries persist only while the original request is running and its clear version still matches. Clearing removes caches and prevents late writes from restoring them. New snapshots do not reuse old snapshot summaries. Summary fields are included in v3 task archives. Older v3 archives missing those fields restore empty objects. v1 and v2 remain compatible.

POST admits the request before preparation and compaction run in the background. Preparation holds neither the admission lock nor a database transaction. SSE and history show preparation, history summarization, snapshot compaction, and answer stages. Compaction failure becomes a terminal request failure. The frontend retains the error and restores the failed question as a draft without a floating toast over the input. History polling does not clear submission errors.

## Historical validation

The following results were recorded on 2026-09-11:

- Automated tests passed for replaying 19, 20, 21, and 50 exchanges, retaining conclusions older than 20 exchanges, and reusing summary caches after restart.
- Automated tests passed for long Chinese responses and code contexts, request-budget splitting, tool pairing, snapshot immutability, and cache invalidation on new snapshots. Chinese content here was a historical stress-test input.
- Automated tests passed for summary failure, cancellation, truncation, excessive length, tool returns, clear races, call caps, one-time overflow recovery, and no retry after partial streaming.
- An isolated PostgreSQL database passed pagination, restart, v1/v2/v3 archival, cache and budget metadata restoration, older v3 archives without new fields, and 20 parent sessions sharing four request slots.
- The candidate Go service build, frontend TypeScript check, Biome checks on changed components, and a production Next.js build in a separate directory passed.
- A standalone UI fixture was checked in the embedded browser at 1280 × 720 and 390 × 844. Checks covered summarization progress, summary-scope guidance, draft recovery after failure, no floating error toast, no horizontal overflow, and no console errors. The temporary fixture was removed.
- Read-only replay of existing local Worker snapshots passed the new budget check. Worker #3's 293,085-character snapshot was no longer rejected by the local character count. No external model was called for this check.
- A proposed real-conversation test sending a private Worker snapshot to Grok was rejected by automatic approval review and did not run. It is not a passing result.
- At 00:37 on 2026-09-11, the local backend was restarted at the user's request with its existing database, data directory, and login configuration. The executable and candidate SHA-256 hashes matched. Backend and frontend-proxy `/api/health` responses were healthy.

The recorded verification commands used an isolated test database:

```sh
go test -race ./sidequestion ./db ./server -run 'TestSide|TestCheckpoint|TestSnapshot|TestBuildRequest|TestService|TestMainSide|TestTaskArchive' -count=1
go build ./cmd/artex
npx tsc --noEmit
npm run build -- --webpack
```

The frontend production build used a separate copy to avoid overwriting the preview's `.next`. The candidate was `/private/tmp/artex-btw-budget-candidate`, copied to `/private/tmp/artex-btw-preview/artex` for execution. The original binary was backed up as `artex.before-context-budget` in that directory. These are historical artifact paths, not files shipped by this repository.

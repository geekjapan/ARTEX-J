# ARTEX `/btw` side questions

Conversations, task MainAgents, and Workers launched directly by the current task each support side questions separately from their main conversation. Enter `/btw question` in the main input to submit a question. Enter `/btw` alone or select **Side questions** to open the history. The panel is a resizable sidebar on desktop and a drawer on mobile.

Responses use a snapshot of the agent context selected when the question is submitted. The panel supports streamed responses, follow-up questions, cancellation, and clearing history. Closing the panel, refreshing the page, or disconnecting SSE does not cancel the model request. Cancellation affects only the current side question. Clearing cancels the request and deletes side-question history, while retaining the main context snapshot.

This English document translates the upstream design guidance previously provided in Chinese and Korean.

## Implementation scope

The implementation uses Go, norma v0.3.7, Next.js, and the existing Markdown, ResizablePanel, Drawer, and AlertDialog components. It does not modify norma or add dependencies for side questions. Planner sessions, Workers inherited from another task, and promotion of tool subtasks are outside this scope.

```mermaid
flowchart LR
    A[Main agent QueryDeps] --> B[Actual provider binding]
    B --> C[Immutable structured snapshot]
    B --> D[Normal main-agent tool loop]
    C --> E[(Latest snapshot in PostgreSQL)]
    E --> F[Snapshot + recent successful exchanges + question]
    F --> G[SideQuestionService single provider request]
    G --> H[(Separate history and usage)]
    H --> I[Cumulative response SSE and side-question panel]
```

- `capture.go` marks main-loop requests only at `Options.Deps.CallModel` and `CallModelSync`. The provider decorator sits inside each model, after the routing pool selects it, so the snapshot records the actual model. Compaction and summarization requests do not overwrite the snapshot.
- Snapshots publish at request start, completed model response, and terminal execution state. Partial responses do not publish. Tool calls retain their pairing through norma's `MessagesForAPI`. Tool results enter the snapshot at the next main model request or terminal state. An interrupted stream retains the previous valid boundary.
- A JSON deep copy preserves structured messages, system prompts, tool definitions, and generation parameters. Model inference holds neither a snapshot lock nor a database transaction.
- `SideQuestionService` calls the individual provider. It can first summarize side-question history. For the final answer, it compacts and retries at most once after the first context overflow, only if no text or tool call has been emitted. It creates no agent session and connects to no tool executor, main transcript, activity stream, task graph, or task model-fallback chain. Answer requests retain tool definitions for compatibility with structured tool context. Summary requests omit tools. Newly returned tool calls have no execution path.
- At most one request runs per parent session and four per service process. Each request has a 120-second timeout and an independent cancellation context under the service lifecycle.
- Requests retain a model-profile reference and a non-sensitive identity summary. Credentials are resolved from the existing configuration at request time. If the profile is deleted or its model, protocol, or address changes, the main agent must run again to refresh the snapshot. Tests do not change the product's default model.

## Persistence and recovery

`db/schema.sql` creates `side_question_sessions` and `side_question_requests`. The session table stores the parent resource, latest snapshot, run number, version, and clear version. The request table stores the question, cumulative response, status, model, snapshot timestamp, usage, event sequence, and pagination ordinal.

The parent key is a conversation ID or a combination of task ID, exploration ID, and intent ID. Workers do not use reusable execution-slot names.

Snapshot writes coalesce per parent session and flush every 250 milliseconds. The database compares `(run_id, version)` so stale versions cannot overwrite newer ones. The selected snapshot is persisted again immediately before admission. A successful write releases the large in-memory snapshot. A failed write retains the unpersisted version. Cumulative responses flush at most every 250 milliseconds as stream events arrive, and immediately at terminal state, with bounded retries on database errors.

On startup, requests left `running` become `interrupted`. Persisted partial responses and usage remain, and requests do not restart automatically. The latest persisted context can answer the next question immediately. Older sessions without snapshots require the main agent to run first. Context is not reconstructed from UI activity history.

Clearing increments the clear version and deletes requests. Conditional updates prevent late callbacks from restoring cleared data. Physical parent deletion uses foreign-key cascades. Logical Worker deletion removes its side-question data in the same transaction and rejects later snapshots. Task archival first blocks new requests, waits for the main flow to stop, cancels side questions, and waits for persistence. Archive format v3 remains compatible with v1 and v2 archives without side-question tables.

History is retained in full and returned in pages of at most 20 requests using ordinal cursors. Model requests replay at most 20 recent successful exchanges, bounded by the token budget. Older exchanges enter a separate rolling summary. If the main context exceeds the budget, only the older part of the side-question copy is summarized. Recent structured tool calls and results remain. Summarization, preparation progress, and usage share the same concurrency, cancellation, and 120-second timeout limits. See [Context budget](CONTEXT_BUDGET.md).

## HTTP contract

The following parent paths use existing authentication and resource validation:

- `/api/conversations/{id}`
- `/api/tasks/{id}/chat`
- `/api/tasks/{id}/intents/{iid}`

The endpoints behave as follows:

- `GET {parent}/side-questions?before={ordinal}` returns newest-first `items`, active execution state in `current`, snapshot metadata in `snapshot`, and `next_cursor`. A zero cursor denotes the latest page or the absence of a next page.
- `POST {parent}/side-questions` accepts `{ "question": "...", "client_request_id": "UUID" }`. A new request returns its object with HTTP 202. An identical ID and question returns the existing object with HTTP 200.
- `DELETE {parent}/side-questions` cancels and clears the parent's side-question exchanges.
- `GET /api/side-questions/{requestID}/events` emits `snapshot` SSE events. Each `id` is an increasing sequence, and `data` contains the full cumulative request object. Clearing emits `cleared`.
- `POST /api/side-questions/{requestID}/cancel` explicitly cancels a request. Its terminal state is available in history and SSE.

Questions are limited to 4,000 characters. Missing snapshots, changed model profiles, busy parent sessions, and conflicting idempotency IDs return HTTP 409. The global concurrency limit returns HTTP 429. SSE connections start with cumulative state, so clients do not depend on earlier text fragments. The frontend merges responses by request ID and sequence, and discards old callbacks when the parent changes or history is cleared.

## Validation and references

[Validation records](VALIDATION.md) describe automated checks, real-model use, and known limitations.

The independent request design references [Grok CLI's side-question implementation at a pinned commit](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/utils/side-question.ts). Execution isolation references [OpenCode at a pinned commit](https://github.com/anomalyco/opencode/tree/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b). ARTEX uses norma's structured messages for context rather than reconstructing text from frontend logs.

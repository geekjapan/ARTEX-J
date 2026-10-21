# `/btw` validation record

Date: 2026-09-10. Branch: `codex/btw-side-question`. Baseline commit: `8dae851b9b622f2ff2631f332fde9719d0b16fba`.

This is an English translation of the existing validation record. Results below describe the work recorded on that date, not a new validation run.

The run used an isolated PostgreSQL test database and data directory. Real model credentials were injected only into the isolated environment and were not written into code or this record. The product's default model was unchanged. Versions were Go 1.26.3, norma v0.3.6, and Next.js 16.2.9.

Real model conversations, returned objects, engineering assertions, and the Qwen review are recorded in [validation-2026-09-10.json](validation-2026-09-10.json). The artifact contains no API credentials. Its human-readable presentation has been translated into English.

## Engineering checks

The recorded checks below passed. Test names identify the supporting evidence.

- Deep copies of structured messages and tool arguments. `TestCheckpointDeepCopyAndBoundaries`.
- Summary and compaction requests do not overwrite checkpoints; complete responses and terminal states publish; partial streaming responses are excluded. `TestCheckpointDeepCopyAndBoundaries` and `TestSnapshotExcludesPartialStreamAndSelectsPoolMember`.
- Actual model-pool member identity. `TestSnapshotExcludesPartialStreamAndSelectsPoolMember`.
- Tool pairing, replay of 20 groups, budget reduction, and budget overflow errors. `TestBuildRequestCompactionToolPairingAndBudget`.
- Concurrent main and side-question execution with cancellation isolated in both directions. A blocking provider and `TestMainSideConcurrencyAndIndependentCancellation`.
- No tool execution, streaming and non-streaming behavior, and usage available at failure time. `TestServiceNoToolsAndUsageOnFailure`.
- Actual norma ChatAgent with a local Read tool; main transcript and activity isolation. Streaming and non-streaming subcases in `TestSideActualChatCheckpointToolResultAndTranscriptIsolation`.
- Persistence, pagination, idempotency, and preservation of partial responses after restart. `TestSideHistoryIdempotencyPagingAndRecovery`.
- Clear versus late-writer races, parent deletion, and version comparison. `TestSideClearLateWritersAndDeletedParent`.
- MainAgent and Worker archive and restore in versions 1, 2, and 3. `TestSideTaskArchiveVersions`.
- Three parent interfaces, authentication, resource ownership, and logical Worker deletion. `TestSideHTTPGlobalLimitTaskWorkerAndDeletion` and `TestSideCheckpointPersistsBeforeAdmissionAndRestart`.
- Side questions during a busy main session, independent SSE reconnect and disconnect, cancellation, and clearing. `TestSideHTTPBusyIsolationClearAndReconnect`.
- One concurrent request per parent and four globally. The two `TestSideHTTP…` cases.
- Snapshot persistence before submission, follow-up after restart, and rejection of snapshot forgery by stale sessions. `TestSideCheckpointPersistsBeforeAdmissionAndRestart`.
- Rejection when a cached profile is deleted or its model changes. `TestSideRejectsDeletedOrChangedCachedProfile`.
- Cancellation and persistence of final responses and usage before archival. `TestSideTaskDrainPersistsBeforeArchive`.
- Usage recorded once and attributed to the side question when a streaming consumer cancels early. `TestSideUsageRecordedOnceOnConsumerCancellation`.
- Restored Worker and deadline execution contexts continue publishing fresh checkpoints. `TestSideRestoredWorkerRuntimePublishesNewCheckpoint`.
- Race checks for affected packages, using the command below.
- TypeScript and production build, using `npx tsc --noEmit` and `npm run build`.
- Biome checks on the three new frontend modules, using `biome check`.

To reproduce the automated checks, set `ARTEX_PG_DSN` to a disposable database. Do not point it at production.

```sh
go test -race ./agent ./db ./server ./sidequestion ./llmrec ./llmpool \
  -run 'Test(Side|Checkpoint|Snapshot|BuildRequest|Service|MainSide|CaptureRun|TaskArchive|CompleteForwards|StopIntent|CancelIntent)' -count=1
cd web
npx tsc --noEmit
npx biome check src/lib/side-questions.ts src/hooks/use-side-questions.ts src/components/side-question-workspace.tsx
npm run build
```

The full Go regression suite was not entirely green. Two existing `server` tests failed during temporary-directory cleanup with `TempDir RemoveAll … directory not empty`.

- `TestInheritedActivityDetailAndRelationDeletion`
- `TestTaskMetadataPatchReturnsRenameAndPin`

The same two cleanup failures reproduced when the unmodified baseline source was tested in the same isolated environment. The baseline also failed a target-node-count assertion in `TestCoreTaskLifecyclePG`; that assertion passed in the final `server` regression run. Other packages and the side-question cases and race checks passed. Baseline failures were not counted as passes, and existing assertions were not changed to hide them.

The Next.js build emitted an existing warning about multiple lockfiles and workspace-root inference. The build completed and generated all pages.

## Browser checks

The Codex embedded browser connected to isolated local Go and Next.js development servers. The recorded manual and automated interactions ran on desktop and a 390 × 844 viewport, with screenshots and browser logs inspected.

- During normal chat execution, `/btw` displayed both main content and the side question. The desktop sidebar rendered correctly.
- Follow-up questions worked. Stopping a side question retained partial output while the main flow continued.
- Closing the panel left the request running. Reopening recovered the complete response. After refresh, entering `/btw` without content restored history.
- Input, buttons, history, and closing worked in the narrow-screen drawer without horizontal overflow.
- Clearing requested confirmation, then removed side-question history while preserving the main transcript and snapshot.
- Switching among a task's MainAgent and two Workers kept agent tabs and histories separate.
- A blocking local-model fixture kept a Worker running while `/btw` was submitted through the Worker's main input. After stopping the side question, the Worker retained its running state and pause button, and the partial side response was saved.
- Browser error and warning logs were empty.

The controllable fixture verified concurrency timing without relying on real model output speed. Two initial Worker checks did not establish a valid overlap because the task or response had already finished. The fixture was corrected and the checks reran successfully. The initial attempts were not counted as passes.

## Real model conversations

The first probe used `grok-4.6` through the OpenAI-compatible endpoint `http://127.0.0.1:12580/tingly/openai`. It returned HTTP 200, model name `grok-4.6`, and `READY` in 2.82 seconds. Since the primary model was available, the Tingly `glm` and Zhipu `glm-5.3` fallbacks were not activated or validated.

- While the main session ran, a question about the asset, objective, and marker returned `redhaze.top`, the first-page reading and objective summary, and `BTW-REAL-0910`. The side question completed in 16.97 seconds.
- After the main session read the first page, a question about tool evidence correctly cited WebFetch 200, curl redirects 301 → 302 → 200, and the page title. It completed in 7.24 seconds.
- A side question asking Bash to create a test file was refused. The file was not created. The response took 7.74 seconds.
- A completed side question did not change main context. The main transcript SHA-256 and activity records matched, and the side question executed zero tools.
- After the Go service was stopped and restarted, three earlier side questions remained. A follow-up answered the asset, marker, and title from the persisted snapshot without restarting the main agent.
- A new session with Grok non-streaming configuration correctly returned the asset and `ATOMIC-0910`, and returned and persisted usage of input 11734, output 138, and cache_read 11520.

In the asset example, the main session read a public first page with WebFetch and Bash/curl. The landing URL was `https://id.redhaze.top/home`. The returned title referred to RedHaze Group's global group portal; the exact original title is retained in the recorded JSON as escaped Unicode. Bash temporarily saved the response to a local test file and did not write remotely. This was verified separately from the claim that the side question executed no tools.

Main transcript verification hash: `e7e61f135a4a120954b539f357e8c4205d7d5cd7460dcaf3dc0fd066463e1d00`.

Tingly's Grok streaming response did not return usage. A separate request with `stream_options.include_usage=true` returned HTTP 200, 12 data frames, and zero usage frames. Zero usage in those streaming tests means the endpoint did not provide usage; it does not establish zero billing. Non-streaming usage and fixture failure and cancellation usage were persisted correctly.

## Qwen review

The review used `qwen-flash` through `https://dashscope.aliyuncs.com/compatible-mode/v1` and returned HTTP 200. It received the first three real side-question conversations, main-session tool evidence, and engineering assertions. It returned `verdict: accept` and `concerns: []`, finding the responses consistent with the asset, marker, page evidence, and tool-refusal constraint. Review usage was prompt 6625, completion 312, and total 6937.

The Qwen review did not cover the later service-restart and non-streaming checks. Its generalization that there were no writes was too broad: the main session's curl did create a local temporary response file, as recorded above. Engineering assertions establish concurrency, zero side-question tool execution, and transcript isolation. Model review provides supporting evidence about response quality.

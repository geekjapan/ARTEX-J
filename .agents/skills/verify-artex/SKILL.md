---
name: verify-artex
description: ARTEXのWeb UIでクラシック／モダン切替、ダッシュボードのヒント、タスク進捗への導線を変更した際に、Chromiumでユーザー操作と状態保持を検証する。
---

# Verify ARTEX

## Launch

Start at the repository root. Read [the feature map](features/README.md), then run one journey:

```sh
.agents/skills/verify-artex/scripts/verify mode
```

Use Node 24, npm, git, tar, Python 3 and Chromium. Set `CHROMIUM_BIN` if the executable is outside `/usr/bin/chromium`. Allow npm registry access for dependency installation. The command prints its evidence directory immediately.

The helper builds a disposable copy of the working web source with the repository's `NEXT_PUBLIC_MOCK=1 npm run build:static` configuration. Next exports HTML and JS into `out/`. A loopback static server binds an OS-assigned port. Each run starts with a fresh browser context. Mock mode provides its own auth token and seeded conversations, tasks and findings through the existing API adapter. No PostgreSQL migration or production credential is used. The Go service, CLI and real authentication are separate surfaces. This skill proves browser interactions on the shipped frontend with its mock backend.

## Doctor

The drive begins with a read-only browser check at the root URL printed in the server log. Require the root to land on the task list, the seeded task link **Perimeter recon** to appear, and the **モダン表示** switch to report `aria-checked=false`. This establishes that data and the application shell loaded. Inspect `01-doctor-classic.aria.txt`, the screenshot, build log, revision and working-tree status when diagnosing failures. Rerun the helper to doctor a fresh instance. An existing port or HTTP 200 alone is insufficient.

## Drive

Use `scripts/verify mode`, `scripts/verify tips` or `scripts/verify progress` from this skill directory. They exercise user-facing controls with Japanese accessible names. Each runs its own launch and doctor. Use the map to identify the required entry points. Missing controls, data or state transitions are failures. The helper exits nonzero.

## Evidence

Evidence defaults to `/data/workspace/artex-verification/<feature>.<unique-id>/`. Override the parent with `ARTEX_EVIDENCE_DIR`. Read the before/after PNGs, accessibility snapshots, Playwright trace and `result.json`. The trace records clicks and navigations. The mode check also reads the persisted cookie and exercises the subsequent landing route. The browser records and blocks unexpected external or `/api/` requests, and requires an empty list for a pass. Dependency downloads during launch are separate from browser traffic.

Capture proof through the actual route and controls. For future journeys involving a write, check its visible result after reopening it and observe the relevant persistence boundary. Mock behavior gives no proof of a production database write, live model result or real login. Record those as unverified until exercised separately.

## Cleanup

The launch helper owns the static server PID and temporary source, package installation and build directories. Its exit trap stops that PID, waits for it and removes the scratch directory on success or failure. The browser closes in the driver's cleanup. Keep logs and traces in the printed evidence directory. Confirm `result.json`, `05-end.png` and a nonempty `trace.zip` survive cleanup. A failure screenshot is diagnostic evidence, not a pass.

## Helpers

`scripts/verify mode` is the normal end-to-end entry point. Internally it invokes the executable driver as `scripts/drive.cjs "$playwright_core_dir" "$origin" mode "$evidence_dir"`, with the installed module directory, owned loopback origin and evidence directory created by the launch helper. Use the wrapper to allocate these together.

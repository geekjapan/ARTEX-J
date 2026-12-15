---
name: verify-artex-server
description: ARTEXの実サーバー（Goバイナリ＋PostgreSQL＋埋め込みWeb UI）を使い捨てで起動し、初期設定・ログイン・記録プロキシなど認証やDB書き込みを伴う変更をChromiumで検証する。モックUIだけで足りる画面変更は verify-artex を使う。
---

# Verify ARTEX server

This skill proves behavior on the real stack: the `artex` binary built from the working tree with the exported UI embedded, a private PostgreSQL cluster, real authentication and the recording proxy. It is the only browser verification skill of this repository: there is no mock-only sibling.

## Launch

Start at the repository root. Read [the feature map](features/README.md), then run one journey:

```sh
.agents/skills/verify-artex-server/scripts/verify setup
```

The helper prints its evidence directory first, then does all of this itself:

1. Starts a PostgreSQL cluster in a scratch directory with `initdb` and `pg_ctl`, bound to an OS-assigned loopback TCP port with password authentication and no Unix socket, and creates the empty `artex` database. The server creates its schema on first start. No seed data is needed: every journey begins at first run.
2. Copies the tracked and new files of the working tree, including pending edits, to a private directory inside scratch. It builds there the way `build.sh` does: `npm ci --ignore-scripts`, `npm run build:static` with the mock switched off, the export copied to `server/webui/dist`, then `go build -tags embedui`. The working tree gets no build output.
3. Starts `artex -addr 127.0.0.1:<port> -proxy 127.0.0.1:<port> -data <scratch>` with `env -i`, so no model key, proxy or `config.json` from your shell reaches it. Its `TMPDIR` points inside scratch, so the server's own temporary files are removed with it. It waits until `GET /api/ready` answers `{"ready":true}`, which pings PostgreSQL after the schema exists.

A run takes about four minutes with cold npm and Go caches, most of it the two builds, and about one minute once they are warm. Requirements: Go from `go.mod`, Node and npm, PostgreSQL server binaries (`initdb`, `pg_ctl`) and `psql`, Python 3, curl, tar and Chromium. Allow the npm registry and the Go module proxy. Set `ARTEX_PG_BIN` if the PostgreSQL binaries are outside `PATH` and `/usr/lib/postgresql/*/bin`. `psql` is taken from that directory when it is there and from `PATH` otherwise. Set `CHROMIUM_BIN` if Chromium is not at `/usr/bin/chromium`, `/usr/bin/chromium-browser` or `/opt/pw-browsers/chromium`.

As root (containers), PostgreSQL runs as the `postgres` OS user (`ARTEX_PG_OS_USER` overrides) and the server runs with real agent isolation, as in the Docker image. That needs a `TMPDIR` those users can traverse. Keep the default `/tmp`. The doctor then records `isolation: isolated`.

As a normal user the helper keeps the cluster under its own scratch directory. The server cannot isolate agents without root and refuses to start unless `ARTEX_ALLOW_UNISOLATED=1` is set, so the helper sets it for the disposable instance and the doctor records `isolation: degraded`. Set `ARTEX_EVIDENCE_DIR` if you cannot write `/data/workspace`. Both paths were run on Linux. On macOS all four journeys were run as a normal user, build included, with Homebrew PostgreSQL 16 (`ARTEX_PG_BIN=/opt/homebrew/opt/postgresql@16/bin`) and Playwright's Chromium (`CHROMIUM_BIN` set to the `Google Chrome for Testing` executable under `~/Library/Caches/ms-playwright/`).

Every port, the database cluster, the data directory and the keys belong to one run, so runs can go side by side. Never point the helper at a server or database you did not start with it.

While iterating on the skill itself you may reuse a binary with `ARTEX_VERIFY_BIN=/path/to/artex`. The run then records `REUSED` in `binary.txt` and proves nothing about the working tree. Omit it for a proof.

## Doctor

Each launch, and each restart inside a journey, runs a read-only check before the browser opens and appends it to `doctor.txt`. It requires: the server process this run started is alive; `/api/ready` reports ready; the start log names this run's build version on this run's port and proxy port; the engine reports `no LLM provider configured`; and `psql` can read the `settings` table. It also records whether the start was `isolated` or `degraded` and what `/api/auth/status` answers. After the first sign-in of a run, the driver opens **環境設定** from the account menu and requires this run's version string there before it trusts the instance.

Read `doctor.txt` and `server.log` first when a run fails. A port that answers, or HTTP 200 alone, is not a healthy instance. To doctor a fresh instance, run the helper again.

The `no LLM provider configured` line matters. This server launches autonomous agents when a task is created. With no model configured they cannot act, and no journey in this skill creates a task.

## Drive

Run `scripts/verify setup`, `scripts/verify login`, `scripts/verify traffic` or `scripts/verify language`. Each one launches, doctors, drives and cleans up, and exits nonzero on any missing control, wrong status or wrong stored value. A sub-feature the journey can recover from is recorded under `failures` in `result-<phase>.json` and the rest is still driven. The run fails all the same. The journeys use the Japanese accessible names of the interface in a clean `ja-JP` browser context. They follow the routes a user takes: the root URL, the forms, the sidebar account menu, the system settings switch.

The helper generates the setup token, the administrator password and the database password for each run and passes them to the driver. Use the [feature map](features/README.md) to see which entry points a journey covers and which it leaves out.

To cover a new feature, add a phase to `scripts/drive.cjs`, a case to `scripts/verify`, and a file to the map. Keep the launch and the doctor as they are.

## Evidence

Evidence defaults to `/data/workspace/artex-verification/server-<journey>.<unique-id>/`. Override the parent with `ARTEX_EVIDENCE_DIR`. A passing run leaves:

- `result.json` with `passed: true` and, per phase, the list of statements that were asserted. It exists only when every phase passed. `result-<phase>.json` exists for every phase the driver started and names what failed. A failure during the build, the launch or the doctor leaves no result file: read the helper's stderr, `doctor.txt` and the logs.
- `<phase>-NN-<step>.png` and `.aria.txt` pairs taken before and after each action, and `trace-<phase>.zip` with every click and navigation.
- `doctor.txt`, `server.log`, `pg.log`, the build and install logs, `revision.txt`, `working-tree.txt` and `binary.txt` with the binary's SHA-256.
- For `traffic`, `target-origin.log`: the access log of the loopback origin the proxy was pointed at.

Proof standards for this skill:

- Go through the page and its controls. The driver calls the API directly only to read `/api/auth/status`.
- Pair every visible result with the stored one. The journeys read the `settings` table, and for the password the `users` table, with `psql` after each write and check the session after each sign-in and sign-out: the bearer token in local storage and the marker cookie of the same name.
- Prove refusal as well as success: the wrong setup token and the wrong password must be rejected and must store nothing.
- A value that has to outlive the process is checked after a server restart on the same database (`login`).
- The browser may talk only to the instance. Any other request is recorded in `result-<phase>.json` under `unexpected` and fails the run. Ordinary requests and WebSockets are also blocked. A redirect to another host is caught only after the browser followed it.
- The only network target is a loopback HTTP server the run starts itself. Do not point the proxy or a task at anything else from this skill.

The trace and the screenshots contain the run's generated token and password. They are worthless once the instance is torn down, but do not reuse them elsewhere.

Not proven here: task launch and anything an agent does, model calls, notifications, chat bridges, updates, the Docker image, a non-loopback bind and reverse-proxy deployments. Record those as unverified until exercised separately.

## Cleanup

The helper's exit trap runs on success, failure and interruption. It stops the server and the loopback origin by the PIDs it started, stops the PostgreSQL cluster with `pg_ctl -m fast stop` on its own data directory, copies `pg.log` into the evidence directory, and removes the scratch directories. It never kills by process name and never touches another instance. The evidence directory is left alone.

After a run, confirm `result.json`, the last screenshot and nonempty `trace-*.zip` files still exist in the printed directory, and that `ls -d "${TMPDIR:-/tmp}"/artex-verify*` finds nothing. A `<phase>-failure.png` is diagnostic evidence, not a pass.

## Helpers

`scripts/verify <setup|login|traffic|language>` is the entry point and the only thing you run. It invokes the executable driver as `scripts/drive.cjs "$playwright_core_dir" "$origin" <phase> "$evidence_dir"`, with `ARTEX_VERIFY_*` variables carrying the run's version string, secrets, `psql` URL, proxy address and loopback target. The driver cannot run on its own because the wrapper allocates all of those together.

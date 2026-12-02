# ARTEX server verification map

This directory is the maintained source for verifying user-facing behavior that needs the real server: authentication, values stored in PostgreSQL and the recording proxy. Read this index, then use the matching feature file as the recipe. Screen-only behavior that the frontend mock can show belongs to [`verify-artex`](../../verify-artex/features/README.md).

## Baseline

- Every journey starts from first run: an empty `artex` database, no administrator password, no model configured and traffic capture off.
- `scripts/verify <journey>` builds the working tree, launches one disposable instance, runs the doctor and drives the journey in a clean `ja-JP` Chromium context. Never drive an instance the helper did not start.
- The interface is the classic one, which is the default. The header must show the version string of the run before a page counts as the instance under test.
- A journey that needs an administrator performs the first-run setup through the page first. There is no seeded account.

## Proof and skip reporting

- Record the journey ID, the entry point used and the evidence directory with every report.
- A written value counts as proven only with its row read back from PostgreSQL. A value that must outlive the process counts only after a restart.
- A missing control, an unexpected status or an unmet precondition is a failure. Report it with the reason. Do not report an entry point as verified through a different path.

## Journeys

| Journey | User-facing entry points | Command argument |
|---|---|---|
| [First-run administrator setup](setup.md) | Root URL on a fresh database, `/setup` form | setup |
| [Sign in and sign out](login.md) | Root URL after setup, `/login` form, terms dialog and checkbox, sidebar account menu | login |
| [Traffic capture and the recording proxy](traffic.md) | System settings capture switch, Traffic page, a client sent through the proxy | traffic |
| [Output language](language.md) | System settings output language control | language |

`login` currently exits nonzero: its wrong-password sub-feature fails on a product defect described in its Gotchas, and the other sub-features are still driven and recorded in `result-login.json`.

A passing journey proves only its mapped behavior. Creating a task launches autonomous agents, so task launch, agent runs and model calls need a configured model and an authorized target, and they are outside this map. Notifications, chat bridges, the modern interface, password change, the Docker image and non-loopback deployments also require independent evidence.

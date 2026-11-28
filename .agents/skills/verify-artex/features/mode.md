# Classic and modern interface mode

Users keep their current task and draft when switching interfaces. Their preference also determines where the next root visit lands.

## Sub-features

- Header switch and task column order.
- Switch in the new-task sheet with unsaved text.
- Switch on task detail, then revisit the root with the saved preference.

## How to get to it (user POV)

Open the root in a fresh browser. Use the task-list header, the switch inside **新規タスク**, and the detail header reached by opening **Perimeter recon**.

## Driving it with Playwright

Preconditions: Japanese locale, fresh cookies, seeded task link and both UI modes available.

Run `scripts/verify mode` from the skill directory. Click **モダン表示** in the task list and require the name column to lead the data columns. Open **新規タスク**, enter text, switch back inside the sheet and read the same text. Dismiss with Escape. Open the task detail, switch to modern, check the URL and ID are unchanged, then visit the root. Require the modern dashboard, visible tips button, closed dialog and modern preference cookie.

## Gotchas

The sheet overlays the common header. Use the switch within the dialog. Detail uses its own header. Absence of the seed or a switch is a failure. This journey never submits the draft.

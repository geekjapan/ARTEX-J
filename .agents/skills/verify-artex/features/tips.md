# Dashboard tips

The modern dashboard makes pending requests visible on the first visit. Users open tips when they need help.

## Sub-features

- The seeded approval request opens from the dashboard.
- The tips button opens the dialog, and Escape returns to the dashboard.
- Users can reopen tips after a reload and navigate to recorded findings.

## How to get to it (user POV)

Select modern on the task list and visit the root. Select **承認待ちの1件を確認** to review pending requests or **使い方のヒント** for help.

## Driving it with Playwright

Run `scripts/verify tips` with a fresh browser context and Japanese locale. Check that the pending link is visible and the dialog closed. Follow the pending link, return, open tips and dismiss with Escape. Reload, reopen tips and select **脆弱性を確認**. Require the findings route and its heading.

## Gotchas

Scope the findings link to the dialog because the dashboard has another similarly named link. This journey opens the approval records without making a decision.

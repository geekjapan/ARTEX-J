# Running task progress

Users open the running subset directly from the modern dashboard and see goal progress.

## Sub-features

- Primary progress action opens the running subset.
- Running-count link opens the same subset.

## How to get to it (user POV)

From the modern dashboard use either **実行中の2件の進捗を確認** or **実行中 2件**.

## Driving it with Playwright

Preconditions: the stock mock has two running tasks and one shows two of five goals completed.

Run `scripts/verify progress`. Exercise each link with a browser Back between them. Require the task list route, status=running, two table rows and the visible label **目標 2/5 完了**.

## Gotchas

Changes to fixture counts or localization require checking the underlying change before updating the recipe. Zero running tasks in the fixture cannot prove this journey.

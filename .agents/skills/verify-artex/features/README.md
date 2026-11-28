# ARTEX browser verification map

Start with the skill's launch and doctor. Each command builds the working tree, opens a clean Japanese Chromium session and leaves artifacts outside the repo. The user journeys below cover the frontend mock boundary. Record the journey ID and entry point with any regression report.

| Journey | User-facing entry points | Command argument |
|---|---|---|
| [Interface mode](mode.md) | Common header, new-task sheet, task-detail header | mode |
| [Dashboard tips](tips.md) | First modern dashboard visit and the tips button | tips |
| [Running task progress](progress.md) | Dashboard primary action and running-count link | progress |

A passing journey proves only its mapped behavior. Authentication, live task execution, database writes and external models require independent evidence.

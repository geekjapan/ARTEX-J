# First-run administrator setup

On a server with no administrator password, the first visitor is sent to a setup form. Only someone holding the setup token from the server console can create the password, and the form closes once a password exists.

## Sub-features

- `setup-redirect` sends the root URL to `/setup` while no password is stored.
- `setup-wrong-token` refuses a wrong token and stores nothing.
- `setup-create` stores the password as a bcrypt hash and signs the administrator in.
- `setup-closed` stops offering the form after a password exists.

## How to get to it (user POV)

Open the root URL of a freshly started server in a browser with no cookies. The token is the value of `ARTEX_SETUP_TOKEN`, or the `[auth]` line the server prints at start when that variable is unset.

## Driving it with Playwright

Preconditions: an empty database, a server started with `ARTEX_SETUP_TOKEN`, Japanese locale, fresh cookies.

Run `scripts/verify setup` from the skill directory.

- **Redirect.** Open the root. Require `/setup`, the heading **初期パスワードを設定**, `/api/auth/status` reporting `initialized: false` and no `auth.password_hash` row.
- **Wrong token.** Fill **セットアップトークン** with a wrong value, fill **新しいパスワード** and **パスワード（確認）**, press **パスワードを設定してログイン**. Require `POST /api/auth/init` to answer 403, the form to stay, no row and no `artex_token` cookie.
- **Create.** Replace the token with the real one and press the button again. Require 200, the task list with **新規タスク**, the run's version in the header, the cookie, and an `auth.password_hash` row that is a bcrypt hash and does not contain the password.
- **Closed.** Open `/setup/` again. Require the task list, not the form.

## Gotchas

- The classic form disables its button until all three fields are filled. The modern form validates on submit and uses different headings. This journey covers the classic one.
- The refusal message comes from the server in its default language, English, even in a Japanese browser. Assert on the status and the stored state, not on that text.
- Wrong tokens are rate limited. The journey sends one. Do not repeat it in a loop.
- The environment variable is only the first-run token. With `ARTEX_ADMIN_PASSWORD` set the server never shows this form, so the helper leaves it unset.
- The token printed to the console goes to stderr only and is absent from `/api/logs`. With the variable set, nothing is printed at all.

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

- **Redirect.** Open the root. Require `/setup`, the heading **初期パスワードを設定**, `/api/auth/status` reporting `initialized: false` and an empty `password_hash` on the `ARTEX` row of `users`.
- **Wrong token.** Fill **セットアップトークン** with a wrong value, fill **新しいパスワード** and **パスワード（確認）**, press **パスワードを設定してログイン**. Require `POST /api/auth/init` to answer 403, the form to stay, the hash still empty and no session.
- **Create.** Replace the token with the real one and press the button again. Require 200, the task list with **新規タスク**, the run's version in **環境設定** (account button **ARTEX**, then **環境設定**), a bearer token in local storage, and a `password_hash` on the `ARTEX` row of `users` that is a bcrypt hash and does not contain the password.
- **Closed.** Open `/setup/` again. Require the task list, not the form.

## Gotchas

- The form disables its button until all three fields are filled. A mismatched confirmation and a password under 12 characters are refused in the browser after the press, before any request.
- The refusal message comes from the server in its default language, English, even in a Japanese browser. Assert on the status and the stored state, not on that text.
- The environment variable is only the first-run token. With `ARTEX_ADMIN_PASSWORD` set the server never shows this form, so the helper leaves it unset.
- The token printed to the console goes to stderr only and is absent from `/api/logs`. With the variable set, the log only says that the token is the value of that variable; the value itself is never printed.

# Sign in and sign out

After setup, the administrator signs in with the password, having accepted the terms of use, and signs out from the account menu. The password lives in PostgreSQL, so it must still work after the server restarts.

## Sub-features

- `login-after-restart` sends a clean browser to `/login` after a restart on the same database.
- `login-terms` unlocks the agree button of the terms dialog only when the text was scrolled to the end.
- `login-wrong-password` refuses a wrong password and leaves no session.
- `login-session` signs in with the right password and keeps the session across a reload.
- `logout` clears the session and protects the task list again.

## How to get to it (user POV)

Open the root URL without cookies on a server that already has a password. Sign out from the account button **ARTEX** at the bottom of the sidebar, then **ログアウト**.

## Driving it with Playwright

Preconditions: the setup journey has just run in this instance, the server was restarted, Japanese locale, fresh cookies.

Run `scripts/verify login` from the skill directory. It performs the setup, restarts the server, runs the doctor again and opens a new browser context.

- **After restart.** Open the root. Require `/login`, the heading **ログイン**, `initialized: true` and a disabled **ログイン** button.
- **Terms.** Press **利用規約**. In the dialog require **すべての条項を読み、同意します** to be disabled, and still disabled after a 200-pixel scroll. Scroll the text to the end with the mouse wheel, then press it. Require the dialog to close and the checkbox to be checked.
- **Wrong password.** Fill **パスワード** with a wrong value and press **ログイン**. Require `POST /api/auth/login` to answer 401, the text **ユーザー名またはパスワードが正しくありません** within five seconds, `/login`, no token and no cookie.
- **Session.** Fill the right password and press **ログイン**. Require 200, the task list, the run's version in **環境設定**, a bearer token in local storage and the marker cookie. Reload and require the same.
- **Sign out.** Press **ARTEX**, then **ログアウト**. Require `/login`, no token and no cookie. Open `/function/tasks/` and require `/login` again.

## Gotchas

- **ログイン** stays disabled until a password is typed and the terms are accepted. The checkbox can also be ticked directly, without reading anything. This journey takes the dialog path because that is where the scroll gate lives, and it does not cover the checkbox.
- The terms dialog scrolls inside itself. Put the pointer over its text before using the wheel, or the page scrolls instead.
- The username field is fixed to `ARTEX` and read-only.
- Failed sign-ins are rate limited per client address. The journey sends one. Several in a row delay or refuse the next attempt.
- The session is the bearer token under `artex_token` in local storage. The cookie of the same name holds only a marker for the route guard, and the API ignores it. A context that keeps storage state from an earlier phase is already signed in and never sees `/login`.

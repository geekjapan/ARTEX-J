# Output language

The server writes agent-generated reports, summaries and chat replies, and its own messages and status labels, in one server-wide output language (`en` or `ja`). The administrator chooses it in the system settings. It is separate from the interface language, which each browser keeps for itself.

## Sub-features

- `language-default` shows the server default when nothing is stored.
- `language-store` stores the chosen language and keeps it across a reload.

## How to get to it (user POV)

Signed in, open **システム設定** in the sidebar. The **出力言語** card holds one select labeled **言語**.

## Driving it with Playwright

Preconditions: the setup journey has just run in this instance and its browser state is reused, and no `output_language` row exists.

Run `scripts/verify language` from the skill directory.

- **Default.** Open `/system/settings/`. Require the **出力言語** card, the select **言語** showing **English**, and no `output_language` row.
- **Store.** Choose **日本語**. Require `PUT /api/settings` to answer 200 with `output_language` `ja`, the select showing **日本語**, the row to read `ja`, and the same value after a reload. Choose **English** and require the row to read `en`.

## Gotchas

- The helper starts the server with `env -i`, so `ARTEX_LANG` is unset and the default is English. A stored setting takes precedence over `ARTEX_LANG` and the config file.
- The select is named **言語**, the same label the Preferences popover uses for the interface language. Keep that popover closed.
- The browser runs in `ja-JP`, so the interface is Japanese throughout. The interface language proves nothing about the stored output language.
- This journey proves the stored value only. Text an agent or the server writes in the chosen language is not covered: no model is configured.

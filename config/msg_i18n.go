package config

var cfgCatalog = map[string]map[string]string{
	"environment variable ARTEX_PG_DSN": {
		"en": "environment variable ARTEX_PG_DSN", "ja": "環境変数 ARTEX_PG_DSN",
	},
	"config file %s (database.dsn)": {
		"en": "config file %s (database.dsn)", "ja": "設定ファイル %s (database.dsn)",
	},
	"config file %s (database fields)": {
		"en": "config file %s (database fields)", "ja": "設定ファイル %s (database フィールド)",
	},
	"database configuration not found: environment variable ARTEX_PG_DSN is not set, and config file %s has no database (dsn or host/user/dbname) configuration. Create a config file or set the environment variable, then try again": {
		"en": "database configuration not found: environment variable ARTEX_PG_DSN is not set, and config file %s has no database (dsn or host/user/dbname) configuration. Create a config file or set the environment variable, then try again", "ja": "データベース設定が見つかりません: 環境変数 ARTEX_PG_DSN が設定されておらず、設定ファイル %s にも database (dsn または host/user/dbname) の設定がありません。設定ファイルを作成するか環境変数を設定してから、もう一度お試しください",
	},
}

var logCatalog = map[string]map[string]string{
	"[config] config file: %s": {
		"en": "[config] config file: %s", "ja": "[config] 設定ファイル: %s",
	},
	"[config] config file: %s (not found · using only environment variable ARTEX_PG_DSN)": {
		"en": "[config] config file: %s (not found · using only environment variable ARTEX_PG_DSN)", "ja": "[config] 設定ファイル: %s (ファイルなし · 環境変数 ARTEX_PG_DSN のみ使用)",
	},
	"[config] skill directory: %s": {
		"en": "[config] skill directory: %s", "ja": "[config] スキルディレクトリ: %s",
	},
	"paused":  {"en": "paused", "ja": "一時停止しました"},
	"resumed": {"en": "resumed", "ja": "再開しました"},
	"[auth] moved JWT key from %s to %s (out of the discoverable workspace)": {
		"en": "[auth] moved JWT key from %s to %s (out of the discoverable workspace)", "ja": "[auth] JWT キーを %s から %s へ移動しました(探索可能なワークスペースの外へ移動)",
	},
	"[auth] wrote new JWT key to %s": {
		"en": "[auth] wrote new JWT key to %s", "ja": "[auth] 新しい JWT キーを %s に書き込みました",
	},
	"[auth] ignoring %s because it is shorter than %d characters; initialise with the setup token instead": {
		"en": "[auth] ignoring %s because it is shorter than %d characters; initialise with the setup token instead", "ja": "[auth] %s が %d 文字未満のため無視します。設定トークン方式で初期化してください",
	},
	"[auth] ignoring %s because it exceeds %d bytes; initialise with the setup token instead": {
		"en": "[auth] ignoring %s because it exceeds %d bytes; initialise with the setup token instead", "ja": "[auth] %s が %d バイトを超えるため無視します。設定トークン方式で初期化してください",
	},
	"[auth] could not read the password state; skipping first-run initialisation: %v": {
		"en": "[auth] could not read the password state; skipping first-run initialisation: %v", "ja": "[auth] パスワードの状態を読み取れず、初回起動時の初期化をスキップします: %v",
	},
	"[auth] failed to hash %s: %v": {
		"en": "[auth] failed to hash %s: %v", "ja": "[auth] %s のハッシュ生成に失敗しました: %v",
	},
	"[auth] failed to store %s: %v": {
		"en": "[auth] failed to store %s: %v", "ja": "[auth] %s の保存に失敗しました: %v",
	},
	"[auth] initialised the admin password from environment variable %s (username ARTEX)": {
		"en": "[auth] initialised the admin password from environment variable %s (username ARTEX)", "ja": "[auth] 環境変数 %s で管理者パスワードを初期化しました(ユーザー名 ARTEX)",
	},
	"[auth] the admin password has not been set yet. The setup token is the value of environment variable %s (not printed to the log)": {
		"en": "[auth] the admin password has not been set yet. The setup token is the value of environment variable %s (not printed to the log)", "ja": "[auth] 管理者パスワードがまだ設定されていません。設定トークンは環境変数 %s の値です(ログには出力しません)",
	},
	"[auth] failed to generate the setup token: %v": {
		"en": "[auth] failed to generate the setup token: %v", "ja": "[auth] 設定トークンの生成に失敗しました: %v",
	},
	"[auth] the admin password has not been set yet. Setup token: %s": {
		"en": "[auth] the admin password has not been set yet. Setup token: %s", "ja": "[auth] 管理者パスワードがまだ設定されていません。設定トークン: %s",
	},
	"[auth] enter the value above in the \"Setup token\" field on the first screen (/setup), or send it as setup_token in the POST /api/auth/init body. This token is never sent over the network and is only visible in this console log": {
		"en": "[auth] enter the value above in the \"Setup token\" field on the first screen (/setup), or send it as setup_token in the POST /api/auth/init body. This token is never sent over the network and is only visible in this console log", "ja": "[auth] 最初の画面(/setup)の\"設定トークン\"欄に上記の値を入力するか、POST /api/auth/init の本文に setup_token として送信してください。このトークンはネットワークでは送信されず、このコンソールログでのみ確認できます",
	},
	"[auth] warning: the admin password has not been set yet and the server is bound to %q, so other hosts can connect. Initialisation still requires the setup token, but do not expose this port to external networks until initial setup is complete (default 127.0.0.1:8787)": {
		"en": "[auth] warning: the admin password has not been set yet and the server is bound to %q, so other hosts can connect. Initialisation still requires the setup token, but do not expose this port to external networks until initial setup is complete (default 127.0.0.1:8787)", "ja": "[auth] 警告: 管理者パスワードがまだ設定されていないのに、サーバーが %q にバインドされており、他のホストからも接続できます。設定トークンがなければ初期化できませんが、初期設定が完了するまでこのポートを外部ネットワークに公開しないでください(デフォルト 127.0.0.1:8787)",
	},
	"[auth] initial setup rejected: setup token mismatch (client=%s)": {
		"en": "[auth] initial setup rejected: setup token mismatch (client=%s)", "ja": "[auth] 初期設定を拒否: 設定トークンが一致しません (client=%s)",
	},
	"[auth] admin password initialised (client=%s)": {
		"en": "[auth] admin password initialised (client=%s)", "ja": "[auth] 管理者パスワードを初期化しました (client=%s)",
	},
	"[auth] password change rejected: current password mismatch (client=%s)": {
		"en": "[auth] password change rejected: current password mismatch (client=%s)", "ja": "[auth] パスワード変更を拒否: 現在のパスワードが一致しません (client=%s)",
	},
	"[auth] admin password changed; all existing sessions are invalidated (client=%s)": {
		"en": "[auth] admin password changed; all existing sessions are invalidated (client=%s)", "ja": "[auth] 管理者パスワードを変更しました。既存のセッションはすべて無効化されます (client=%s)",
	},
	"[auth] login failed (client=%s)": {
		"en": "[auth] login failed (client=%s)", "ja": "[auth] ログインに失敗しました (client=%s)",
	},
	"[notify] background notification loop disabled via %s (test only) — vulnerability IM alerts will not be sent": {
		"en": "[notify] background notification loop disabled via %s (test only) — vulnerability IM alerts will not be sent", "ja": "[notify] バックグラウンド通知送信ループが %s により無効化されています(テスト専用) — 脆弱性 IM 通知は送信されません",
	},
	"[mcp] from %s, discovered and cached %d tool(s)": {
		"en": "[mcp] from %s, discovered and cached %d tool(s)", "ja": "[mcp] %s からツールを %d 件検出し、キャッシュしました",
	},
	"[mcp] auto-discovery at startup: failed to read the list: %v": {
		"en": "[mcp] auto-discovery at startup: failed to read the list: %v", "ja": "[mcp] 起動時の自動検出: 一覧を読み取れませんでした: %v",
	},
	"[mcp] auto-discovery of %s at startup failed: %v": {
		"en": "[mcp] auto-discovery of %s at startup failed: %v", "ja": "[mcp] 起動時の %s の自動検出に失敗しました: %v",
	},
	"[tools] refreshed orchestration/platform tool schemas to code defaults (one-time)": {
		"en": "[tools] refreshed orchestration/platform tool schemas to code defaults (one-time)", "ja": "[tools] orchestration/platform ツールのスキーマをコードのデフォルト値に更新しました(1回限り)",
	},
	"[reporter] pre-configured the \"%s\" agent + finding trigger": {
		"en": "[reporter] pre-configured the \"%s\" agent + finding trigger", "ja": "[reporter] 「%s」 agent + finding トリガーを事前構成しました",
	},
	"[custom-tool] auto-detected python interpreter: %s": {
		"en": "[custom-tool] auto-detected python interpreter: %s", "ja": "[custom-tool] python インタープリターを自動検出: %s",
	},
	"[pg] database configuration source: %s": {
		"en": "[pg] database configuration source: %s", "ja": "[pg] データベース設定の取得元: %s",
	},
	"[mcp] browser MCP capture proxy attached: %s (CA %s)": {
		"en": "[mcp] browser MCP capture proxy attached: %s (CA %s)", "ja": "[mcp] browser MCP キャプチャプロキシを接続: %s (CA %s)",
	},
	"[mcp] browser MCP capture proxy configuration removed": {
		"en": "[mcp] browser MCP capture proxy configuration removed", "ja": "[mcp] browser MCP キャプチャプロキシの設定を削除しました",
	},
}

func trCfg(source string) string {
	if m, ok := cfgCatalog[source]; ok {
		if v, ok2 := m[Language()]; ok2 && v != "" {
			return v
		}
	}
	return source
}

// T translates an operator-facing console log template to the configured default
// language (Language()). Exposed for cmd and server log.Printf call sites. Format
// verbs are preserved in order, so wrap the template only: log.Printf(config.T(source), args...).
func T(source string) string {
	if m, ok := logCatalog[source]; ok {
		if v, ok2 := m[Language()]; ok2 && v != "" {
			return v
		}
	}
	return source
}

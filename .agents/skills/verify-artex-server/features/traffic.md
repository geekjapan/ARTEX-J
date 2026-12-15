# Traffic capture and the recording proxy

The server runs an HTTP proxy that stores every exchange sent through it. The administrator switches capture on in the system settings, and reviews recorded requests and responses on the Traffic page.

## Sub-features

- `capture-switch` stores the capture setting and keeps it across a reload.
- `traffic-status` shows the proxy as recording, with its address, on the Traffic page.
- `proxy-record` relays a request to its destination and records it.
- `traffic-detail` shows the recorded request line and response body.

## How to get to it (user POV)

Signed in, open **システム設定** in the sidebar for the capture switch and **トラフィック** for the records. A client reaches the proxy at the address the server was started with (`-proxy`), for example `curl -x http://127.0.0.1:<port> <url>`.

## Driving it with Playwright

Preconditions: the setup journey has just run in this instance and its browser state is reused, capture is off, and the helper has started a loopback HTTP origin that serves one marker file.

Run `scripts/verify traffic` from the skill directory.

- **Switch.** Open `/system/settings/`. Require the switch **オフ · 記録なし、プロキシ注入なし** and no `traffic_capture = true` row. Click it. Require `PUT /api/settings` to answer 200, the switch **オン · トラフィックを記録しプロキシを注入中** with `aria-checked=true`, the row to read `true`, and the same switch after a reload.
- **Status.** Open `/function/traffic/`. Require **記録中** with the proxy address of this run, and no row for the marker URL.
- **Record.** Run `curl -fsS --noproxy '' -x <proxy> <marker URL>`. Require the marker text as the body and a `GET /<marker>.txt HTTP/1.1" 200` line in `target-origin.log`.
- **Detail.** Reload the Traffic page. Require a row whose URL cell is the marker URL with **GET** and **200**. Click the cell. In the side sheet (a dialog) require `GET /<marker>.txt HTTP/1.1` on the tab **リクエスト Request**, then the marker text on the tab **レスポンス Response**.

## Gotchas

- The proxy records whatever is sent through it even while the switch is off. The switch decides whether agents are given the proxy and the traffic tools, and what the Traffic page header says (**無効** or **記録中**). A row alone does not prove the switch works.
- Toggling the switch rebuilds the agents. That is harmless here because no model is configured.
- Point the proxy only at the loopback origin of this run. It will relay to any host it is given.
- curl ignores `-x` for loopback destinations when `NO_PROXY` covers them. `--noproxy ''` clears that.
- The marker text also appears inside the URL shown in the dialog. Look for it inside the response tab panel.
- This journey uses plain HTTP. HTTPS interception needs the proxy's CA to be trusted by the client and is not covered.

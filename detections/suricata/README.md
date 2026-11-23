# ARTEX detection rules (Suricata / network)



The network-layer companion to the [Sigma rules](../sigma/). This [Suricata](https://suricata.io)
signature covers the ARTEX artifact that is observable on the wire, and every indicator is grounded in a
string or behaviour verified in this repository's source, not inferred. The host, log, and SIEM layers live
under [`../sigma/`](../sigma/); the defense guide ([English](../../docs/defense-en.md)) explains the full picture.

## Rules — [`artex.rules`](artex.rules)

- **sid 1000003** — `ARTEX worker WebFetch User-Agent`. An inbound HTTP request whose User-Agent starts with
  `norma/` — the norma SDK's WebFetch tool (`github.com/Autumn-27/norma/tool/webfetch.go`). This UA is hardcoded across all norma
  versions (v0.1.0–v0.4.3, verified) and reaches the target through the recording proxy, which does not
  modify request headers (`traffic/traffic.go`). It fires during the **attack phase** (active vulnerability
  probing). `classtype: attempted-recon`.
- **Retired: sid 1000001–1000002** (legacy, older builds only). They matched the enrichment prober's fixed
  `artex-enrich/1.0` User-Agent, which current source no longer sends: the prober (`enrich/enrich.go`) now
  uses Go's default User-Agent unless the operator sets `ARTEX_TARGET_USER_AGENT` under a noise profile
  (`egress/egress.go`).

## Scope and honesty — read before deploying

- **One ARTEX User-Agent is network-observable.** The norma SDK's WebFetch tool sends `norma/0.4`
  (`github.com/Autumn-27/norma/tool/webfetch.go`) during the attack phase. The recording proxy (`traffic/traffic.go`) does not
  modify request headers, so the UA reaches the target on the wire. Other worker tools (Bash subprocesses
  like `curl`, `nmap`) use their own User-Agents, and the enrichment prober uses Go's default — detect those
  with generic scanner signatures and the behavioural SIEM rules under [`../sigma/`](../sigma/).
- **The User-Agent is only visible in plaintext.** It appears where traffic is plaintext HTTP or inspected at
  a TLS-terminating proxy / WAF. End-to-end TLS encrypts it, so deploy these where you actually see the HTTP
  request buffer.
- **A static User-Agent can be changed** by the operator, so its absence does **not** mean safety. The durable
  signal is behaviour, which is why the Sigma correlation layer keys on it, and why pure web multi-stage
  detection needs base rules specific to your environment.
- **Deliberately omitted.** The audit-control marker is an operator-side log artifact, not target-facing
  traffic — detect it with [`../sigma/artex_guard_audit_framing.yml`](../sigma/artex_guard_audit_framing.yml). The server port `:8787`
  and recording proxy `127.0.0.1:8788` (`cmd/artex/main.go`) are host-forensic (`ss`/`netstat`), not a
  network signature.
- **One indicator rests on a pinned dependency, not this repository's own source.** The opening line says
  every indicator is verified in this repository's source; sid 1000003 is the single carve-out. Its `norma/`
  User-Agent is hardcoded in the norma SDK (`github.com/Autumn-27/norma/tool/webfetch.go`), which ARTEX pins
  at `v0.4.3` in `go.mod` rather than vendoring into this tree, so the string is grounded in that pinned
  upstream dependency (hardcoded across v0.1.0–v0.4.3, verified), not a file here. This is why the
  indicator-source test re-reads ARTEX's own emitters but not this one. The
  [indicators list](../indicators/README.md) states the same caveat; it is noted here too so the
  "verified in this repository's source" claim above holds without an unstated exception.

## Validate and test

Validated with Suricata 8. The load test needs no traffic and always runs:

```sh
# syntax + engine load test (expect: "Configuration provided was successfully loaded")
docker run --rm -v "$PWD/detections/suricata":/r -w /r jasonish/suricata:latest \
  suricata -T -S artex.rules -l /tmp --init-errors-fatal
```

`--init-errors-fatal` makes a rule that parses but fails to initialise a hard error too, so the load test
cannot pass with a silently dropped signature.

To confirm the rules actually fire, a reproducible regression test lives in
[`../tests/suricata/`](../tests/suricata/). It runs this same load check first, then synthesizes a
deterministic capture with scapy, runs `suricata -r` over it, and asserts the alert counts — needing only
Docker:

```sh
detections/tests/suricata/run.sh
```

It asserts that sid 1000003 fires exactly once per request (8 over an 8-flow capture) and that a capture
with a benign browser User-Agent produces **0** alerts — confirming the signature is specific. See
[`../tests/README.md`](../tests/README.md). To check against your own traffic instead, capture a loopback
`curl -A 'norma/0.4'` against a local server and read the alerts:

```sh
suricata -r norma.pcap -S artex.rules -l out && \
  grep -c '"signature_id":1000003' out/eve.json    # presence: one per request
```

## Contributing

Detection contributions are welcome. New rules should keep every indicator grounded in an observable fact,
state limitations in a comment, pass `suricata -T` cleanly, and avoid any content that reads as attack
guidance. See [`../../CONTRIBUTING.md`](../../CONTRIBUTING.md) and the Sigma layer in
[`../sigma/`](../sigma/) / [`../README.md`](../README.md).

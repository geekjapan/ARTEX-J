#!/usr/bin/env bash

set -euo pipefail

: "${PORT:?PORT must be set}"
echo "[*] Starting ARTEX Server on port :$PORT"
exec ./artex -addr ":$PORT"

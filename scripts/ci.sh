#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo "== build =="
go build -o /tmp/noxium_ci .
echo "== unit smoke =="
/tmp/noxium_ci --help >/dev/null
/tmp/noxium_ci version
echo "== tests =="
/tmp/noxium_ci test tests
echo "ok"

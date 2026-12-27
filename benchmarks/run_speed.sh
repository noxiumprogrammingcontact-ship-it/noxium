#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

go build -o /tmp/noxium-speed .
cc -O2 -o /tmp/noxium-c-speed benchmarks/noxium_fast.c

measure() {
    python3 -c '
import subprocess
import sys
import time
start = time.perf_counter()
subprocess.run(sys.argv[1:], stdout=subprocess.DEVNULL, check=True)
print(f"{time.perf_counter() - start:.6f}")
' "$@"
}

echo "Noxium (10 runs)"
for run in $(seq 1 10); do
    elapsed=$(measure /tmp/noxium-speed run benchmarks/noxium_fast.nox)
    printf "run %02d: %ss\n" "$run" "$elapsed"
done

echo "C -O2 (10 runs)"
for run in $(seq 1 10); do
    elapsed=$(measure /tmp/noxium-c-speed)
    printf "run %02d: %ss\n" "$run" "$elapsed"
done

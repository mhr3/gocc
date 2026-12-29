#!/bin/bash
# Regenerates the assembly checked into this directory. Needs the Blood
# compiler (https://blood-lang.org) next to clang; neither target needs to
# be the host's.
set -euo pipefail
cd "$(dirname "$0")"

go run ../../cmd/gocc kernels.blood -l -O3 --arch avx2 --suffix _amd64
go run ../../cmd/gocc kernels.blood -l -O3 --arch arm64 --suffix _arm64

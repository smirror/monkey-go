#!/usr/bin/env bash
set -euo pipefail

out=$(mktemp -d "${TMPDIR:-/tmp}/monkey-host.XXXXXXXX")
trap 'rm -rf "$out"' EXIT
lib=libmonkey.so
if [[ $(go env GOOS) == darwin ]]; then lib=libmonkey.dylib; fi

CGO_ENABLED=1 go build -buildmode=c-shared -o "$out/$lib" ./src/embedding
# Exercise indirect inclusion before each host includes the generated header.
flags=(-Wall -Wextra -Werror -I"$out" -include libmonkey.h -L"$out" -lmonkey "-Wl,-rpath,$out")
cc -std=c11 src/embedding/testdata/host.c "${flags[@]}" -o "$out/host"
c++ -std=c++17 -pthread src/embedding/testdata/host.cpp "${flags[@]}" -o "$out/host-cpp"
cd "$out"
./host
./host-cpp

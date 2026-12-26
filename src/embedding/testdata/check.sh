#!/usr/bin/env bash
set -euo pipefail

mode=${1-native}
if [[ $# -gt 1 || ! $mode =~ ^(native|lean|haskell|rust|zig|all)$ ]]; then
    echo "usage: $0 [native|lean|haskell|rust|zig|all]" >&2
    exit 2
fi

src=$PWD/src/embedding/testdata
out=$(mktemp -d "${TMPDIR:-/tmp}/monkey-host.XXXXXXXX")
trap 'rm -rf "$out"' EXIT
lib=libmonkey.so
if [[ $(go env GOOS) == darwin ]]; then lib=libmonkey.dylib; fi

CGO_ENABLED=1 go build -buildmode=c-shared -o "$out/$lib" ./src/embedding
cd "$out"
out=$PWD
if [[ $mode == native || $mode == all ]]; then
    # Exercise indirect inclusion before each host includes the generated header.
    flags=(-Wall -Wextra -Werror -I. -include libmonkey.h -L. -lmonkey "-Wl,-rpath,$PWD")
    cc -std=c11 "$src/host.c" "${flags[@]}" -o host
    c++ -std=c++17 -pthread "$src/host.cpp" "${flags[@]}" -o host-cpp
    ./host
    ./host-cpp
    if [[ $mode == native ]]; then exit 0; fi
fi

cp "$src/host.mk" .
export LD_LIBRARY_PATH="$PWD${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
if [[ $mode == lean || $mode == all ]]; then
    cp "$src/Host.lean" .
    lean -DwarningAsError=true -c lean_main.c Host.lean
    leanc -O1 -I. lean_main.c "$src/lean_host.c" -L"$PWD" -lmonkey -o lean-host
    ./lean-host
fi
if [[ $mode == haskell || $mode == all ]]; then
    cc -std=c11 -Wall -Wextra -Werror -I. -c "$src/haskell_host.c" -o haskell_host.o
    # GHC's default 1 TiB reservation can overlap the Go race detector's heap.
    "${GHC:-ghc}" -Wall -Werror -O1 -threaded -with-rtsopts=-xr1G -outputdir . -stubdir . \
        "$src/Main.hs" haskell_host.o -L"$PWD" -lmonkey -o haskell-host
    ./haskell-host +RTS -N2
fi
if [[ $mode == rust || $mode == all ]]; then
    "${RUSTC:-rustc}" -Dwarnings --edition 2024 -L native="$PWD" "$src/host.rs" -o rust-host
    ./rust-host
fi
if [[ $mode == zig || $mode == all ]]; then
    zig translate-c -lc libmonkey.h >monkey.zig
    cp "$src/host.zig" .
    zig build-exe host.zig -lc -L"$PWD" -lmonkey -femit-bin=zig-host
    ./zig-host
fi

#!/bin/sh
# Builds plugins/tinyasr/tinyasr.wasm. Needs rustup and git. The same bytes come out each
# time on Linux x86-64; `git diff --stat` afterwards says whether they are the committed ones.
set -eu
cd "$(dirname "$0")"
commit=82df8aaa266baacd80f54f80459028dd24e55b31

if [ "$(git -C upstream rev-parse HEAD 2>/dev/null)" != "$commit" ] || [ -n "$(git -C upstream status --porcelain)" ]; then
  rm -rf upstream
  git init -q upstream
  # Only the library: the repository has gigabytes of models.
  git -C upstream sparse-checkout set --no-cone /src/ /include/ /Cargo.toml /LICENSE
  git -C upstream fetch -q --depth 1 --filter=blob:none https://github.com/dkaraush/tinyasr "$commit"
  git -C upstream config remote.origin.url https://github.com/dkaraush/tinyasr
  git -C upstream config remote.origin.promisor true
  git -C upstream checkout -q "$commit"
fi

cargo test --locked --release
# The runtime of agenticc has SIMD128, but neither relaxed SIMD nor threads.
RUSTFLAGS="-C target-feature=+simd128 --remap-path-prefix=$PWD=/tinyasr --remap-path-prefix=${CARGO_HOME:-$HOME/.cargo}=/cargo" \
  cargo build --locked --release --target wasm32-wasip1
cp target/wasm32-wasip1/release/tinyasr.wasm ../../plugins/tinyasr/tinyasr.wasm

# Development

All commands run from the repository root.

## How it works

Field elements modulo 2^255 - 19 are 15 limbs of 17 bits, so the reduction folds the top back with a factor of 19. `x25519` clamps a copy of the scalar, runs the Montgomery ladder from bit 254 down to bit 0, inverts the denominator and encodes the fully reduced result. Everything is in [`__init__.tg`](../__init__.tg).

## Tests

```
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1
```

The script builds the test natively and runs it; `-Daomai path\to\daomai.exe` selects a compiler. The test covers the RFC 7748 vectors of sections 5.2 (two single vectors and one iteration) and 6.1, low-order and wrong-length rejection, and 131 differential vectors in `tests/vectors/x25519.txt`.

## Test vectors

The vectors are made with Go (`golang.org/x/crypto/curve25519` and `crypto/ecdh`) and cross-checked with the Rust crate `x25519-dalek`:

```
cd tests/generators/go
go run ./gen > ../../vectors/x25519.txt
cd ../rust
cargo run --release -- ../../vectors/x25519.txt
```

Windows PowerShell 5.1 writes `>` output as UTF-16; run the first command from `cmd` or a Unix shell.

## Benchmark

```
daomai build tests/benchmarks/bench_x25519.tg --path . --release -o bench.exe
```

It prints the time per scalar multiplication on the machine that runs it.

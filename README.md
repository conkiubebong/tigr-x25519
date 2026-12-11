# tigr-x25519

X25519 Diffie-Hellman key exchange (RFC 7748) for Tigr.

## Capabilities

Install with `daomai install tigr-x25519`. Import: `x25519`. No dependencies. Verified targets: Windows x64 and Linux x64.

| Task | Public API |
| --- | --- |
| Public key from a private key | `x25519_public_key(private)` |
| Shared secret, rejecting low-order points | `x25519_shared(private, peer_public)` (raises `ValueError` on an all-zero result) |
| The raw RFC 7748 function | `x25519(k, u)`, `x25519_basepoint()` |

All values are `list[int]` of 32 bytes.

```tigr
from x25519 import x25519_public_key, x25519_shared

alice_pub = x25519_public_key(alice_private)
secret = x25519_shared(alice_private, bob_pub)
```

The private key is 32 random bytes from a cryptographically secure source (this module has none; `random.randint` is not one). Clamping is applied inside, as RFC 7748 specifies. Use the raw `x25519` only when you check for the all-zero output yourself; TLS and Go's `crypto/ecdh` reject it.

## Design

- **Field**: 15 limbs of 17 bits, exactly 255 bits, so the reduction is a fold by 19. Products stay under 2^49 in Tigr's checked 64-bit `int`, so an overflow would trap rather than corrupt silently.
- **Ladder**: the RFC 7748 Montgomery ladder over all 255 bits, constant-time swap by mask.
- **Not ported**: the original libraries use 128-bit limb products or SIMD; Tigr's 128-bit integers are software-emulated, so the 17-bit radix is both simpler and faster here.

## Constant time

No branch, loop count or table index depends on the scalar: the ladder runs the same operations for every bit and swaps with masks; the inversion uses a fixed addition chain. Encoding uses a mask-based final reduction. Not claimed: anything about the machine code, or timing on real hardware (not measured).

## Performance

Native release build, DaoMai 0.2.4, Windows x64: 7.8 ms per scalar multiplication (about 128 per second). `benchmarks/bench_x25519.tg`.

## Tests

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1
```

`tests/test_x25519.tg`: 171 checks, all pass on Windows x64 and as a native Linux x64 binary under WSL Debian. RFC 7748 section 5.2 (two vectors and the first iteration) and section 6.1 (both parties), low-order and bad-length rejection, and 131 differential vectors: random scalars and points, edge points (0, 1, p-1, p, p+1, 2^255-1, points with the top bit set, the low-order points), edge scalars, ECDH pairs and base-point multiplication. They come from Go `golang.org/x/crypto/curve25519` and `crypto/ecdh` and were re-checked by Rust `x25519-dalek` 2. Generators: `tests/generators/`.

## Origin

Implemented from RFC 7748. Behavior compared with Go (BSD-3-Clause) and `x25519-dalek` (BSD-3-Clause); no code was copied.

## Licenses

- [LICENSE-MIT](LICENSE-MIT)
- [LICENSE-APACHE](LICENSE-APACHE)

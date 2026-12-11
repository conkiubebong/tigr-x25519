# tigr-x25519

X25519 Diffie-Hellman key exchange (RFC 7748) over Curve25519, implemented in pure Tigr with a constant-time Montgomery ladder. Works on Windows and Linux.

## Install

```
daomai install tigr-x25519
```

## Quick start

```tigr
import x25519

# Generate a key pair (private must be 32 random bytes)
private: list[int] = get_random_bytes(32)
public: list[int] = x25519.x25519_public_key(private)

# Compute a shared secret from your private key and the peer's public key
secret: list[int] = x25519.x25519_shared(private, peer_public)
```

## API

### `x25519_public_key(private: list[int]) -> list[int]`
Multiply the Curve25519 basepoint by the 32-byte scalar `private`. Returns the 32-byte public key.

### `x25519_shared(private: list[int], peer_public: list[int]) -> list[int]`
Compute the 32-byte shared secret. Raises `ValueError` if the result is the all-zero point (low-order point check), consistent with TLS and Go's `crypto/ecdh`.

### `x25519(k: list[int], u: list[int]) -> list[int]`
Raw RFC 7748 `X25519(k, u)`: scalar `k` times the point with u-coordinate `u`, both 32 bytes. Raises `ValueError` on wrong lengths.

### `x25519_basepoint() -> list[int]`
Returns the 32-byte Curve25519 basepoint `[9, 0, …, 0]`.

## Platform support

| Platform | Status |
|----------|--------|
| Windows x64 | ✅ |
| Linux x64 | ✅ |
| Android ARM64 | ❌ |

## License
MIT or Apache-2.0 — see LICENSE files.

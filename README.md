# tigr-x25519

X25519 Diffie-Hellman key exchange (RFC 7748) over Curve25519, written in pure Tigr with a Montgomery ladder that does not branch on the secret scalar (see the [limits](x25519/docs/security.md)). For Windows x64 and Linux x64.

## Install

```
daomai install tigr-x25519
```

## Quick start

```tigr
from x25519 import x25519_public_key, x25519_shared

def main() -> None:
    # Demo keys only. A real private key is 32 bytes from a secure random generator.
    alice_private: list[int] = [1] * 32
    bob_private: list[int] = [2] * 32

    alice_public = x25519_public_key(alice_private)
    bob_public = x25519_public_key(bob_private)

    alice_secret = x25519_shared(alice_private, bob_public)
    bob_secret = x25519_shared(bob_private, alice_public)
    print(alice_secret == bob_secret)    # True

main()
```

Keys and secrets are `list[int]` of 32 bytes (0 to 255).

## Imports

| Import | Gives | Page |
|---|---|---|
| `x25519` | public keys, shared secrets, the raw X25519 function | [Key exchange](x25519/docs/key-exchange.md), [API](x25519/docs/api.md) |

Full index: [x25519/docs/README.md](x25519/docs/README.md). Licence: MIT or Apache-2.0 ([MIT](x25519/LICENSE-MIT), [Apache-2.0](x25519/LICENSE-APACHE)).

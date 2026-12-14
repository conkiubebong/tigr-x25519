# Key exchange

Two parties each keep a 32-byte private key, send each other the matching public key, and compute the same 32-byte shared secret.

1. Make a private key: 32 bytes from a cryptographically secure random generator.
2. Compute the public key with `x25519_public_key(private)` and send it to the peer.
3. Compute the secret with `x25519_shared(private, peer_public)`.

## Private keys

The module does not generate random numbers; you pass the 32 bytes in. One source of operating system randomness is `os_random_bytes(32)` from the `tigr-random` module (`rand.rand_os_windows` or `rand.rand_os_linux`). The seeded generators of a random number library are not suitable for keys.

Any 32 bytes are accepted. The scalar is clamped as RFC 7748 describes, on a copy, so your list is not changed.

## Example

The keys below are the ones from RFC 7748 section 6.1, written out so that the result can be checked. Never use published keys for real data.

```tigr
from x25519 import x25519_public_key, x25519_shared

def from_hex(s: str) -> list[int]:
    digits = "0123456789abcdef"
    out: list[int] = []
    i = 0
    while i < len(s):
        out.append(digits.find(s[i]) * 16 + digits.find(s[i + 1]))
        i = i + 2
    return out

def main() -> None:
    alice = from_hex("77076d0a7318a57d3c16c17251b26645df4c2f87ebc0992ab177fba51db92c2a")
    bob = from_hex("5dab087e624a8a4b79e17f8b83800ee66f3bb1292618b6fd1c2f8b27ff88e0eb")

    alice_public = x25519_public_key(alice)
    bob_public = x25519_public_key(bob)

    secret = x25519_shared(alice, bob_public)
    print(secret == x25519_shared(bob, alice_public))    # True
    print(secret[0:4])                                   # [74, 93, 157, 91]

main()
```

## Rejecting a bad peer key

Some public keys (low-order points) make the shared secret all zero whatever your private key is. `x25519_shared` raises `ValueError` for them, as TLS and Go's `crypto/ecdh` do. It also raises `ValueError` when a key is not 32 bytes long.

```tigr
from x25519 import x25519_shared

def main() -> None:
    private: list[int] = [1] * 32     # demo key only
    bad_peer: list[int] = [0] * 32
    try:
        x25519_shared(private, bad_peer)
    except ValueError:
        print("peer key rejected")

main()
```

## After the exchange

- Do not use the shared secret directly as a cipher key. Pass it through a key derivation function (for example HKDF), as RFC 7748 section 6.1 suggests.
- X25519 does not tell you who the peer is. Authenticate the public keys (a signature, a certificate, or a key you already trust), otherwise an attacker in the middle can replace them.

See also [API](api.md) and [security notes](security.md).

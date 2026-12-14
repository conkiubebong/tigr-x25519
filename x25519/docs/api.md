# API

Import from `x25519`. Keys, points and results are `list[int]` of 32 bytes. Lengths are checked; the values are not, so keep each one between 0 and 255.

| Function | Result |
|---|---|
| `x25519_public_key(private)` | the public key: `private` times the base point |
| `x25519_shared(private, peer_public)` | the shared secret; `ValueError` when it would be all zero |
| `x25519(k, u)` | the raw RFC 7748 function: scalar `k` times the point with u-coordinate `u` |
| `x25519_basepoint()` | the Curve25519 base point, `9` followed by 31 zero bytes |

`x25519_public_key`, `x25519_shared` and `x25519` raise `ValueError` if an argument is not 32 bytes long.

## The raw function

`x25519(k, u)` clamps `k`, ignores the top bit of `u`, and returns the all-zero result for a low-order point instead of raising. Use `x25519_shared` for key exchange; use `x25519` when a protocol asks for the RFC 7748 function itself.

```tigr
from x25519 import x25519, x25519_basepoint

def main() -> None:
    nine = x25519_basepoint()
    out = x25519(nine, nine)    # first step of the RFC 7748 section 5.2 iteration
    print(out[0:4])             # [66, 44, 142, 122]

main()
```

## Internal names

The source file also defines the field arithmetic (`fe_*`) and the constants `N` and `MASK`. They are implementation details, not part of the API, and may change.

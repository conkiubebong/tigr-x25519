# Module map

**tigr-x25519**: X25519 key exchange.

- Distribution: `tigr-x25519`. Import: `x25519`. Dependencies: none.

## Capabilities

| Task | Public API | Source owner |
| --- | --- | --- |
| X25519 | `x25519`, `x25519_public_key`, `x25519_shared`, `x25519_basepoint` | `x25519.tg` |
| Field arithmetic (internal) | `fe_add`, `fe_sub`, `fe_mul`, `fe_sq`, `fe_invert`, `fe_cswap`, `fe_to_bytes`, `fe_from_bytes` | `x25519.tg` |

## Source ownership

- `x25519.tg`: no imports.

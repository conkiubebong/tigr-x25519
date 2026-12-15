# Module map

**tigr_x25519**: X25519 key exchange.

- Distribution: `tigr_x25519`. Import: `x25519`. Dependencies: none.

## Capabilities

| Task | Public API | Source owner |
| --- | --- | --- |
| X25519 | `x25519`, `x25519_public_key`, `x25519_shared`, `x25519_basepoint` | `__init__.tg` |
| Field arithmetic (internal) | `fe_add`, `fe_sub`, `fe_mul`, `fe_sq`, `fe_invert`, `fe_cswap`, `fe_to_bytes`, `fe_from_bytes` | `__init__.tg` |

## Source ownership

- `x25519/__init__.tg`: no imports.

## Documentation, tests and benchmarks

- `x25519/docs/`: user documentation; [index](docs/README.md).
- `tests/`: run `tests/run_tests.ps1`; benchmark in `tests/benchmarks/`; vector generators in `tests/generators/`.

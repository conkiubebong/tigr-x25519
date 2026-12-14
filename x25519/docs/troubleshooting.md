# Troubleshooting

| Message or symptom | Cause | What to do |
|---|---|---|
| `x25519: scalar and point must be 32 bytes` | a key has the wrong length | pass exactly 32 bytes; decode hex or Base64 text first |
| `x25519: low-order point, shared secret is zero` | the peer's public key is a low-order point | reject the peer; do not continue with the exchange |
| the two sides get different secrets | a public key was changed or mixed up on the way | each side passes its own private key and the other side's public key |
| operations are slow | the program runs under `daomai run` | build a native program with `daomai build --release` |

See also [API](api.md).

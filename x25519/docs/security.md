# Security notes

## What the code does

- The Montgomery ladder runs the same 255 steps for every scalar and swaps values with masks. No branch, loop count or list index depends on the secret scalar.
- The field inversion at the end is a fixed chain of multiplications.
- `x25519_shared` combines all bytes of the result before testing for zero.

## What it does not guarantee

- This is a property of the source code. Tigr does not promise what the compiler or interpreter emits, and the repository has no timing test.
- Private keys, shared secrets and intermediate values are not wiped from memory.
- Whether the zero test raises is visible to the caller and in the timing; it depends on the peer's public key being a low-order point.
- The module provides key agreement only: no authentication and no key derivation. See [key exchange](key-exchange.md).

# Izar beacon API captures

Answers captured on 2026-12-29 from a running orb-devnet-1 beacon node (Silver `v0.1.0-alpha.27`, consensus-specs
v1.7.3), trimmed to a few entries. Every fork, Izar included, is at epoch 0 on that devnet, with 32-slot epochs.

- Validator records carry the leanXMSS key zero-padded to 48 bytes; duties carry the bare 40-byte key.
- `validators_by_xmss40.json` and `validators_by_padded48.json` answer the same validators looked up by the 40-byte
  key and by the 48-byte padded key.

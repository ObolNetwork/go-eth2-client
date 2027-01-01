orb-devnet-2 beacon API captures from a public Prysm v7.5.0 beacon node, 2027-01-01T19:55Z (genesis 2027-01-01
15:01 UTC, every fork including Izar at epoch 0, consensus-specs orbit-measurements-v1.7.5 `3da78e0f`).

Prysm's Izar validator records differ from Silver's (testdata/izar, orb-devnet-1): no `version` field, an extra
`withdrawal_credentials` field, and a bare 40-byte public key rather than one zero-padded to 48 bytes.

- `validators_prysm.json`: `POST /eth/v1/beacon/states/finalized/validators` for one key.
- `validators_by_index_prysm.json`: validator 0 at head.

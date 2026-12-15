### Breaking

- Read and write update keys of either algorithm through `updatekey.PublicKey` and `updatekey.SecretKey` (#4716 by @oneo-me): replace `updatekey.Generate()` with `updatekey.Generate(updatekey.Ed25519)`, `DecodePublic` and `DecodeSecret` with `ParsePublic` and `ParseSecret`, `EncodePublic(k)`, `EncodeSecret(k)` and `ID(k)` with `k.String()` and `k.ID()`, and a key used as an `ed25519` key with `k.Ed25519()`.

### Added

- Write one signed `nsgo-update.yaml` manifest of every target's update packages with each direct release, beside the unchanged appcasts, and check it in `nsgo publish preflight updates` (#4716 by @oneo-me).
- Sign update manifests with hybrid ML-DSA-65 and Ed25519 keys from `nsgo keygen -hybrid`, and with several keys from `NSGO_UPDATES_KEY` (#4716 by @oneo-me).
- Write, merge and sign the update manifest of packages built without `nsgo build`, such as with Nix, with `nsgo sign updates` (#4716 by @oneo-me).

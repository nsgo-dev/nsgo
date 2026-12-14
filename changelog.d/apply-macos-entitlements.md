### Changed

- Apply `macos.entitlements` from `nsgo.yaml` to macOS `nsgo dev` (across full, Go-only and asset-only reloads), `nsgo test -target macos`, and non-App-Store `nsgo build` (ad hoc, universal and `sign.identity` / Developer ID, merged with hardened-runtime entitlements when notarizing), omitting provisioning-profile-only entitlements and ad-hoc `keychain-access-groups` with a warning (#4580).

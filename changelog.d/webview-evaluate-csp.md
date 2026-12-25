### Changed

- Breaking: Take only an expression in `Ref.Evaluate`, with statements wrapped as `(() => { ... })()`. (#5694 by @houko)

### Fixed

- Run `Ref.Evaluate` on pages whose Content Security Policy refuses `eval`. (#5694 by @houko)

### Added

- Make `nsgo dev` exit on a taken `-port` with `-strict-port` or `dev.strict_port`, naming the port's holder. (#5224)
- Send `dev.headers` from `nsgo.yaml` with the dev server's app responses, for policies such as `frame-ancestors`. (#5224)

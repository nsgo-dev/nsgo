### Fixed

- Serve `nsgo mcp`'s app-defined tools and resources from every engine in a process under `nsgo dev -automation`, routing each call or read to the engine that registered it, instead of from one engine picked at random per request (#3996).

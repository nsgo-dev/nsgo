### Fixed

- Remove the data, cache, logs and user directories a platform test host makes for each app a test opens once the test ends, HarmonyOS's included, instead of leaving an `nsgo-test-*` directory in the temporary directory (#3958).

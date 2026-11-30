### Breaking

- Skip hidden resources and reject symlinks and likely credentials in packages (#2720 by @J4ck1e2000): remove symlinks and secrets from packaged directories, and list exact safe exceptions under `build.allow_resources`.

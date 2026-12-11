### Fixed

- Stop `dev.services` and the `nsgo test -failfast` process group when `nsgo` gets SIGHUP or SIGQUIT, such as from a closed terminal, or is killed or crashes, instead of leaving them running and holding their ports (#4027).

### Fixed

- Run every app a test opens under `nsgo test -target windows` on one thread, as the Linux test host does, so two apps open at once no longer draw with the backend's shared Direct2D devices and window registry from two threads, which corrupted the heap.

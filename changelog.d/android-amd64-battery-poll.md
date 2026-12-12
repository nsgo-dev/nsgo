### Fixed

- Wait for battery uevents on Android through `epoll_pwait`, as the amd64 app seccomp filter kills the process at `epoll_wait`, so an app starts on images that let the netlink socket bind, such as Waydroid (#4286).

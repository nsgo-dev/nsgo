---
title: Native libraries
description: Ship prebuilt shared libraries and Apple frameworks with a Go package.
group: Toolchain
order: 59
---

A Go package that loads a native library through purego ships it with an `nsgo-natives.yaml` in its directory. When an app imports the package, NSGo verifies the files, signs them and packages them. The app author does nothing extra.

macOS, Windows, Linux and Android arm64 builds disable cgo by default. When cgo is disabled for a target, `nsgo build` and `nsgo check` reject cgo in app packages, including imported packages in the app's module, warn when a dependency builds without its cgo files and reject known nonfunctional stubs; `nsgo add` applies the same checks to planned packages and their dependencies. For SQLite without cgo, use `github.com/ncruces/go-sqlite3` or its `gormlite` dialector for GORM instead of `github.com/mattn/go-sqlite3`. When an app genuinely needs cgo (such as SQLCipher or C/Objective-C bindings), opt in per target with [`build.cgo`](building/configuration.md#flags-tags-and-linker-flags) in `nsgo.yaml`. NSGo does not package the shared C libraries a cgo build links, and `nsgo build` and `nsgo package` fail when a binary links undeclared non-system shared libraries: link them statically, or declare them in an `nsgo-natives.yaml`, with their Linux packages under `linux`.

## Declare libraries

```yaml
version: 3
libraries:
  macos_arm64:
    - name: libexample.dylib
      path: lib/macos-arm64/libexample.dylib
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  macos_x64:
    - name: libexample.dylib
      url: https://downloads.example.org/v1.0/macos-x64/libexample.dylib
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  windows_arm64: []
  windows_x64: []
  linux_arm64: []
  linux_x64: []
  ios:
    - name: Example.framework
      url: https://downloads.example.org/v1.0/ios/Example
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  ios_simulator:
    - name: Example.framework
      path: lib/ios-simulator/Example
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  tvos: []
  tvos_simulator: []
  watchos: []
  watchos_simulator: []
  android_arm64:
    - name: libexample.so
      path: lib/android-arm64/libexample.so
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  android_x64: []
  harmonyos_arm64:
    - name: libexample.so
      path: lib/harmonyos-arm64/libexample.so
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  harmonyos_x64: []
```

- List every target where the package builds; `[]` means it needs nothing there.
- Version 1 covers desktop targets; version 2 adds iOS/tvOS frameworks, `linux` system packages and HTTPS-only downloads; version 3 adds watchOS frameworks (`watchos`, `watchos_simulator`), Android ABI shared libraries (`android_arm64`, `android_x64`) and HarmonyOS ABI shared libraries (`harmonyos_arm64`, `harmonyos_x64`).
- Each library has a `name`, either a `path` in the package or an https `url`, its `sha256`, and its `licenses`, which ship in the app's notices.
- `macos_universal` combines the two macOS entries with `lipo`. `harmonyos` packages both `harmonyos_arm64` and `harmonyos_x64` into one HAP.
- The web, mini programs and mini games are excluded: `nsgo-natives.yaml` rejects those target keys, and their builds package nothing from this file.

## Package and load

| Target | Where the library goes |
| --- | --- |
| macOS | `<app>.app/Contents/Frameworks` |
| Windows, Linux, terminal | Beside the executable |
| iOS, tvOS and watchOS | `<app>.app/Frameworks/<Name>.framework/<Name>` |
| iOS and tvOS (`-embed`) | `<Name>.xcframework` beside `<Module>.xcframework` |
| Android (APK / AAB) | `lib/<abi>/<name>` (`arm64-v8a` or `x86_64`) |
| Android (`-embed` AAR) | `jni/<abi>/<name>` (`arm64-v8a` or `x86_64`) |
| HarmonyOS (HAP) | `libs/<abi>/<name>` (`arm64-v8a` or `x86_64`) |

Load the library from that folder, relative to the executable (or from the app's native library directory on Android and HarmonyOS). Declare every peer library it needs too.

## Apple frameworks (iOS, tvOS and watchOS)

A framework must be an arm64 dynamic library for the right platform (device or simulator), no newer than the app's minimum OS, with the install name `@rpath/<Name>.framework/<Name>`. NSGo writes its `Info.plist` and signs it with the app (including inside the nested watchOS bundle of a watch-only App Store IPA).

For `nsgo build -embed` on iOS and tvOS, NSGo emits a companion `<Name>.xcframework` beside `<Module>.xcframework` matching `GhosttyVT.xcframework`, containing each selected device and simulator slice (keeping dual-architecture arm64 + x86_64 simulator binaries when provided, or thinning to the requested `-slices`). Add each companion XCFramework to the host app with **Embed & Sign**.

## Android and HarmonyOS shared libraries

- Android entries (`android_arm64` for `arm64-v8a`, `android_x64` for `x86_64`) must be named `lib<name>.so` (excluding the reserved `libnsgo.so`) and validated as 64-bit little-endian ELF shared libraries (`ET_DYN` without `PT_INTERP`) for the target CPU. They ship in `lib/<abi>/` for APKs and App Bundles and in `jni/<abi>/` for `-embed` AARs.
- HarmonyOS entries (`harmonyos_arm64` for `arm64-v8a`, `harmonyos_x64` for `x86_64`) must be ELF shared libraries (`.so` or `.so.<version>`) for the target CPU and are stored uncompressed in `libs/<abi>/` inside the HAP.

## Linux packages

`linux` (version 2 and 3) names the system packages the app's `.deb` and Arch package should depend on or recommend:

```yaml
version: 2
libraries:
  # ...
linux:
  linux_x64:
    depends:
      deb: [libva2, libva-drm2, libpulse0]
      arch: [libva, libpulse]
    recommends:
      deb: [va-driver-all]
      arch: ["intel-media-driver: hardware decoding on Intel GPUs"]
  linux_arm64:
    depends:
      deb: [libavcodec61, libavformat61, libpulse0]
      arch: [ffmpeg, libpulse]
```

## Preserve files when vendoring

Embed the manifest and licenses so `go mod vendor` keeps them:

```go
import "embed"

//go:embed nsgo-natives.yaml licenses/*
var _ embed.FS
```

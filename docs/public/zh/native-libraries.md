---
title: 原生库
description: 随 Go 包附带预编译的共享库和 Apple framework。
group: 工具链
order: 59
---

通过 purego 加载原生库的 Go 包，在自己的目录里放一个 `nsgo-natives.yaml` 来附带它。应用导入这个包时，NSGo 会校验、签名并打包这些文件，应用作者无需任何额外步骤。

macOS、Windows、Linux 和 Android arm64 的构建默认禁用 cgo。对仍禁用 cgo 的目标，`nsgo build` 和 `nsgo check` 会拒绝应用包（含应用模块内导入的包）中的 cgo 文件，在依赖包跳过 cgo 文件构建时发出警告，并拒绝已知无法运行的桩实现；`nsgo add` 也会对计划添加的包及其依赖执行同样检查。无 cgo 场景下 SQLite 请用 `github.com/ncruces/go-sqlite3`，GORM 用它的 `gormlite` 方言，取代 `github.com/mattn/go-sqlite3`。若应用确实需要 cgo（例如 SQLCipher 或 C/Objective-C 绑定），可在 `nsgo.yaml` 中通过 [`build.cgo`](building/configuration.md#参数标签与链接器参数) 按目标启用。NSGo 不会自动打包 cgo 构建链接的 C 共享库，且当二进制文件动态链接了未声明的非系统共享库时，`nsgo build` 与 `nsgo package` 会报错中止：请静态链接，或在 `nsgo-natives.yaml` 中声明，Linux 软件包写在 `linux` 下。

## 声明库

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

- 列出这个包能构建的每个目标；`[]` 表示该目标不需要库。
- 版本 1 覆盖桌面目标；版本 2 新增 iOS/tvOS framework、`linux` 系统软件包声明和强制 HTTPS 下载；版本 3 新增 watchOS framework（`watchos`、`watchos_simulator`）、Android ABI 共享库（`android_arm64`、`android_x64`）以及鸿蒙 ABI 共享库（`harmonyos_arm64`、`harmonyos_x64`）。
- 每个库有 `name`、包内的 `path` 或 https 的 `url`（二选一）、`sha256` 和 `licenses`，许可证会写入应用的声明文件。
- `macos_universal` 用 `lipo` 合并两个 macOS 条目。`harmonyos` 会将 `harmonyos_arm64` 和 `harmonyos_x64` 同时打包进同一个 HAP。
- Web、小程序与小游戏明确排除：`nsgo-natives.yaml` 拒绝声明这些目标键，对应构建也不会从此文件打包任何内容。

## 打包与加载

| 目标 | 库的位置 |
| --- | --- |
| macOS | `<app>.app/Contents/Frameworks` |
| Windows、Linux、终端 | 可执行文件旁边 |
| iOS、tvOS 与 watchOS | `<app>.app/Frameworks/<Name>.framework/<Name>` |
| iOS 与 tvOS（`-embed`） | 与 `<Module>.xcframework` 并列的 `<Name>.xcframework` |
| Android（APK / AAB） | `lib/<abi>/<name>`（`arm64-v8a` 或 `x86_64`） |
| Android（`-embed` AAR） | `jni/<abi>/<name>`（`arm64-v8a` 或 `x86_64`） |
| 鸿蒙（HAP） | `libs/<abi>/<name>`（`arm64-v8a` 或 `x86_64`） |

从这个目录加载库，路径相对于可执行文件（Android 与鸿蒙上从应用的原生库目录加载）。它依赖的其他库也要一并声明。

## Apple framework（iOS、tvOS 与 watchOS）

framework 必须是对应平台（真机或模拟器）的 arm64 动态库，最低系统版本不高于应用的，install name 为 `@rpath/<Name>.framework/<Name>`。NSGo 会写出它的 `Info.plist`，并与应用一起签名（包含 watch-only App Store IPA 内嵌的 watchOS 包）。

在 iOS 与 tvOS 上执行 `nsgo build -embed` 时，NSGo 会为每个第三方 framework 在 `<Module>.xcframework` 旁边写出配套的 `<Name>.xcframework`（布局和签名与 `GhosttyVT.xcframework` 一致），包含所选真机和模拟器切片（若模拟器提供 arm64 + x86_64 通用二进制则完整保留，或按 `-slices` 裁剪）。宿主应用以 **Embed & Sign** 添加每个配套 XCFramework。

## Android 与鸿蒙共享库

- Android 条目（`android_arm64` 对应 `arm64-v8a`，`android_x64` 对应 `x86_64`）必须命名为 `lib<name>.so`（不允许使用保留名 `libnsgo.so`），并校验为目标 CPU 的 64 位小端 ELF 共享库（无 `PT_INTERP` 的 `ET_DYN`）。APK 和 App Bundle 放入 `lib/<abi>/`，`-embed` AAR 放入 `jni/<abi>/`。
- 鸿蒙条目（`harmonyos_arm64` 对应 `arm64-v8a`，`harmonyos_x64` 对应 `x86_64`）必须为目标 CPU 的 ELF 共享库（`.so` 或 `.so.<version>`），不压缩地存入 HAP 的 `libs/<abi>/`。

## Linux 软件包

`linux`（版本 2 与版本 3）指定应用的 `.deb` 和 Arch 包应依赖或推荐的系统软件包：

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

## vendor 时保留文件

嵌入清单和许可证，让 `go mod vendor` 保留它们：

```go
import "embed"

//go:embed nsgo-natives.yaml licenses/*
var _ embed.FS
```

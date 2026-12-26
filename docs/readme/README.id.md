<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/en-dark.webp">
    <img src="../../.github/banner/en-light.webp" alt="NSGo: UI native di setiap platform, ditulis dalam Go" width="100%">
  </picture>
</h1>

<p align="center">
  <a href="../../README.md">English</a> | <a href="README.zh-CN.md">简体中文</a> | <a href="README.zh-TW.md">繁體中文</a> | <a href="README.ja.md">日本語</a> | <a href="README.ko.md">한국어</a> | <a href="README.es.md">Español</a> | <a href="README.fr.md">Français</a> | <a href="README.de.md">Deutsch</a> | <a href="README.pt.md">Português</a> | <a href="README.ru.md">Русский</a> | <a href="README.it.md">Italiano</a> | <a href="README.vi.md">Tiếng Việt</a> | <strong>Bahasa Indonesia</strong> | <a href="README.tr.md">Türkçe</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="../../LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <a href="https://getmac.io"><img alt="Builds Powered by GetMac" src="https://getmac.io/badge.svg"></a>
</p>

<p align="center">
  Mesin UI native lintas platform dengan backend Go: logika aplikasi, graf reaktif, dan tata letak berjalan di Go, dan setiap platform menggambar dengan UI native-nya sendiri, mengikuti desain <a href="https://nsh.dev">Native Shell (NSH)</a> untuk tim yang menginginkan model NSH tanpa menulis Rust.
</p>

## Memulai

Dengan [Go](https://go.dev/dl/) 1.27.5 atau lebih baru, dan Xcode untuk iOS, tvOS, dan watchOS, pasang `nsgo` ([cara lain](../../docs/public/id/getting-started.md#memasang-nsgo)):

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # atau, tanpa Homebrew, di macOS dan Linux
nsgo init -module example.com/hello hello
cd hello
nsgo dev # -target web, ios_simulator, tvos_simulator, watchos_simulator, android, atau miniprogram_wechat untuk menjalankan di tempat lain
```

Aplikasi adalah komponen Go yang mengembalikan elemen, dengan signal memperbarui apa yang membacanya:

```go
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.Box("gap-3 p-6",
		core.Text{Class: "text-xl font-semibold", ContentFunc: core.Format("Clicks: %d", count)},
		ui.Button{Text: "Click me", OnPress: func() { count.Set(count.Get() + 1) }},
	)
}

func main() { nsgo.Run(Root) }
```

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/desktop-en-dark.jpg">
    <img src="../../docs/assets/screens/desktop-en-light.jpg" alt="Halaman selamat datang gallery di desktop" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/phone-en-dark.jpg">
    <img src="../../docs/assets/screens/phone-en-light.jpg" alt="Daftar komponen gallery di ponsel" width="21.6%">
  </picture>
</p>

`nsgo doctor` mencantumkan target yang dapat dibangun dan dijalankan mesin ini, serta apa yang kurang untuk yang lain. Untuk mencoba apa yang ada di `main` sebelum dirilis, jalankan `go get github.com/nsgo-dev/nsgo@main`.

## Sorotan

- **View native.** Teks, input, gulir, menu, dan aksesibilitas adalah milik masing-masing platform; efek seperti Liquid Glass ditiru di platform lain.
- **Semua platform dari satu Mac.** Go dan Xcode membangun setiap target: tanpa Android SDK, JDK, GTK, atau toolchain Windows, dan NDK hanya untuk emulator Android x86_64.
- **Pembaruan yang presisi.** Komponen berjalan sekali dan signal hanya memperbarui bagian yang membacanya, dengan tata letak flexbox dan grid, gaya, animasi, dan lokalisasi.
- **Komponen dan layanan platform.** `base` menyediakan komponen tanpa gaya, dari tombol hingga `DataTable` sejuta baris, `ui` memberi tampilannya, dan layanan platform mencakup navigasi, notifikasi, pemilih, dan jendela.
- **Kecil dan cepat.** Aplikasi penghitung berukuran sekitar 8 MB di desktop dan mulai lebih cepat daripada NSH, MyGo, dan GPUI dalam tolok ukur NSGo.

## Platform

macOS, iOS dan App Clips, tvOS, watchOS, Android, Windows, Linux, dan Web sudah berjalan; HarmonyOS, program mini WeChat, QQ, Alipay, dan Douyin, serta game mini WeChat dan Douyin masih eksperimental. [ARCHITECTURE.md](../../ARCHITECTURE.md#platforms) menjelaskan bagaimana setiap target menjangkau sistemnya, dan aplikasi juga dapat disematkan ke dalam aplikasi iOS, Android, desktop Go, dan web milik sendiri.

## Pengujian

Pengujian menggunakan `nsgotest` untuk menekan, mengetik, dan membaca layar seperti pengguna; `nsgo test` menjalankan tes secara headless atau, dengan `-target`, di sebuah platform ([dokumentasi](../../docs/public/id/testing.md)).

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }
func TestClick(t *testing.T) {
	app := nsgotest.Start(t, Root)
	var before int
	fmt.Sscanf(app.Find("text:/^Clicks: /").Text, "Clicks: %d", &before)
	app.Press("role:button Click me")
	app.Find(fmt.Sprintf("text:Clicks: %d", before+1))
}
```

## Status

NSGo masih tahap awal, dan API-nya belum stabil. [Rilis](https://github.com/nsgo-dev/nsgo/releases) mencantumkan perubahan di setiap rilis, dan [issue](https://github.com/nsgo-dev/nsgo/issues) melacak apa yang masih kurang.

## Dokumentasi

[Dokumentasi](https://nsgo.dev/id/docs/) mencakup komponen dan state, tata letak, gaya, navigasi, referensi komponen, lokalisasi, pengujian, penyematan, build, dan distribusi; [demo langsung](https://nsgo.dev/gallery/) menjalankan gallery di browser. Agen pemrograman mempelajari NSGo dari skill-nya, `bunx skills add nsgo-dev/nsgo`, dan membaca dokumentasi dalam format Markdown dari [llms.txt](https://nsgo.dev/llms.txt).

Untuk game, [NSGo Game](https://github.com/nsgo-dev/game) membangun game 2D dan 3D di atas NSGo dengan editor scene dan [template proyek](https://github.com/nsgo-dev/game/blob/main/docs/en/templates.md), seperti `nsgo init platformer2d mygame`. Untuk TSX, [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) menulis aplikasi seperti NSH, dengan pembaruan langsung yang mempertahankan state dan paket bertanda tangan serta ber-sandbox yang dijalankan aplikasi Go: `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`.

## Pengembangan

```sh
go tool nsgo dev examples/gallery   # menjalankan gallery
go tool nsgo check                  # memeriksa setiap paket
go tool nsgo test                   # pengujian setiap paket
```

Jalankan `go tool nsgo check` dan `go tool nsgo test` pada commit yang Anda push, lalu isi blok `Local CI` di templat pull request, yang oleh `pr-triage.yml` diubah menjadi `local-ci-pass`, `local-ci-fail`, atau `local-ci-skipped`; [Membuat perubahan](https://nsgo.dev/id/docs/contributing/changes/) menjelaskan apa yang dibutuhkan blok tersebut. [Berkontribusi](https://nsgo.dev/id/docs/contributing/) berisi sisa penyiapannya; baca [ARCHITECTURE.md](../../ARCHITECTURE.md) dan [AGENTS.md](../../AGENTS.md) sebelum mengubah kode, dan [CHANGELOG.md](../../CHANGELOG.md) untuk apa yang berubah sejak rilis terakhir.

## Komunitas

Pertanyaan, ide, dan apa yang Anda bangun dengan NSGo disambut di grup Telegram [@nsgo_dev](https://t.me/nsgo_dev); laporkan bug dan usulkan perubahan di [issue](https://github.com/nsgo-dev/nsgo/issues). Ikuti penulisnya di [GitHub](https://github.com/oneo-me), [blog](https://oneo.me), dan [X](https://x.com/oneo666), atau sponsori di [GitHub Sponsors](https://github.com/sponsors/oneo-me).

## Sponsor

<a href="https://blacksmith.sh"><img src="../../.github/sponsors/blacksmith-powered-wob.png" alt="CI powered by Blacksmith" width="300"></a>

## Lisensi

Dilisensikan di bawah [Apache License, Version 2.0](../../LICENSE). NSGo adalah port dari NSH, dan [NOTICE](../../NOTICE) mencatat atribusi yang menjadi kewajiban port tersebut. Nama dan logo NSGo adalah merek dagang ONEO yang tidak dicakup lisensi; [TRADEMARKS.md](../../TRADEMARKS.md) menjelaskan cara Anda boleh menggunakannya.

Kecuali Anda menyatakan sebaliknya secara eksplisit, setiap kontribusi yang Anda kirimkan dengan sengaja untuk disertakan dalam NSGo, sebagaimana didefinisikan dalam lisensi Apache-2.0, akan dilisensikan di bawah Apache-2.0, tanpa syarat atau ketentuan tambahan apa pun.

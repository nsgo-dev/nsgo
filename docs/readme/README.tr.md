<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/en-dark.webp">
    <img src="../../.github/banner/en-light.webp" alt="NSGo: Go ile yazılmış her platformda yerel arayüz" width="100%">
  </picture>
</h1>

<p align="center">
  <a href="../../README.md">English</a> | <a href="README.zh-CN.md">简体中文</a> | <a href="README.zh-TW.md">繁體中文</a> | <a href="README.ja.md">日本語</a> | <a href="README.ko.md">한국어</a> | <a href="README.es.md">Español</a> | <a href="README.fr.md">Français</a> | <a href="README.de.md">Deutsch</a> | <a href="README.pt.md">Português</a> | <a href="README.ru.md">Русский</a> | <a href="README.it.md">Italiano</a> | <a href="README.vi.md">Tiếng Việt</a> | <a href="README.id.md">Bahasa Indonesia</a> | <strong>Türkçe</strong>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="../../LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <a href="https://getmac.io"><img alt="Builds Powered by GetMac" src="https://getmac.io/badge.svg"></a>
</p>

<p align="center">
  Go arka uçlu çapraz platform yerel arayüz motoru: uygulama mantığı, tepkisel (reactive) grafik ve yerleşim Go içinde çalışır; her platform kendi yerel arayüzüyle çizer ve Rust yazmadan NSH'nin modelini isteyen ekipler için <a href="https://nsh.dev">Native Shell (NSH)</a> tasarımını izler.
</p>

## Başlarken

[Go](https://go.dev/dl/) 1.27.5 veya üzeri (ve iOS, tvOS, watchOS için Xcode) ile `nsgo` aracını kurun ([diğer yöntemler](../../docs/public/tr/getting-started.md#nsgo-kurmak)):

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # ya da Homebrew olmadan, macOS ve Linux'ta
nsgo init -module example.com/hello hello
cd hello
nsgo dev # başka yerde çalıştırmak için -target web, ios_simulator, tvos_simulator, watchos_simulator, android veya miniprogram_wechat
```

Bir uygulama, öğeler döndüren Go bileşenleridir; sinyaller ise onları okuyanı günceller:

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
    <img src="../../docs/assets/screens/desktop-en-light.jpg" alt="Masaüstünde galerinin karşılama sayfası" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/phone-en-dark.jpg">
    <img src="../../docs/assets/screens/phone-en-light.jpg" alt="Telefonda galerinin bileşen listesi" width="21.6%">
  </picture>
</p>

`nsgo doctor` bu makinenin hangi hedefleri derleyip çalıştırdığını ve diğerlerinin neye ihtiyacı olduğunu listeler. Yayımlanmadan önce `main` üzerindeki yenilikleri denemek için `go get github.com/nsgo-dev/nsgo@main` çalıştırın.

## Öne çıkanlar

- **Yerel görünümler.** Metin, giriş, kaydırma, menüler ve erişilebilirlik her platformun kendisine aittir; Liquid Glass gibi efektler diğerlerinde taklit edilir.
- **Tek bir Mac'ten tüm platformlar.** Go ve Xcode tüm hedefleri derler: Android SDK, JDK, GTK veya Windows araç zinciri gerekmez; NDK yalnızca x86_64 Android emülatörü içindir.
- **İnce taneli güncellemeler.** Bileşenler bir kez çalışır ve sinyaller yalnızca kendilerini okuyanı günceller; flexbox ve grid yerleşimi, stiller, animasyonlar ve yerelleştirmeyle birlikte.
- **Bileşenler ve platform servisleri.** `base` düğmelerden milyon satırlı `DataTable` bileşenine kadar stilsiz bileşenler sunar, `ui` bunları stillendirir; platform servisleri gezinme, bildirimler, seçiciler ve pencereleri kapsar.
- **Küçük ve hızlı.** Bir sayaç uygulaması masaüstünde yaklaşık 8 MB tutar ve NSGo kıyaslamalarında NSH, MyGo ve GPUI'den daha hızlı başlar.

## Platformlar

macOS, iOS ve App Clips, tvOS, watchOS, Android, Windows, Linux ve Web bugün çalışır; HarmonyOS, WeChat, QQ, Alipay ve Douyin mini programları ile WeChat ve Douyin mini oyunları deneyseldir. [ARCHITECTURE.md](../../ARCHITECTURE.md#platforms) her hedefin sistemine nasıl ulaştığını açıklar; uygulamalar ayrıca kendi iOS, Android, Go masaüstü ve web uygulamalarına da gömülebilir.

## Test

Testler kullanıcı gibi basmak, yazmak ve ekranı okumak için `nsgotest` kullanır; `nsgo test` bunları başsız veya `-target` ile bir platform üzerinde çalıştırır ([belgeler](../../docs/public/tr/testing.md)).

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

## Durum

NSGo henüz erken aşamadadır ve API'si henüz kararlı değildir. [Releases](https://github.com/nsgo-dev/nsgo/releases) her sürümde nelerin değiştiğini, [issues](https://github.com/nsgo-dev/nsgo/issues) ise hâlâ nelerin eksik olduğunu takip eder.

## Belgeler

[Belgeler](https://nsgo.dev/tr/docs/) bileşenler ve durum, yerleşim, stiller, gezinme, bileşen referansı, yerelleştirme, test, gömme, derleme ve dağıtımı kapsar; [canlı demo](https://nsgo.dev/gallery/) galeriyi tarayıcıda çalıştırır. Kodlama ajanları NSGo'yu `bunx skills add nsgo-dev/nsgo` becerisinden öğrenir ve belgeleri [llms.txt](https://nsgo.dev/llms.txt) üzerinden Markdown olarak okur.

Oyunlar için [NSGo Game](https://github.com/nsgo-dev/game), NSGo üzerinde Go ile 2D ve 3D oyunlar geliştirir; sahne düzenleyici ve [proje şablonları](https://github.com/nsgo-dev/game/blob/main/docs/en/templates.md) içerir, örneğin `nsgo init platformer2d mygame`. TSX için [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) uygulamaları NSH'nin yaptığı gibi yazar; durumu koruyan sıcak güncellemeler ve bir Go uygulamasının çalıştırdığı imzalı, korumalı paketler sunar: `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`.

## Geliştirme

```sh
go tool nsgo dev examples/gallery   # galeriyi çalıştır
go tool nsgo check                  # tüm paketleri denetle
go tool nsgo test                   # tüm paketlerin testlerini çalıştır
```

Gönderdiğiniz commit üzerinde `go tool nsgo check` ve `go tool nsgo test` çalıştırın, ardından pull request şablonundaki `Local CI` bloğunu doldurun; `pr-triage.yml` bunu `local-ci-pass`, `local-ci-fail` veya `local-ci-skipped` olarak değiştirir. Bloğun neye ihtiyacı olduğunu [Değişiklik yapmak](https://nsgo.dev/tr/docs/contributing/changes/) açıklar. Kurulumun geri kalanı [Katkıda bulunma](https://nsgo.dev/tr/docs/contributing/) sayfasındadır; kod değiştirmeden önce [ARCHITECTURE.md](../../ARCHITECTURE.md) ve [AGENTS.md](../../AGENTS.md) dosyalarını, son sürümden beri değişenler için [CHANGELOG.md](../../CHANGELOG.md) dosyasını okuyun.

## Topluluk

Sorularınız, fikirleriniz ve NSGo ile yaptıklarınız Telegram grubu [@nsgo_dev](https://t.me/nsgo_dev) içinde memnuniyetle karşılanır; hataları [issues](https://github.com/nsgo-dev/nsgo/issues) üzerinden bildirin ve değişiklik önerin. Yazarı [GitHub](https://github.com/oneo-me), [blog](https://oneo.me) ve [X](https://x.com/oneo666) üzerinden takip edin veya [GitHub Sponsors](https://github.com/sponsors/oneo-me) üzerinden destek olun.

## Sponsorlar

<a href="https://blacksmith.sh"><img src="../../.github/sponsors/blacksmith-powered-wob.png" alt="CI powered by Blacksmith" width="300"></a>

## Lisans

[Apache License, Version 2.0](../../LICENSE) altında lisanslanmıştır. NSGo, NSH'nin bir portudur ve [NOTICE](../../NOTICE) bu portun atıf kayıtlarını içerir. NSGo adı ve logosu, lisansın kapsamadığı ONEO markalarıdır; bunları nasıl kullanabileceğiniz [TRADEMARKS.md](../../TRADEMARKS.md) dosyasında açıklanır.

Aksi açıkça belirtilmedikçe, Apache-2.0 lisansında tanımlandığı şekilde NSGo'ya dahil edilmek üzere tarafınızdan bilerek gönderilen her katkı, ek şart veya koşul olmaksızın Apache-2.0 kapsamında lisanslanır.

---
title: Değişiklik yapmak
description: "NSGo'ya bir pull request'in gerektirdikleri: her arka uç, testler, belgeler ve bir değişiklik günlüğü satırı."
group: Katkıda bulunma
order: 112
---

## Başlamadan önce

Bir düzeltmeden büyük her şey için önce tasarımda anlaşmak üzere bir issue veya tartışma açın. Açık sorular [ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md#open-questions) içinde karara bağlanır.

## Her arka uç

Bir arka uçtaki değişiklik genellikle diğerlerine de aittir. Onu her hedefte yapın veya eksiklik için platformunun etiketiyle bir [issue](https://github.com/nsgo-dev/nsgo/issues/new) açın.

## Denetimler

```sh
go tool nsgo check   # vet every package
go tool nsgo test    # every package's tests
```

Değiştirdiğiniz şey için bir test ekleyin ve dokunduğunuz platformlarda [galeriyi](../contributing.md#galeri) çalıştırın. `gofmt` ile biçimlendirin; CI biçimlendirilmemiş dosyalarda başarısız olur.

## Pull request

1. Ona `fix(linux): keep the caret after a paste` gibi bir Conventional Commit başlığı verin; bu squash commit'i olur.
2. Şablonu doldurun: dokunulan hedefler, önce ve sonra ekran görüntüleri, çalıştırılan denetimler.
3. `Local CI` bloğunu doldurun: gönderdiğiniz commit, `main` tabanı, her komut ve çıkış kodu `→ N` olarak, sonuç ve yerel çalıştırmanın kapsamadıkları.

Bir bot pull request'i bu bloktan `local-ci-pass`, `local-ci-fail` veya `local-ci-skipped` olarak etiketler. Birleştirmeye yine zorunlu denetimler karar verir.

Bir test değiştirmeden (bir `_test.go` dosyası, bir `testdata` fikstürü ya da `internal/moduletest`) kod değiştiren bir `fix`, test ekleyene ya da açıklamasında nedenini söyleyen ve `No test:` ile başlayan bir satır olana kadar `needs-regression-test` etiketini alır; yalnızca gerçek bir cihazın, bir giriş yönteminin ya da GPU cihaz kaybının gösterdiği bir hata buna örnektir. Etiket birleştirmeyi asla engellemez.

## Belgeler ve değişiklik günlüğü

- Bilgileri değişen belgeyi güncelleyin: NSGo'nun nasıl çalıştığı için `docs/architecture/`, uygulamaların onu nasıl kullandığı için `docs/public/` ([Belgeler ve web sitesi](docs.md)).
- `README.md` ve `docs/readme/README.zh-CN.md`'yi eşdeğer tutun.
- Kullanıcıların görebildiklerini `(#12 by @you)` gibi tek bir satır olarak, `changelog.d/` içinde kendine ait bir dosyada, `### Fixed` gibi başlığının altında kaydedin ([biçim](https://github.com/nsgo-dev/nsgo/blob/main/changelog.d/README.md)).
- Uygulamaları kodlarını düzenlemeye zorlayan değişiklikleri, nasıl güncelleneceğini söyleyerek `### Breaking` altına koyun. Salt yeniden adlandırma ya da taşıma ise eski adı bir küçük sürüm boyunca `//go:fix inline` ve `Deprecated:` ile işaretli bir yönlendirme bildirimi olarak tutar ve `### Deprecated` altına yazılır ([yeniden adlandırma ve taşıma](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/api-stability.md#renames-and-moves)).

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// shareCatalog holds the words the share extension says; its importPath is the key an app's catalogs supply them under.
var shareCatalog = &nativeCatalog{importPath: nsgoModule + "/mobile/locales", languages: []string{"en", "ja", "zh-Hans", "zh-Hant"}, messages: map[string]map[string]string{
	"en": {
		"shareSaved":    "Saved. Open {app} to continue.",
		"shareFailed":   "{app} couldn't receive this. Try sharing it again.",
		"shareTooLarge": "This is too much to share at once. Share fewer or smaller items.",
		"shareDone":     "Done",
		"shareCancel":   "Cancel",
	},
	"ja": {
		"shareSaved":    "保存しました。続けるには{app}を開いてください。",
		"shareFailed":   "{app}で受け取れませんでした。もう一度共有してみてください。",
		"shareTooLarge": "一度に共有する内容が多すぎます。項目を減らすか、サイズを小さくして共有してください。",
		"shareDone":     "完了",
		"shareCancel":   "キャンセル",
	},
	"zh-Hans": {
		"shareSaved":    "已保存。打开{app}即可继续。",
		"shareFailed":   "{app}没能收到这些内容，请再分享一次。",
		"shareTooLarge": "一次分享的内容太多。请分享更少或更小的项目。",
		"shareDone":     "完成",
		"shareCancel":   "取消",
	},
	"zh-Hant": {
		"shareSaved":    "已儲存。開啟{app}以繼續。",
		"shareFailed":   "{app}無法接收此內容，請再分享一次。",
		"shareTooLarge": "一次分享的內容過多。請分享較少或較小的項目。",
		"shareDone":     "完成",
		"shareCancel":   "取消",
	},
}}

// shareStrings are the share extension's Localizable.strings keys beside appName, the app's name, by the mobile/locales message each says.
var shareStrings = []string{"shareSaved", "shareFailed", "shareTooLarge", "shareDone", "shareCancel"}

// writeShareStrings writes a Localizable.strings into the share extension's .lproj directory for each language the app shows, holding its name and the extension's words with the app named, which the extension reads by the user's languages as UIKit picks a bundle's localization. The words are mobile/locales', unless the app's catalogs supply them. It returns the source language, which the extension falls back to.
func writeShareStrings(p *project, appex string) (string, error) {
	source := shareCatalog.languages[0]
	langs := []string{source}
	words := shareCatalog.with(nil)
	c, err := p.loadedCatalog()
	if err != nil {
		return "", err
	}
	if c != nil {
		source, langs, words = c.source, c.languages(), shareCatalog.with(c)
	}
	names, err := p.appNames()
	if err != nil {
		return "", err
	}
	for _, lang := range langs {
		name := p.Name
		if names != nil {
			if n, ok := names.names[lang]; ok {
				name = n
			} else {
				name = names.names[names.source]
			}
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%s = %s;\n", appleString("appName"), appleString(name))
		for _, key := range shareStrings {
			text, _, err := words.text(lang, key, map[string]string{"app": name})
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&b, "%s = %s;\n", appleString(key), appleString(text))
		}
		dir := filepath.Join(appex, lang+".lproj")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(dir, "Localizable.strings"), []byte(b.String()), 0o644); err != nil {
			return "", err
		}
	}
	return source, nil
}

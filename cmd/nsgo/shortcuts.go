package main

import (
	"fmt"
	"strings"
)

// iosShortcutsPlist returns the UIApplicationShortcutItems Info.plist entry for
// static shortcuts declared in nsgo.yaml on iOS (omitted on tvOS and App Clips).
func (p *project) iosShortcutsPlist(sys *appleOS) string {
	if sys != iOS || p.clipParent != "" || len(p.Shortcuts) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\t<key>UIApplicationShortcutItems</key>\n\t<array>")
	for _, s := range p.Shortcuts {
		b.WriteString("\n\t\t<dict>")
		fmt.Fprintf(&b, "\n\t\t\t<key>UIApplicationShortcutItemType</key><string>%s</string>", xmlText(s.ID))
		fmt.Fprintf(&b, "\n\t\t\t<key>UIApplicationShortcutItemTitle</key><string>%s</string>", xmlText(s.Title))
		if s.Subtitle != "" {
			fmt.Fprintf(&b, "\n\t\t\t<key>UIApplicationShortcutItemSubtitle</key><string>%s</string>", xmlText(s.Subtitle))
		}
		if s.Icon != "" {
			fmt.Fprintf(&b, "\n\t\t\t<key>UIApplicationShortcutItemIconSymbolName</key><string>%s</string>", xmlText(s.Icon))
		}
		fmt.Fprintf(&b, "\n\t\t\t<key>UIApplicationShortcutItemUserInfo</key><dict><key>nsgo.link</key><string>%s</string></dict>", xmlText(s.Link))
		b.WriteString("\n\t\t</dict>")
	}
	b.WriteString("\n\t</array>")
	return b.String()
}

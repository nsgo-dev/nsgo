package apk

import (
	"encoding/xml"
	"fmt"
)

const (
	shortcutsXMLName  = "shortcuts"
	shortcutsXMLFile  = "res/xml/" + shortcutsXMLName + ".xml"
	shortcutAction    = "dev.oneo.nsgo.ACTION_SHORTCUT"
	shortcutExtraID   = "dev.oneo.nsgo.shortcut_id"
	shortcutActivity  = "dev.oneo.nsgo.NsgoActivity"
	shortcutsMetaName = "android.app.shortcuts"
)

// Shortcut declares one static Android launcher shortcut written to
// res/xml/shortcuts.xml and linked from NsgoActivity's android.app.shortcuts
// meta-data.
type Shortcut struct {
	ID       string
	Title    string
	Subtitle string
	Icon     string
	Link     string
}

type shortcutLabelIDs struct {
	shortID uint32
	longID  uint32
}

func (m Manifest) shortcutStrings() []stringResource {
	var out []stringResource
	for i, s := range m.Shortcuts {
		prefix := fmt.Sprintf("nsgo_shortcut_%d", i)
		out = append(out, stringResource{
			name:   prefix + "_short",
			values: map[string]string{"": s.Title},
		})
		if s.Subtitle != "" {
			out = append(out, stringResource{
				name:   prefix + "_long",
				values: map[string]string{"": s.Subtitle},
			})
		}
	}
	return out
}

func (m Manifest) shortcutLabelIDs() []shortcutLabelIDs {
	next := nameResourceID(m.Icon != nil) + 1 + uint32(2*len(m.Widgets))
	out := make([]shortcutLabelIDs, len(m.Shortcuts))
	for i, s := range m.Shortcuts {
		out[i].shortID = next
		next++
		if s.Subtitle != "" {
			out[i].longID = next
			next++
		}
	}
	return out
}

func (m Manifest) shortcutsXMLResourceID() uint32 {
	id := xmlResourceID(m)
	if m.networkPolicy() {
		id++
	}
	if m.Game {
		id++
	}
	id += uint32(len(m.Widgets))
	return id
}

func (m Manifest) shortcutsXMLResources() []xmlResource {
	if len(m.Shortcuts) == 0 {
		return nil
	}
	return []xmlResource{{
		name: shortcutsXMLName,
		file: shortcutsXMLFile,
		node: func() *node { return shortcutsConfig(m) },
	}}
}

func shortcutsConfig(m Manifest) *node {
	root := &node{name: xml.Name{Local: "shortcuts"}}
	ids := m.shortcutLabelIDs()
	for i, s := range m.Shortcuts {
		sc := &node{name: xml.Name{Local: "shortcut"}}
		setAttr(sc, androidNS, "shortcutId", s.ID)
		setAttr(sc, androidNS, "enabled", "true")
		setAttr(sc, androidNS, "shortcutShortLabel", fmt.Sprintf("@0x%08x", ids[i].shortID))
		if ids[i].longID != 0 {
			setAttr(sc, androidNS, "shortcutLongLabel", fmt.Sprintf("@0x%08x", ids[i].longID))
		}
		if m.Icon != nil {
			setAttr(sc, androidNS, "icon", iconResource)
		}
		intent := &node{name: xml.Name{Local: "intent"}}
		setAttr(intent, androidNS, "action", shortcutAction)
		setAttr(intent, androidNS, "targetPackage", m.Package)
		setAttr(intent, androidNS, "targetClass", shortcutActivity)
		setAttr(intent, androidNS, "data", s.Link)

		extra := &node{name: xml.Name{Local: "extra"}}
		setAttr(extra, androidNS, "name", shortcutExtraID)
		setAttr(extra, androidNS, "value", s.ID)
		intent.kids = append(intent.kids, extra)

		sc.kids = append(sc.kids, intent)
		root.kids = append(root.kids, sc)
	}
	return root
}

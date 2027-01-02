// Package locales says the words the backends show and announce in the language the app shows: those of the platforms' menus, the standard items' and the menus apps build around them, of macOS's permission guide, its panel with the titles of System Settings' privacy panes, the localized words core.KeyLabel shows for named keyboard keys, and the roles and states the screen readers of Android and Windows announce where the system has no word of its own. Apps supply other languages in their catalogs, under the key github.com/nsgo-dev/nsgo/desktop/locales.
package locales

import (
	"strconv"

	"github.com/nsgo-dev/nsgo/core"
)

//go:generate go tool nsgo i18n

func init() {
	core.SetKeyLabelLookup(keyLabel)
	core.SetAlertDismissLabelLookup(func(lang string) string { return In(lang).Ok() })
}

func keyLabel(key, lang string) string {
	msgs := In(lang)
	switch key {
	case "enter":
		return msgs.KeyEnter()
	case "escape":
		return msgs.KeyEscape()
	case "tab":
		return msgs.KeyTab()
	case "backspace":
		return msgs.KeyBackspace()
	case "delete":
		return msgs.KeyDelete()
	case "home":
		return msgs.KeyHome()
	case "end":
		return msgs.KeyEnd()
	case "pageup":
		return msgs.KeyPageUp()
	case "pagedown":
		return msgs.KeyPageDown()
	case "space":
		return msgs.KeySpace()
	}
	return ""
}

// CurrentState returns what a screen reader without a native current-item
// attribute announces c as in lang, or "" for AccessibilityCurrentNone.
func CurrentState(lang string, c core.AccessibilityCurrent) string {
	msgs := In(lang)
	switch c {
	case core.AccessibilityCurrentTrue:
		return msgs.StateCurrent()
	case core.AccessibilityCurrentPage:
		return msgs.StateCurrentPage()
	case core.AccessibilityCurrentStep:
		return msgs.StateCurrentStep()
	case core.AccessibilityCurrentLocation:
		return msgs.StateCurrentLocation()
	case core.AccessibilityCurrentDate:
		return msgs.StateCurrentDate()
	case core.AccessibilityCurrentTime:
		return msgs.StateCurrentTime()
	default:
		return ""
	}
}

// SetPositionState returns what a screen reader without native set-position
// attributes announces for pos's item index and set size in lang, or "" when
// PosInSet is unset.
func SetPositionState(lang string, pos core.AccessibilityPosition) string {
	if pos.PosInSet <= 0 {
		return ""
	}
	msgs := In(lang)
	if pos.SetSize > 0 {
		return msgs.StatePositionInSet(strconv.Itoa(pos.PosInSet), strconv.Itoa(pos.SetSize))
	}
	return msgs.StatePosition(strconv.Itoa(pos.PosInSet))
}

// PositionStates returns localized spoken row and set position phrases for pos
// in lang. Backends that expose rows natively pass includeRows=false to emit
// only set position.
func PositionStates(lang string, pos core.AccessibilityPosition, includeRows bool) []string {
	msgs := In(lang)
	var parts []string
	if includeRows {
		switch {
		case pos.RowIndex > 0 && pos.RowCount > 0:
			parts = append(parts, msgs.StateRowOfCount(strconv.Itoa(pos.RowIndex), strconv.Itoa(pos.RowCount)))
		case pos.RowIndex > 0:
			parts = append(parts, msgs.StateRow(strconv.Itoa(pos.RowIndex)))
		case pos.RowCount > 0:
			parts = append(parts, msgs.StateRowCount(pos.RowCount))
		}
	}
	if set := SetPositionState(lang, pos); set != "" {
		parts = append(parts, set)
	}
	return parts
}

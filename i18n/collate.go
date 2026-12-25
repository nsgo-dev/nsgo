package i18n

import "github.com/nsgo-dev/nsgo/internal/cldr"

// Collator compares strings as a language sorts them, as Intl's
// Collator and String.prototype.localeCompare do: accents and case after
// the letters, Swedish å ä ö after z, Spanish ñ after n, Turkish ı before
// i, and, when numeric, "file 2" before "file 10". Han sorts by code
// point and Japanese kana by their sounds as code points order them. It
// links no golang.org/x/text: only a small table of canonical
// decompositions, into an app that collates. Its methods are safe for
// concurrent use.
type Collator = cldr.Collator

// CollateOptions are how a Collator compares strings. The zero value
// tells every difference apart, lowercase first, digits one by one, as
// Intl's defaults.
type CollateOptions = cldr.CollateOptions

// Sensitivity is which differences between strings a Collator tells
// apart, as Intl's sensitivity.
type Sensitivity = cldr.Sensitivity

const (
	// SensitivityVariant tells every difference apart: a ≠ á ≠ A.
	SensitivityVariant = cldr.SensitivityVariant
	// SensitivityBase tells only letters apart: a = á = A, a ≠ b.
	SensitivityBase = cldr.SensitivityBase
	// SensitivityAccent tells letters and accents apart: a ≠ á, a = A.
	SensitivityAccent = cldr.SensitivityAccent
	// SensitivityCase tells letters and case apart: a = á, a ≠ A.
	SensitivityCase = cldr.SensitivityCase
)

// CaseFirst is which of two strings told apart only by case sorts first,
// as Intl's caseFirst.
type CaseFirst = cldr.CaseFirst

const (
	// CaseFirstAuto follows the locale's -u-kf- extension, else lowercase first.
	CaseFirstAuto = cldr.CaseFirstAuto
	// CaseFirstUpper sorts uppercase first: A < a.
	CaseFirstUpper = cldr.CaseFirstUpper
	// CaseFirstLower sorts lowercase first: a < A.
	CaseFirstLower = cldr.CaseFirstLower
	// CaseFirstOff sorts lowercase first whatever the locale's -u-kf- says.
	CaseFirstOff = cldr.CaseFirstOff
)

// NewCollator returns a collator of lang ("sv", "de-u-kn-true"), whose
// -u-kn- extension turns on numeric order and -u-kf- chooses the case
// first where o leaves it to the locale: sort with
// slices.SortFunc(names, i18n.NewCollator(lang, o).Compare).
func NewCollator(lang string, o CollateOptions) *Collator { return cldr.NewCollator(lang, o) }

// Compare compares a and b as lang sorts them, as a.localeCompare(b,
// lang) does: -1, 0 or 1.
func Compare(lang, a, b string) int { return cldr.NewCollator(lang, CollateOptions{}).Compare(a, b) }

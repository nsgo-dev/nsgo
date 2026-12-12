### Added

- `Composition.Clauses` reports how the input method styles each part of what it composes (underline, thickness and colors, from TSF display attributes and IMM32's composition attributes on Windows), and `base/terminal` draws its preedit with them, so an input method's dotted line under typed text shows as the input method asks. `Composition` holds a slice now, so compare it with `reflect.DeepEqual` rather than `==`

### Fixed

- Report compositions of TSF input methods in Windows inputs: they compose into the windowless RichEdit's text store without IMM32's messages, so `OnCompositionChange` never fired, views that draw the composition themselves (such as `base/terminal`) showed no inline preedit, and the uncommitted text could be reported as an edit; a field losing the focus now has the TSF input method commit before its blur

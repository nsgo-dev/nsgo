### Fixed

- Format nonpositive Gregorian years as 1-based BC era years in `i18n.FormatDate` and `i18n.FormatDateToParts` instead of year zero or signed padded values like `00-1 BC`, and place minus signs before zero padding on signed extended years (#4299).

### Fixed

- Keep a controlled `Calendar` or open `DatePicker` on its value when `OnChange` rejects a pick. (#5341)
- Fall back to the default 100 years when a calendar's `YearRange` starts at or after its end. (#5341)
- Make a `DatePicker`'s presets one Tab stop whose arrows, Home and End move between them. (#5341)
- Report no change when Delete or Backspace is pressed on an empty `DatePicker`. (#5341)

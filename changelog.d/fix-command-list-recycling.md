### Fixed

- Pool `base.Command` item, header and separator rows via `List.RowType` and recycle stock `ui.Command` rows in place so filtering items with descriptions, icons, shortcuts, groups and leading or trailing content does not trigger list reuse-churn warnings (#4262).

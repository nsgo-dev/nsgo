### Fixed

- Switch `base/terminal` views and mirrors to the default arrow cursor (`core.CursorDefault`) while mouse tracking is enabled and restore the text I-beam (`core.CursorText`) when the last mouse tracking mode is disabled, preserving explicit OSC 22 shapes and hovered-link precedence (#4757 by @oneo-me).

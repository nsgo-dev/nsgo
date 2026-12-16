### Fixed

- Flatten `var<private>` structs containing arrays into separate HLSL `static` variables so FXC compiles dynamic array writes inside loops without failing with `X3511` (#4735 by @oneo-me).

### Fixed

- Emit an unreachable zero-initialized fallback `return` at the end of non-void HLSL functions that do not syntactically end in a `return` statement so FXC does not reject functions ending in non-breaking loops with `X3507` when inlined into a caller's loop (#4736 by @oneo-me).

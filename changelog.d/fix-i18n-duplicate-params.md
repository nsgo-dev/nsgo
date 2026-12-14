### Fixed

- Allocate unique Go parameter identifiers per message in `nsgo i18n` so distinct placeholders that map to the same default Go name (such as `{type}` with `{type_}`, `{0}` with `{arg0}`, or generator-reserved locals alongside their `_`-suffixed spellings) compile cleanly and preserve each value across translations and `Supply` closures (#4284, #4565 by @oneo-me).

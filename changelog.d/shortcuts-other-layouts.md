### Changed

- Breaking: `KeyEvent.Key` is the layout's own letter on Windows and the web too, such as Cyrillic. (#5867 by @oneo-me)

### Fixed

- Match shortcuts by a key's US position on layouts without Latin letters, such as Russian. (#5867 by @oneo-me)
- Name Linux's keys as the active layout types them, the keypad's included. (#5867 by @oneo-me)
- Keep the punctuation of French and Dvorak letter positions apart from letters in web shortcuts. (#5867 by @oneo-me)
- Name the Insert key on Windows and Android. (#5867 by @oneo-me)

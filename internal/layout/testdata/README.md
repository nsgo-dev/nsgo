# Taffy fixtures

`taffy-xml.tar.gz` holds the XML layout fixtures of [Taffy](https://github.com/DioxusLabs/taffy) at tag `v0.15.0` (`tests/xml/`), without the `float` category, which NSH disables. Each fixture is an input tree with expectations derived from Chrome; `fixtures_test.go` runs them all. They are Taffy's, under the MIT license in `LICENSE`.

To rebuild the archive, from a clone of Taffy checked out at `v0.15.0`:

```sh
cd tests && COPYFILE_DISABLE=1 tar --no-mac-metadata --exclude 'xml/float' --exclude 'xml/mod.rs' \
  -czf <nsgo>/core/internal/layout/testdata/taffy-xml.tar.gz xml
```

# Chrome fixtures

`chrome/` holds NSGo's own cases in the same format, several to a file. Each page there lays its cases out and prints them as XML, their expectations being Chrome's `getBoundingClientRect`. After changing a page, open it in Chrome and save its text beside it under the same name:

- `aspect-ratio.html` (Chrome 159): the size an aspect ratio gives an axis from one its min or max clamps, in a container sized by its content.
- `flex-intrinsic-minimum.html` (Chrome 159): flex items whose minimum width or height is a sizing keyword.

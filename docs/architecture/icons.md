# Icons

`core.Icon` draws an SVG as an icon in the text color it inherits, and `icons/lucide` is the bundled Lucide pack. Read this before changing SVG parsing, the icon element or the generated pack.

An icon is a vector element, not an image: `core.SVG` turns a document into canvas operations on native targets, mini programs, HarmonyOS and headless `nsgotest`, and every backend already plays those, so those targets need no per-platform SVG engine and no pixel-density variants. On the web (`js && wasm && !nsgominiprogram && !nsgoharmony`), `ParseSVG` reads only the root `<svg>` element's metadata without linking `encoding/xml` or the Go SVG parser, and `SVG.Draw` / `Drawing.DrawSVG` / `Drawing.DrawSVGIn` emit a browser-rendered `image/svg+xml` blob image (injecting a zero-specificity `:where(:root)` rule for `currentColor` when needed) cached separately from `canvasImages`. SVG files loaded as an `Image` take the image path instead, as in NSH: `internal/platform/imagedecode` plays `core.SVG`'s operations into pixels ([images](images.md)).

## SVG documents

`ParseSVG` reads static drawings, icons, logos and illustrations:

| Read | Not read |
| --- | --- |
| `path`, `rect`, `circle`, `ellipse`, `line`, `polyline`, `polygon`, `text` and `tspan` inside `svg`, `g`, `a`, `switch` and `use` (of shapes, groups, text and symbols), root `preserveAspectRatio`, and markers from `marker-start`, `marker-mid`, `marker-end` and, in `style` attributes and style sheets, the `marker` shorthand | A `marker` attribute, which is not a presentation attribute; images, patterns, masks, filters, animations, nested viewports' `viewBox`es |
| `fill`, `stroke`, `stroke-width`, `stroke-linecap`, `stroke-linejoin`, `stroke-dasharray`, `stroke-dashoffset`, `fill-rule`, `clip-rule`, `fill-opacity`, `stroke-opacity`, `color`, `visibility`, `font`, `font-family`, `font-size`, `font-weight`, `font-style`, `font-variant`, `text-anchor`, `dominant-baseline`, `alignment-baseline`, `xml:space`, `white-space`, inherited through groups; `opacity`, `display="none"`, `transform` | `stroke-miterlimit`, `paint-order`, blend modes |
| `none`, `currentColor`, hex, `rgb()`, `rgba()`, `hsl()`, `hsla()`, CSS names, `transparent`; `url(#id)` with a fallback | `var()`, `currentColor` in a gradient stop (black) |
| Linear and radial gradients with `href` inheritance, both units, `gradientTransform` and spread methods; clip paths in user space units | Clip paths in `objectBoundingBox` units; a focal point outside its circle moves onto it, as in SVG 1.1 |
| Presentation attributes, the `style` attribute, and style sheets' type, class and id selectors, a style declaration overriding a presentation attribute, more specific rules overriding less specific ones and the `style` attribute overriding both | Other selectors, at-rules, `!important` |

Parsing reads the document into a tree first, so references may point forward, then records `DrawOp`s in the `viewBox` with the color zero standing for `currentColor`, and `<text>`/`<tspan>` spans in painter's order. `SVG.Draw`, `Drawing.DrawSVG` and `Drawing.DrawSVGIn` substitute `currentColor`, fit the document into the target rectangle by its `preserveAspectRatio` (uniformly centered by default, clipping for `slice`), lay out any `<text>`/`<tspan>` spans against the drawing's platform `TextEngine` into native `DrawFillText` and `DrawStrokeText` operations, and leave the result as an immutable `Drawing` the platform replays. `Icon` and `SVGView` pass the tree's text engine and redraw on `FontsChanged` when their SVG contains text; `imagedecode`'s pure-Go rasterizer plays vector paths without text.

- Transforms are baked into the coordinates: rects, rounded rects and circles stay what they are under translations and scales that keep them aligned, and become curves otherwise; stroke widths scale by the square root of the transform's determinant.
- Opacities multiply into each paint's alpha, so overlapping shapes in a translucent group show through each other. `currentColor` keeps the color zero and fades with `DrawAlpha` in a saved state.
- A gradient paint records `DrawFillGradient` or `DrawStrokeGradient` with a `core.Gradient` already in the shape's coordinates, after its mean color as a plain fill or stroke color. Players that do not paint gradients use that color; Android's runtime paints them, as the image rasterizer does.
- A clip path records `DrawClip` in a saved state, its shapes merged into one path; several shapes clip by the nonzero rule.
- Path data supports every SVG 1.1 command; elliptical arcs become cubic curves of at most a quarter turn each.
- Markers draw on paths, lines, polylines and polygons: the start marker at the first vertex, the end marker at the last and the mid marker at every other, inner subpaths' ends and closing segments' ends included, an arc being one segment. They read `orient` (`auto`, `auto-start-reverse` and angles, 0 when absent), `markerUnits`, `markerWidth`, `markerHeight`, `refX`, `refY`, `viewBox` with `preserveAspectRatio`, and `overflow`, clipping to their box unless it is visible. Their content inherits from the marker's ancestors, takes the marked shape's opacity, and paints `context-fill` and `context-stroke` as the shape's fill and stroke.
- A rounded `rect` takes elliptical corner radii; only equal radii become one `DrawRoundRect`.
- Unknown elements are skipped, an unread paint keeps the inherited one, and a reference to no gradient paints its fallback, or nothing.
- Nesting deeper than 256 elements fails, and so does a document whose `use` elements and markers draw over 262,144 (2^18) elements or that records over two million operations; neither a `use` nor a marker draws an element it is inside of.

## Generating assets

`image/svg.Rasterize` takes bytes and exact pixel dimensions, so a [Go generator](../public/en/building/configuration.md#generating-an-icon-from-svg) needs neither `core` nor a platform backend. It shares `internal/platform/svgdecode`'s pure-Go player, size limits and work budget with `core.RasterizeSVG`. Unlike that function, which accepts an already parsed drawing, the generator can report unsupported features before parsing drops them. `driver.DrawSVGAsset` checks the XML, the CSS rules and the indexed tree with styles applied, then records the same vector operations on every target. The asset path rejects text and dashed strokes because the player cannot paint them; `core.ParseSVG` and images still read documents permissively.

## Icon element

`core.Icon` mounts as a `KindCanvas` view, so no backend knows about icons. It takes the text color of its ancestors and, without a style size, is as high as the inherited font size, as wide as the SVG's aspect ratio makes it. `Measure` sizes it like an image, and `SVG.Draw` fits it into the result.

- Each commit's style resolution writes the inherited color into the icon's signal; a changed color redraws without a relayout.
- `SVGFunc` re-reads a document from a signal, as `Image.SourceFunc` does, so a list's cell follows its row without being rebuilt. A document whose intrinsic size changes marks the icon for layout.
- `SVGView` is the same element sized by the document's `width` and `height`, else its `viewBox`, for an SVG drawn as authored, as NSH's `svg()`.
- `Label` gives the icon the image role and a name for assistive technology; without it the icon is a decoration that technology skips.

## SF Symbols

`Icon.Symbol` (or `SymbolFunc`) shows an SF Symbol natively where the platform implements `driver.Symbols`: macOS's, iOS's (iPadOS and tvOS included) and watchOS's surfaces. Elsewhere, on the web, nothing changes: the icon draws its SVG, and the Apple code is never linked. SF Symbols' license allows them only in apps for Apple platforms, so the fallback is other artwork, never an exported symbol.

- The icon mounts as a `KindNative` view of `driver.SymbolComponent`, which macOS and iOS register themselves, as `SystemSwitch`'s, and watchOS shows in its host. Its one prop, `"symbol"`, is a `driver.SymbolConfig` the core resolves: the name, mode, colors (the inherited text color when the app gives none), point size (the inherited font size), weight (the font's when 0), scale, variable value and indefinite effect. `Ref.PlaySymbolEffect` sends the `"play"` command. In a `Span`'s attachment it shows natively on the line's baseline.
- Before mounting, the core asks `MeasureSymbol` whether the system has the name, keeping the answer per runtime; a missing name mounts the SVG instead, and `SymbolFunc` switches between the two through a `Show`, so `SVGFunc` runs only when the SVG shows.
- `MeasureSymbol` runs on the engine goroutine: symbol images are immutable, so `apple.SymbolKit` (with watchOS's `UIImage`, which SwiftUI's symbols match) makes them in an autorelease pool off the main thread and caches the metrics by name, size, weight and scale. The configured image's size is the icon's natural size, measured as an image's, and its baseline (AppKit's alignment rectangle's bottom, UIKit's `baselineOffsetFromBottom`) gives a text attachment's descent, scaled as the image fits the box.
- `apple.SymbolView` serves both kits: an `NSImageView` that passes the pointer to its container, or a `UIImageView`, fitting the image (`NSImageScaleProportionallyUpOrDown`, `UIViewContentModeScaleAspectFit`). It sets the symbol configuration (point size, weight, scale, and hierarchical, palette or multicolor colors) and the tint, swaps the image with `setSymbolImage:withContentTransition:` (the magic replace transition where the system has it on a new name, the automatic one on a new value) once on screen, and adds Symbols framework effects with `addSymbolEffect:options:animated:`, repeating bounce and wiggle. Effects need macOS 14 and iOS 17, breathe, rotate and wiggle macOS 15 and iOS 18; older systems show the symbol still.
- watchOS has no public UIKit views, so the watch backend sends the config with the measured image size to the SwiftUI host as `opSymbol`, and `"play"` as `opPlaySymbol`. Its node shows `Image(systemName:variableValue:)` with the font's size and weight, `imageScale`, `symbolRenderingMode` and the colors as `foregroundStyle`, sized at the measured image and scaled to fit the box. A new name or value changes inside `withAnimation`, so the content transition plays, magic replace on a new name and automatic on a new value, as `apple.SymbolView`'s; the indefinite effect is a `symbolEffect(_:isActive:)` and each one-shot effect a `symbolEffect(_:value:)` on a count of its plays. The watchOS 26 floor has every effect.
- An icon's `svg` selector matches a native symbol, so `[&_svg]:size-4` sizes both forms.

## Native tab icons

`mobile.TabBarItem.SVG` records a 24-point drawing through `SVG.Draw`, using white for currentColor, on both iOS and Android. On iOS, `UITabBar` tries `Icon` as an SF Symbol first (`UIImage.systemImageNamed:`) and otherwise rasterizes the drawing with CoreGraphics at the display's scale (`apple.RasterizeDrawing`) into a template `UIImage` (`UIImageRenderingModeAlwaysTemplate`), so UIKit tints selected and idle items like SF Symbols. On Android, the prop mapper encodes the existing canvas wire operations and `TabBar.java` replays them with `CanvasNode` into a bitmap at screen density, supplying a `BitmapDrawable` wherever `Icon` names no drawable. A platform icon that `Icon` names always takes precedence on its platform, while the SVG shows for any other name (such as a cross-platform icon or the other platform's name). `ItemsFunc` and `ShellTab.Icon` keep dynamic SVGs reactive, and title and icon color updates preserve existing tab items when their icon sources are unchanged. `TabBarItem.IconColor` keeps one tab's icon in its own color, selected or not: the core resolves it to a concrete color, iOS draws the same symbol or raster in it as an original image (`imageWithTintColor:renderingMode:`), which neither `UITabBar` nor the vertical bar tints, and Android's `ImageView` tint and HarmonyOS's canvas take it in place of the bar's color. This extends NSH's resource-name-only API because standalone NSGo apps cannot bundle Android drawable resources and cross-platform apps can share one SVG icon set on both mobile platforms. `TabShell` on other targets keeps its drawn SVG icons.

## Lucide pack

`icons/lucide` has one accessor per icon of a pinned Lucide release. `upstream.json` records the repository, the full commit and a digest of the license and icons. Each accessor parses its document on first use and returns the same `*core.SVG` afterwards; a zero-value cache keeps unused icons out of package initializers, so a binary carries only the icons it uses.

There is no runtime registry. The exhaustive catalog lives in `icons_gen_test.go`, so the package carries only what an app imports.

Regenerate from the repository root with a clean Lucide checkout at the commit:

```sh
git -C /path/to/lucide checkout <40-character-commit>
go run ./tools/lucidegen -upstream /path/to/lucide -commit <40-character-commit>
```

- The generator requires a clean checkout at exactly that commit, parses every icon with `core.ParseSVG` and rejects any icon that is not 24 by 24.
- It writes `icons/lucide/icons_gen.go`, `icons_gen_test.go`, `LICENSE` and `upstream.json`.
- It reports accessors added and removed. Review removals and renames before accepting an update, since they change the public API.
- `-check` verifies the files without writing them.
- Names are upstream kebab-case in PascalCase; upstream aliases and lab icons are excluded.

The pack keeps Lucide's ISC license and Feather's MIT notice in `icons/lucide/LICENSE`; `NOTICE` records the attribution. Never edit the generated SVG strings: fidelity to upstream is the point.

## Verification

`go tool nsgo test -run SVG ./internal/driver` covers the parser, the path grammar and fitting; `go tool nsgo test ./internal/platform/imagedecode` checks rasterized SVG pixels, decoded frames and the bounds. `go tool nsgo test ./image/svg` checks generated icon pixels at packaging sizes, PNG encoding and asset errors. `go tool nsgo test ./icons/lucide` parses every icon, checks its size and that accessors share their document. `go tool nsgo test -run Symbol ./core` checks a symbol's config, layout and fallback against a fake platform; `-target macos ./internal/platform/macos` and `-target ios_simulator` (or `tvos_simulator`) `./internal/platform/ios` measure real symbols and drive their image views, and `-target watchos_simulator ./internal/platform/watchos` measures them and shows them in the host, whose ops `go tool nsgo test -run TestWatch ./internal/platform/watchos ./cmd/nsgo` check headless. The same targets on `-run TestSymbolInline ./examples/gallery` place a native symbol in a line of text below its baseline, and `-run TestWatchIconPage` shows the watch gallery's Icon page.

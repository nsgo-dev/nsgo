### Fixed

- Stop `nsgotest.Render` crashing or drawing the wrong color when one image is drawn in several tints on macOS, release the tints and atlas tiles a render caches, and keep a few tints per image so a sprite drawn in alternating colors no longer re-tints its bitmap at every draw (#2807 by @houko).

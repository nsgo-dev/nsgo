# Roadmap

This file is being retired ([#5065](https://github.com/nsgo-dev/nsgo/issues/5065)): its rows move into GitHub issues one at a time, and it goes once empty. Add nothing here; open an issue labelled with its platform or area instead.

This plan lists what NSGo may still take from NSH's 0.10.0 release (tag `v0.10.0`, `138a434c`, 2026-12-16), 854 pull requests past 0.9.0, in the order to build it, each with tests of NSGo's own. Each item names its NSH reference and the result that finishes it. What exists is in [ARCHITECTURE.md](../ARCHITECTURE.md), and what NSGo leaves out on purpose in [NSGo and NSH](architecture/nsh.md#what-nsgo-leaves-out). Design questions that block an item are in [Open questions](../ARCHITECTURE.md#open-questions).

Platform and feature priority follows [Support tiers](architecture/support-tiers.md) and [`support-tiers.yaml`](../support-tiers.yaml): core stable releases block only on **Tier 1** targets and capabilities (`macos`, `ios`, `android`, `windows`, `linux`, `web`, core engine, `base`/`ui`, and `nsgo` toolchain), while **Tier 2** hardware/credential items and **Experimental** targets (`tui`, `miniprogram`, `minigame`, `harmonyos`) and features (`gpu`, `nativeext`, `keyboard`, `screencapture`, `camera`, `automation`, `miniprogram`) remain non-blocking and follow the module-extraction guidelines where practical.

References are files in `nsh/docs/dev/` unless they give a path from `nsh/`, NSH's checkout beside the repository, with the section to read in brackets, or NSH's pull requests (#931) where no page describes the work. [Reading NSH's releases](architecture/nsh.md#reading-nshs-releases) says how to turn NSH's next release into issues.

## From 0.9.0 to 0.10.0

Each of NSH's pull requests was compared with NSGo's `main` at `c67303ec0` (2026-12-17), and each gap was checked again in NSGo's code; what NSGo already has is left out, and fixes to features NSGo lacks sit in the feature's row.

| Item | NSH reference | Done when |
| --- | --- | --- |
| Linux | #5614, #6009, #6015, #5962, #5135, #5781, #5961, #5982, #5790, #5551, #5508, #5458, #5143, `linux.md` | View widgets are made ahead while idle, menu shortcuts and F11 run in the app's own windows, menu shortcuts write as `Ctrl+Shift+D` rather than `Shift+Ctrl+D`, a press in an `Input`'s padding or border focuses it, glyphs land on whole device pixels, a multi-font paragraph keeps its shaping across width changes, a shifted key without a level-0 base falls back to US shifted punctuation, a popup's shadow stays out of where the compositor places it, sounds play on their own thread, a hidden window reports its hidden state, the maximized flag Hyprland sets is ignored, an animated image sizes for the frame its move ends at, and the engine starts before the color scheme setting reloads the theme; widgets are built fresh per view, glyphs stay fractional and multi-font paragraphs reshape on a width change now |

// The system's menu for ItemPopupMenu: ArkUI's own Menu, bound to an anchor that covers the frame it opens from. It needs nothing of the page, so the SDK's Previewer can show it alone (docs/architecture/harmonyos.md).

import { SymbolGlyphModifier } from '@kit.ArkUI';
import { common } from '@kit.AbilityKit';
import { image } from '@kit.ImageKit';
import { i18n } from '@kit.LocalizationKit';
import { util } from '@kit.ArkTS';

// MenuEntrySpec is one item as marshalPopupMenu writes it: its label, optional subtitle, icon data URI or asset path, template tint flag, formatted shortcut, the ID that reports it chosen, whether it is disabled, checkable and checked, and a submenu's sections.
export interface MenuEntrySpec {
  l: string;
  sub?: string;
  ic?: string;
  t?: boolean;
  sc?: string;
  i?: number;
  d?: boolean;
  c?: boolean;
  k?: boolean;
  s?: MenuEntrySpec[][];
}

// PopupMenuSpec is a menu as marshalPopupMenu writes it: its ID, the frame it opens from in the page's points, whether the app lays out right to left, and its items split at their separators.
export interface PopupMenuSpec {
  id: number;
  x: number;
  y: number;
  w: number;
  h: number;
  rtl?: boolean;
  s: MenuEntrySpec[][];
}

// assetImageSubtype sniffs common raster formats so an asset: icon can be
// passed directly as a data URI to MenuItem.startIcon; returns '' for SVG or
// unknown bytes, which fall back to ImageSource decoding into a PixelMap.
function assetImageSubtype(bytes: Uint8Array): string {
  if (bytes.length >= 4 && bytes[0] === 0x89 && bytes[1] === 0x50 && bytes[2] === 0x4e && bytes[3] === 0x47) {
    return 'png';
  }
  if (bytes.length >= 3 && bytes[0] === 0xff && bytes[1] === 0xd8 && bytes[2] === 0xff) {
    return 'jpeg';
  }
  if (bytes.length >= 4 && bytes[0] === 0x47 && bytes[1] === 0x49 && bytes[2] === 0x46 && bytes[3] === 0x38) {
    return 'gif';
  }
  if (bytes.length >= 12 &&
    bytes[0] === 0x52 && bytes[1] === 0x49 && bytes[2] === 0x46 && bytes[3] === 0x46 &&
    bytes[8] === 0x57 && bytes[9] === 0x45 && bytes[10] === 0x42 && bytes[11] === 0x50) {
    return 'webp';
  }
  if (bytes.length >= 2 && bytes[0] === 0x42 && bytes[1] === 0x4d) {
    return 'bmp';
  }
  return '';
}

// PopupMenuView shows the menu json describes, one at a time, and hides it for an empty one. It reports the item chosen, then the menu closed, the ones another took the place of included unless it came before they showed.
@Component
export struct PopupMenuView {
  @Prop @Watch('changed') json: string = '';
  chosen: (id: number) => void = () => {};
  closed: (id: number) => void = () => {};
  @State private spec: PopupMenuSpec = { id: 0, x: 0, y: 0, w: 0, h: 0, s: [] };
  @State private shown: boolean = false;
  // showing is the json spec came from, and up says its menu is on the screen: ArkUI reports nothing gone when one is hidden before.
  private showing: string = '';
  private up: boolean = false;
  // opens marks an item that holds a submenu, which ArkUI draws as any other.
  private opens: SymbolGlyphModifier = new SymbolGlyphModifier($r('sys.symbol.chevron_right')).fontColor([$r('sys.color.icon_tertiary')]);
  // assetDataURIs caches rawfile raster assets as data URIs for MenuItem.startIcon, and pixelIcons holds decoded PixelMaps for template or SVG assets.
  private assetDataURIs: Map<string, string> = new Map();
  private pixelIcons: Map<string, image.PixelMap> = new Map();

  aboutToDisappear(): void {
    this.releaseIcons();
  }

  private releaseIcons(): void {
    this.pixelIcons.forEach((pm: image.PixelMap) => {
      try {
        pm.release();
      } catch (_e) {
      }
    });
    this.pixelIcons.clear();
    this.assetDataURIs.clear();
  }

  private prepareIcons(sections: MenuEntrySpec[][]): void {
    for (let i = 0; i < sections.length; i++) {
      const section = sections[i];
      for (let j = 0; j < section.length; j++) {
        const e = section[j];
        if (e.ic !== undefined && e.ic.startsWith('asset:')) {
          this.loadAssetIcon(e.ic, e.t === true);
        }
        if (e.s !== undefined) {
          this.prepareIcons(e.s);
        }
      }
    }
  }

  private loadAssetIcon(uri: string, template: boolean): void {
    if (this.assetDataURIs.has(uri) && (!template || this.pixelIcons.has(uri))) {
      return;
    }
    const rel = uri.substring('asset:'.length).replace(/^\/+/, '');
    if (rel === '') {
      return;
    }
    try {
      const ctx = getContext(this) as common.UIAbilityContext;
      const bytes = ctx.resourceManager.getRawFileContentSync('web/resources/' + rel);
      const subtype = assetImageSubtype(bytes);
      if (subtype !== '' && !this.assetDataURIs.has(uri)) {
        const encoded = new util.Base64Helper().encodeToStringSync(bytes);
        this.assetDataURIs.set(uri, 'data:image/' + subtype + ';base64,' + encoded);
      }
      if ((template || subtype === '') && !this.pixelIcons.has(uri)) {
        const buf = bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength) as ArrayBuffer;
        const src = image.createImageSource(buf);
        try {
          const pm = src.createPixelMapSync();
          this.pixelIcons.set(uri, pm);
        } finally {
          src.release();
        }
      }
    } catch (_e) {
    }
  }

  private startIconOf(e: MenuEntrySpec): string | undefined {
    if (e.ic === undefined || e.ic === '') {
      return undefined;
    }
    if (e.ic.startsWith('asset:')) {
      return this.assetDataURIs.get(e.ic);
    }
    return e.ic;
  }

  private pixelIconOf(e: MenuEntrySpec): image.PixelMap | undefined {
    if (e.ic === undefined || e.ic === '') {
      return undefined;
    }
    return this.pixelIcons.get(e.ic);
  }

  private hasCustomRow(e: MenuEntrySpec): boolean {
    return (e.sub !== undefined && e.sub !== '') || this.pixelIconOf(e) !== undefined;
  }

  private menuItemOptions(e: MenuEntrySpec): MenuItemOptions {
    const opts: MenuItemOptions = { content: e.l };
    const icon = this.startIconOf(e);
    if (icon !== undefined) {
      opts.startIcon = icon;
    }
    if (e.sc !== undefined && e.sc !== '') {
      opts.labelInfo = e.sc;
    }
    return opts;
  }

  // changed hides the menu that shows, whose going shows the next: an anchor has one menu at a time.
  changed(): void {
    if (this.spec.id === 0) {
      this.show();
    } else if (this.up) {
      this.shown = false;
    }
  }

  private show(): void {
    this.showing = this.json;
    this.releaseIcons();
    if (this.json === '') {
      return;
    }
    this.spec = JSON.parse(this.json) as PopupMenuSpec;
    this.prepareIcons(this.spec.s);
    // The anchor is laid out in its new place before the menu measures where to open from it.
    setTimeout(() => { this.shown = true; }, 0);
  }

  private appeared(): void {
    this.up = true;
    if (this.json !== this.showing) {
      this.shown = false;
    }
  }

  private gone(): void {
    const id = this.spec.id;
    this.up = false;
    this.shown = false;
    this.spec.id = 0;
    this.releaseIcons();
    this.closed(id);
    if (this.json !== this.showing) {
      this.show();
    }
  }

  // customItem draws an action item with a subtitle (which MenuItemOptions has no slot for) or a decoded PixelMap asset icon while matching ArkUI's menu row styling and light/dark system colors.
  @Builder
  customItem(e: MenuEntrySpec) {
    Row({ space: 12 }) {
      if (this.pixelIconOf(e) !== undefined) {
        if (e.t === true) {
          Image(this.pixelIconOf(e))
            .width(24)
            .height(24)
            .objectFit(ImageFit.Contain)
            .renderMode(ImageRenderMode.Template)
            .fillColor($r('sys.color.icon_primary'))
        } else {
          Image(this.pixelIconOf(e))
            .width(24)
            .height(24)
            .objectFit(ImageFit.Contain)
        }
      } else if (this.startIconOf(e) !== undefined) {
        if (e.t === true) {
          Image(this.startIconOf(e))
            .width(24)
            .height(24)
            .objectFit(ImageFit.Contain)
            .renderMode(ImageRenderMode.Template)
            .fillColor($r('sys.color.icon_primary'))
        } else {
          Image(this.startIconOf(e))
            .width(24)
            .height(24)
            .objectFit(ImageFit.Contain)
        }
      }
      Column({ space: 2 }) {
        Text(e.l)
          .fontSize(16)
          .fontWeight(FontWeight.Medium)
          .fontColor($r('sys.color.font_primary'))
          .maxLines(1)
          .textOverflow({ overflow: TextOverflow.Ellipsis })
        if (e.sub !== undefined && e.sub !== '') {
          Text(e.sub)
            .fontSize(12)
            .fontColor($r('sys.color.font_secondary'))
            .maxLines(2)
            .textOverflow({ overflow: TextOverflow.Ellipsis })
        }
      }
      .alignItems(HorizontalAlign.Start)
      .layoutWeight(1)
      if (e.sc !== undefined && e.sc !== '') {
        Text(e.sc)
          .fontSize(14)
          .fontColor($r('sys.color.font_secondary'))
          .maxLines(1)
      }
      if (e.c === true && e.k === true) {
        SymbolGlyph($r('sys.symbol.checkmark'))
          .fontSize(20)
          .fontColor([$r('sys.color.icon_primary')])
      }
    }
    .width('100%')
    .constraintSize({ minHeight: 48 })
    .padding({ left: 12, right: 12, top: 8, bottom: 8 })
    .alignItems(VerticalAlign.Center)
  }

  // items draws sections as groups, which ArkUI divides. Choosing an item closes the whole menu; one that holds a submenu opens it, through this same builder: a global one would have no this to build a submenu in.
  @Builder
  items(sections: MenuEntrySpec[][]) {
    Menu() {
      ForEach(sections, (section: MenuEntrySpec[]) => {
        MenuItemGroup() {
          ForEach(section, (e: MenuEntrySpec) => {
            if (e.s !== undefined) {
              if (this.startIconOf(e) !== undefined) {
                MenuItem({
                  startIcon: this.startIconOf(e),
                  content: e.l,
                  symbolEndIcon: this.opens,
                  builder: () => { this.items(e.s ?? []) }
                })
                  .enabled(e.d !== true)
              } else {
                MenuItem({
                  content: e.l,
                  symbolEndIcon: this.opens,
                  builder: () => { this.items(e.s ?? []) }
                })
                  .enabled(e.d !== true)
              }
            } else if (this.hasCustomRow(e)) {
              MenuItem(() => { this.customItem(e) })
                .enabled(e.d !== true && e.i !== undefined)
                .onClick(() => { this.chosen(e.i ?? 0); })
            } else {
              MenuItem(this.menuItemOptions(e))
                .enabled(e.d !== true && e.i !== undefined)
                .selectIcon(e.c === true)
                .selected(e.k === true)
                .onClick(() => { this.chosen(e.i ?? 0); })
            }
          })
        }
      })
    }
  }

  build() {
    Row()
      .width(Math.max(this.spec.w, 1))
      .height(Math.max(this.spec.h, 1))
      .position({ x: this.spec.x, y: this.spec.y })
      .hitTestBehavior(HitTestMode.None)
      .accessibilityLevel('no')
      .bindMenu(this.shown, this.items(this.spec.s), {
        // From the app's leading edge: ArkUI mirrors the placement, as it does the items, where the system reads right to left.
        placement: (this.spec.rtl === true) === i18n.isRTL(i18n.System.getSystemLocale()) ? Placement.BottomLeft : Placement.BottomRight,
        onAppear: () => { this.appeared(); },
        onDisappear: () => { this.gone(); }
      })
  }
}

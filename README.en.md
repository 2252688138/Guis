# GUIS

A pure-Go, **zero-cgo** declarative GUI toolkit that draws its whole interface with OpenGL — no WebView needed for the UI itself (an optional embedded WebView2 component is available). The visual language follows modern web UI: dark surfaces, rounded corners, gradients, shadows, flex layout, and a fully customizable style DSL.

```
┌──────────────────────────────────────────────┐
│  cmd/gallery                sample apps      │
├──────────────────────────────────────────────┤
│  ui                         declarative tree │
│                             style / layout   │
│                             events / paint   │
├──────────────────────────────────────────────┤
│  internal/gpu               OpenGL 3.3 batch  │
│  internal/text              opentype glyphs  │
│  internal/geom              geometry types   │
│  internal/win32             Win32/WGL bindings│
└──────────────────────────────────────────────┘
```

## Screenshots

Real running screenshots (1180×760, dark theme). Image files live in [`ui/assets/`](ui/assets).

<table>
  <tr>
    <td width="50%" valign="top"><img src="ui/assets/登录页.png" alt="Login"><br><sub><b>Login</b> · validation / focus states / remember me</sub></td>
    <td width="50%" valign="top"><img src="ui/assets/仪表盘.png" alt="Dashboard"><br><sub><b>Dashboard</b> · KPI cards / progress / activity list</sub></td>
  </tr>
  <tr>
    <td width="50%" valign="top"><img src="ui/assets/表格.png" alt="Data table"><br><sub><b>Data table</b> · zebra rows / status tags / inline progress / row click</sub></td>
    <td width="50%" valign="top"><img src="ui/assets/表单.png" alt="Form and dialogs"><br><sub><b>Form &amp; dialogs</b> · select / textarea / number / date / 4 dialog kinds / drawer</sub></td>
  </tr>
  <tr>
    <td width="50%" valign="top"><img src="ui/assets/图表组件.png" alt="Charts"><br><sub><b>Charts</b> · line / area / bar / pie / donut / radar / scatter</sub></td>
    <td width="50%" valign="top"><img src="ui/assets/markdown渲染.png" alt="Markdown"><br><sub><b>Markdown</b> · syntax highlight / tables / math / Mermaid</sub></td>
  </tr>
  <tr>
    <td width="50%" valign="top"><img src="ui/assets/webview组件.png" alt="Embedded browser"><br><sub><b>Embedded browser</b> · system WebView2 page + self-drawn toolbar</sub></td>
    <td width="50%" valign="top"><img src="ui/assets/视频播放器.png" alt="Video player"><br><sub><b>Video player</b> · mp4/mkv/mov/avi/webm/flv/ts/m3u8 + custom controls</sub></td>
  </tr>
  <tr>
    <td width="50%" valign="top"><img src="ui/assets/音乐播放器.png" alt="Music player"><br><sub><b>Music player</b> · cover art / spectrum / seek / playlist</sub></td>
    <td width="50%" valign="top"><img src="ui/assets/系统操作.png" alt="System features"><br><sub><b>System features</b> · images / drag-drop / backdrop blur / emoji / IME</sub></td>
  </tr>
  <tr>
    <td width="50%" valign="top"><img src="ui/assets/伪终端组件.png" alt="Pseudo terminal"><br><sub><b>Pseudo terminal</b> · real shell over ConPTY / ptmx / ANSI colors / selection copy / resize</sub></td>
    <td width="50%" valign="top"><img src="ui/assets/编辑器组件.png" alt="Code editor"><br><sub><b>Code editor</b> · syntax highlight / line numbers / find &amp; replace / hover / LSP</sub></td>
  </tr>
  <tr>
    <td colspan="2" width="100%" valign="top"><img src="ui/assets/图标渲染.png" alt="Icon rendering"><br><sub><b>Icon rendering</b> · built-in vector icon set (24×24 SVG paths) / resolution independent / programmatic color and stroke</sub></td>
  </tr>
  <tr>
    <td width="50%" valign="top"><img src="ui/assets/浅色主题.png" alt="Light theme"><br><sub><b>Light theme</b> · one call to <code>ui.UseTheme(ui.ThemeLight)</code> re-skins widgets and charts</sub></td>
    <td width="50%" valign="top"><i>Everything above is drawn by OpenGL — no HTML, no CSS, no WebView involved in the main rendering path.<br>Run <code>go run ./cmd/gallery</code> to click through every page.</i></td>
  </tr>
</table>

## What's new

Recent work covers list / content pages, the CPU widget library's **terminal and code editor**, plus a batch of scrolling and editing polish:

| Area | Added / fixed |
|---|---|
| CPU widget library | `ui/softui` gained a CPU **terminal** (`Terminal`) and **code editor** (`CodeEditor`): scrollback, line selection, color slots, blinking caret, IME composition preview, ↑↓ history; gutter + current line + syntax colors + minimap + draggable scrollbar + keyboard editing. Colors match the GPU `ui.DarkCodeTheme` and the xterm theme. `Ctx.OnInput` now queues characters as key events when the focused control is not a text box, so self-drawn widgets receive typed text |
| Scrolling | The CPU-only gallery (`cmd/galleryCPU`) scrolls by writing a target offset and easing towards it every frame: the frame cap is raised to 60fps while scrolling and `OnInvalidate` returns only the content rect (title bar / sidebar / status bar skip raster and upload). The right scrollbar highlights on hover, drags its thumb, and pages on track clicks |
| Fixed | The code editor crashed with `slice bounds out of range` after Enter/Backspace changed the current line length while the caret prefix was still sliced with the old length; the line and caret are now re-read after every key, with a regression test in `ui/softui/panel_test.go` (keys / wheel / scrollback) |
| Version / docs | Version bumped to **v1.2.0**; screenshots now include **pseudo terminal**, **code editor** and **icon rendering** (real 1180×760 captures) |
| List widgets | `FileTree` (indent levels, expand/collapse, selected row; expand state is remembered per `Key` and collapsed subtrees are not built), `MediaCard` (cover / badge / score / title / tags / action button), `ListRows` (icon or avatar, checkbox, dividers, selected row), `PostCard` (community post with likes / comments / shares), `Pager` (ellipsis folding + locked pages) |
| Gallery | The “Lists & Tables” page now uses **in-page underlined tabs**: List (tree / cards / rows / posts / pager) and Table (data table / chat / virtual list / drag-reorder / empty states) |
| Switches | `SwitchEx` with style presets (default / sparkle / labeled / gradient / sizes / disabled) and builders for custom icons, labels and widths |
| Color picker | Hue strip laid out in a row, HEX field width fixed, SVG panel gradient restored; the eyedropper now samples in screen coordinates |
| Gradients | `BgAngle` bakes per-corner colors into vertex colors, so any CSS angle works instead of collapsing to a solid fill |
| Drag | `ReorderList` registers `OnDrag` — the app only creates a drag key when `OnDrag != nil`, so an `OnDragEnd`-only node never sees the release |
| Scrolling | The first wheel event now creates the offset entry, fixing “scrollbar shows but the wheel does nothing until you drag it” |
| Layout | Percentage sizes only resolve when the parent axis is definite; use `Grow(1)` to fill — `Hp(100)` resolves to 0 on an unbounded main axis (the WebView2 blank-page root cause) |
| Windows | The gallery now allows **multiple instances**: every launch gets its own window and page state (`ui.SingleInstance` is still available as a library feature) |
| Rendering | Glyph runs are cached per string (`text.Font.GlyphsFor`), so text drawing no longer locks and hashes once per character — 300 Chinese lines went from 362µs to 10µs; shape/text vertices are written in one grow-and-fill step; GL program / VAO / texture / viewport uniforms are cached, so batch switches stop issuing redundant driver calls; `paintText` no longer allocates a closure per text node per frame |
| Memory | Idle trimming now shrinks the vertex scratch buffers back to their initial capacity (after a 100k-row table they grow to ~7MB); the image size cache is capped at 4096 entries; the glyph-run cache is capped by both entry count and total glyph count |
| Widget cache | New `Style.CacheOn()` / `ui.CachedLayer(key, bg, child)`: a subtree whose content is stable is snapshotted into a texture after its first paint, then re-blitted as a single image — no vertex building, no glyph lookups. Opt in per heavy panel (long document blocks, info cards); it silently falls back to normal painting when the node has a border / shadow / interactive child / animation / image, and `GUIS_FPS=1` reports `layer=hits/misses` |
| Tables | `ui.TableV` gained multi-select with row states, column filters, column show/hide, frozen columns, cell editing, CSV / TSV export and `TablePager` pagination; new full example `cmd/tabledemo` plus `docs/api/40-list-table.md`; version bumped to **v1.3.3** |

## Why it looks like the web without a browser

| Web feature | Implementation |
|---|---|
| CSS rounded corners / borders | SDF (signed distance field) in the fragment shader, analytically anti-aliased, any radius |
| Linear gradients | Two-color vertex interpolation (`BgGrad`) |
| `box-shadow` | SDF expansion + distance falloff approximating a Gaussian, one draw call |
| Flex layout | Two-pass measure / arrange constraint solver |
| CSS stylesheet | Go chained DSL — type safe, no parsing cost |
| DOM events | Hit testing + bubble to nearest interactive ancestor |
| Text layout | `x/image/font/opentype` coverage rasterization → GPU grayscale atlas (same approach as gio, crisp CJK) |
| HiDPI | Per-monitor DPI v2, everything laid out in logical pixels |

## Install

```bash
# As a dependency (the module root package exposes version / repo metadata)
go get github.com/2252688138/Guis@latest

# Just want to see it running: install the demos
go install github.com/2252688138/Guis/cmd/uidemo@latest    # component demo
go install github.com/2252688138/Guis/cmd/gallery@latest   # full showcase (components + cases + settings)
```

Your go.mod will contain:

```
require github.com/2252688138/Guis v1.3.3
```

Requires **Go ≥ 1.26**. Pure Go, no cgo: it talks to system libraries directly
(Windows: GDI + OpenGL; Linux: X11/GL; macOS: Cocoa/Metal; Web: WebGL).


## Quick start

```go
package main

import "github.com/2252688138/Guis/ui"

func main() {
    ui.Run(ui.Options{
        Title:      "My App",
        Width:      1180,
        Height:     760,
        FontFamily: "Microsoft YaHei UI",
        Background: "#070a12",
    }, view)
}

func view() *ui.Node {
    return ui.Column(
        ui.Text("Console").St(ui.St().Text(26, 700, "#eef2ff")),
        ui.Button("New", func() { /* click handler */ }).
            St(ui.St().Text(13, 600, "#fff").PadXY(18, 9).R(10).
                BgGrad("#6366f1", "#8b5cf6", 90).
                Shadow(18, 6, 0, "rgba(99,102,241,0.45)")),
    ).St(ui.St().Padding(28).GapOf(20))
}
```

```bash
go run ./cmd/gallery
# release build without a console window:
go build -ldflags "-H=windowsgui" -o app.exe ./cmd/gallery
```

Requirements: Go 1.24+ (developed on Go 1.26, windows/amd64). No CGO toolchain, no external runtime — Win32, WGL and OpenGL are resolved dynamically through `purego`.

## Ultra-sharp rendering (supersampling)

The renderer supports whole-frame **SSAA**: the frame is drawn into an offscreen target at N× the window resolution and then box-downsampled back, while glyphs are rasterized at the same N× factor. Rounded corners, strokes, shadows and text therefore get N² sub-pixel coverage per output pixel.

```go
ui.SetSuperSample(ui.SSAuto) // auto: 2× below 150% DPI, 1× above
ui.SetSuperSample(ui.SS200)  // force 2×
ui.SetSuperSample(ui.SSOff)  // 1:1, lowest GPU cost
// also: ui.SS125, ui.SS150
```

- Logical layout, hit testing and mouse coordinates are unaffected — only the render resolution changes.
- A pixel budget (8192×4320) automatically steps the factor down (`2× → 1.5× → 1.25× → 1×`) on very large windows.
- Text gamma compensation scales back with the factor so glyphs do not get over-bolded.
- Glyph atlases grow up to 2048² when the raster scale reaches 1.75× or more.

## Building

`build.ps1` pins the release flags (`-trimpath -buildvcs=false`, `-s -w -H windowsgui -buildid=`, `CGO_ENABLED=0`):

```powershell
./build.ps1                 # gallery -> dist\gallery.exe
./build.ps1 -Target all     # gallery + demo + tools
./build.ps1 -Upx            # additionally UPX -9 (smallest)
./build.ps1 -Dev            # dev build: symbols + console log
```

Measured (gallery, go1.26 windows/amd64):

| Build | Size | Notes |
| --- | --- | --- |
| `go build` (default) | 6.45 MB | symbols, debug info, local paths |
| `build.ps1` | **4.54 MB** | −30% |
| `build.ps1 -Upx` | **1.52 MB** | −76%, self-extracting at startup |

## Versioning

The only source of truth is `VERSION.txt` at the repo root (semver `x.y.z`).

```powershell
./build.ps1 -Bump patch        # 1.2.0 -> 1.2.1 (written back to VERSION.txt)
./build.ps1 -Bump minor        # 1.2.0 -> 1.3.0
./build.ps1 -Bump major        # 1.2.0 -> 2.0.0
./build.ps1 -Channel release   # mark the build as release (default: dev)
```

One build injects the version into three places:

| Where | How | Read it |
| --- | --- | --- |
| Runtime | `-ldflags -X github.com/2252688138/Guis/internal/version.Number=...` | `version.String()` / `version.Full()` |
| exe file properties | `tools/winres` generates `cmd/gallery/rsrc_windows_*.syso` | right-click → Properties → Details |
| Installer | `makensis /DVERSION=... /DVI_VERSION=...` | "Apps & features" entry and setup file name |

```go
import "github.com/2252688138/Guis/internal/version"

version.String()   // v1.2.0
version.Title()    // GUIS v1.2.0 (used as the gallery window title)
version.Full()     // v1.2.0 · release · 1a2b3c4 · 2026-10-29T03:49:04Z
```

`internal/version` also ships the commit hash, build time, release channel, and semver helpers (`version.Parse` / `version.Compare`).

## Installer (NSIS 3)

```powershell
./build.ps1 -Installer                   # -> dist\GUIS-1.2.0-setup.exe
./build.ps1 -Installer -Upx              # UPX the exe first, then package
./build.ps1 -Installer -Channel release  # release channel
./build.ps1 -Bump patch -Installer       # bump version, then package
```

Requires NSIS 3 (`makensis.exe`). It is auto-detected in `C:\Program Files (x86)\NSIS\` and `C:\Program Files\NSIS\`; otherwise point `NSIS_EXE` at it.

### Install scope (first wizard page)

| Option | Install dir | Registry | Privileges |
| --- | --- | --- | --- |
| Just me (default) | `%LOCALAPPDATA%\Programs\GUIS` | HKCU | none |
| All users | `%ProgramFiles%\GUIS` | HKLM | relaunches itself elevated (UAC) |

- An elevated process defaults to "all users", a plain double-click to "just me";
- the directory page accepts any custom path and **it is kept as-is**: switching scope only moves between the two default directories and never overwrites a hand-picked path; each scope remembers its own last directory.

### Silent install / uninstall

```powershell
# install (/D must be the last argument, path must not be quoted)
GUIS-1.2.0-setup.exe /S /currentuser /D=D:\Apps\GUIS
GUIS-1.2.0-setup.exe /S /allusers              # requires elevation, exit code 5 otherwise

# uninstall
"%LOCALAPPDATA%\Programs\GUIS\uninstall.exe" /S
```

`/currentuser` and `/allusers` skip the scope page, which is handy for scripts and CI.

### What gets installed

| Location | Content |
| --- | --- |
| `$INSTDIR` | `gallery.exe`, `uninstall.exe` |
| Start menu | `GUIS` shortcut + uninstall entry |
| Desktop | `GUIS` shortcut |
| Registry | `…\Uninstall\GUIS`: DisplayName / DisplayVersion / DisplayIcon / Publisher / InstallLocation / EstimatedSize / NoModify / NoRepair |
| Registry | `Software\GUIS`: InstallDir / Version / Channel / Scope |

- Setup file name, exe properties and `DisplayVersion` all come from `VERSION.txt` — nothing to sync by hand;
- upgrading means running the newer installer over the same scope and directory; old files are replaced and the registered version is updated;
- uninstall kills leftover processes first, then removes the install directory, shortcuts and registry keys (including leftovers from the other scope).

### Pitfalls when editing the script

- `installer/guis.nsi` contains Chinese text and **must be saved as UTF-8 with BOM**, otherwise makensis fails with `Bad text encoding`;
- never assign `$INSTDIR` inside the install `Section` — it would override the path picked on the directory page; switching scope only calls `SetScope`;
- do not use `InstallDirRegKey`: it stuffs the old directory into `$INSTDIR` before `.onInit`, so an "all users" install would silently reuse the per-user path;
- an exe can only contain one `.rsrc` section, so icons and version info must come from the same `tools/winres` output.

## State and interaction

The component tree is a **pure function rebuilt every frame**. Interaction state lives in your own package-level variables; call `ui.RequestRedraw()` after mutating them (thread-safe):

```go
var current = "dashboard"

ui.Button("Components", func() {
    current = "components"
    ui.RequestRedraw() // next frame: rebuild -> layout -> paint
}).St(ui.St().Text(13, 500, "#8b93ad").PadXY(14, 10).R(10))
```

- Click handlers fire on the **next** frame against the latest tree, so stale node pointers are impossible and `Key` is optional for clicks.
- `hover` / `pressed` visuals are applied automatically for any node with `OnClick != nil`.
- Scroll offsets are stored per node `Key`; give scroll containers a unique `.K("name")`.

## Components

Beyond primitives (`Box/Row/Column/Center/Spacer/Text/Button/Scroll/Stack`), `ui/widgets.go` ships ready-made controls (state held by the caller, call `ui.RequestRedraw()` in callbacks):

| Group | Components |
|---|---|
| Buttons | `Btn` (5 variants), `IconButton`, `Button`, `Link` |
| Forms | `Input`, `PasswordInput`, `Checkbox`, `Radio`, `Switch`, `Slider`, `Progress`, `Ring`, `SelectBox`, `Textarea`, `NumberInput`, `SearchInput`, `Chip`, `DateBox` |
| Display | `Card`, `Title`, `Divider`, `Tag`, `Dot`, `Avatar`, `Badge`, `KeyValue`, `Empty`, `Skeleton`, `Spinner` |
| Navigation | `Tabs`, `TabsBar`, `Breadcrumb`, `Accordion`, `MenuBar` |
| Data | `Table` (fixed/flexible columns, zebra stripes, row clicks), `TableV` (virtual scroll / groups / footer / resizable columns), `VList`, `ReorderList`, `ListItem` |
| Lists & content | `FileTree`, `MediaCard` / `MediaCards`, `ListRows`, `PostCard`, `Pager` |
| Switches | `Switch` plus `SwitchEx` with `SwitchDefault` / `SwitchSparkle` / `SwitchLabeled` / `SwitchGradient` / `SwitchSized` / `SwitchDisabled` presets and custom icon / label builders |
| Media | `Video`, `VideoPlayer`, `Player`, `VideoClip`, `MediaSource` (ffmpeg), `MusicPlayer` |
| Browser | `WebView` (system WebView2) + `WebViewNode` / `WebViewBar` / `WebViewStatus` |
| Desktop / OS | `KnownFolder` / `SubFolder` / `EnsureFolder`, `WatchDir` / `WatchFile`, `MessageBox`, `SystemInfo` / `PowerState`, `LockScreen` / `Suspend` / `Shutdown`, `SystemVolume`, `FileIcon` / `FileThumbnail`, `DragFiles` (OLE drag-out), `ClipboardHTML` / `ClipboardRTF`, `SendText` / `SendKey`, `CreateShortcut` / `SetFileAssociation`, `App.SetTaskbarProgress` / `SetBadge` / `Flash`, `App.SetOpacity` / `SetClickThrough` / `SetSkipTaskbar` / `SetBackdrop` / `SetMinSize` — every one gated by a `Cap*` bit and a safe no-op elsewhere |
| Overlays | `ModalPanel` / `AlertDlg` / `ConfirmDlg` / `PromptDlg` / `Drawer`, `MenuPanel`, `TooltipOf` + `TooltipLayer`, `Toast`, `Banner` |
| Markdown | `Markdown` with theme-aware syntax highlighting |
| i18n | `T` / `Tf` / `Ts` / `Tn` (CLDR plurals), `UseLocale` / `AutoLocale` / `SetLocale`, `LocaleNumber` / `LocalePercent` / `LocaleCurrency` / `LocaleDate` / `LocaleTime` / `LocaleRelative` / `LocaleDuration` / `LocaleList` / `LocaleBytes`, `LocaleSwitcher` / `LocaleSegmented`, `LoadCatalog` / `RegisterLocale` — built-in zh-CN / en-US packs embedded via `go:embed`, system locale detected per platform (Win32 UI language, `LANG`, `AppleLocale`, `navigator.languages`, injectable on mobile), automatic RTL layout mirroring |

Engine capabilities behind them: `Stack` layering, absolute positioning (`AbsFill/AbsTL/AbsTR/AbsBL/AbsBR/AbsCenter/AbsBottom`), focus & keyboard (`FocusOn`, `OnCharEvt/OnKeyEvt`, `ui.SetFocus`), per-frame animation (`AnimOn` + `ui.AnimTime()`, `Tween`/`Spring`/`Keyframes`), coordinate-aware taps (`TapAt`), dragging (`DragEvt`), hover dedup (`OnHoverEvt`), `DisabledOn`, built-in scrollbars, text measuring (`ui.TextWidth`), tooltips (`ui.SetTooltip`).

### CPU widget library (`ui/softui`)

`ui` widgets ride the GPU node tree; `ui/softui` is a **parallel** immediate-mode library that rasterizes straight into `ui.Surface` (a pure-CPU canvas, no GPU required). Each frame you call controls in order and pass pointers for the state you want written back; hit areas are registered while drawing and resolved top-most on the next frame.

| Group | Components |
|---|---|
| Basics | `Button`, `IconButton`, `Switch`, `SwitchRow`, `Checkbox`, `Radio`, `Slider`, `Segmented`, `Progress`, `Spinner`, `Badge`, `Tag`, `Card`, `Divider`, `Avatar`, `Toast`, `Scrollbar` |
| Forms | `TextBox`, `TextArea`, `Search`, `Dropdown`, `Stepper`, `ColorSwatches`, `Rating`, `Uploader`, `Kbd` |
| Navigation / feedback | `Tabs`, `NavList`, `Breadcrumb`, `Collapse`, `Steps`, `Alert`, `Pagination`, `Menu`, `Tree`, `Empty` |
| Data / charts | `Table`, `List`, `KV`, `Stat`, `LineChart`, `BarChart`, `Donut`, `Sparkline` |
| Overlays | `Tooltip`, `Modal`, `Drawer`, `SkeletonBlock`, `ProgressRing` |
| Terminal / editor | `Terminal` (scrollback, line selection, color slots, caret, IME composition) and `CodeEditor` (gutter, current line, syntax colors, minimap, scrollbar, keyboard editing) |

- Entry point: `softui.New(surf)` → `BeginFrame(dt)` → call controls → `EndFrame()`. Clicks, drags, wheel, keys and IME all feed the context through `OnPointerDown`, `OnPointerMove`, `OnPointerUp`, `OnWheel`, `OnKey`, `OnInput`, `SetComposing`.
- Demos: `cmd/softuidemo` (widget tour, `-png` writes offscreen captures) and `cmd/galleryCPU` (the 14 pages of `cmd/gallery`, redrawn entirely by `ui.Surface`; `--case <id>` jumps straight to a page).
- Relationship to the GPU widgets: both coexist and share the palette (`softui.Palette` mirrors the `ui` theme tokens; terminal/editor colors mirror the xterm theme and `ui.DarkCodeTheme`). A page can be fully CPU-painted, or embed a `ui.Surface` inside a GPU tree.
- The whole-window CPU layout, measured performance (per-pixel cost / full-window timings / canvas size budget) and the platform support matrix are documented in [`docs/api/47-softui.md`](docs/api/47-softui.md) (§10–§12).

## Official site (cmd/guis-site)

`cmd/guis-site` is the GUIS landing page: dark gradient with glow blobs, floating nav, platform/feature cards, and live component demos (switch / slider / rating / chart / icons / color tokens). The same code builds a desktop exe and a Web (WASM) bundle.

```bash
go run ./cmd/guis-site          # desktop preview
pwsh ./build-site.ps1           # build into dist/site and serve http://127.0.0.1:8099/
```

Layout rules for the site (hard-won):

- keep every block inside `container()` (max 1180, 92% on narrow screens), footer included;
- size cards with `colW(cols, gap)` computed from the container width - never hard-code pixels, or narrow screens overflow;
- set width/height on the `ui.ChartView` node itself; wrapping it in a `ui.Box` does not constrain the chart node and it bleeds out of the card;
- do not put `Clipped()` on the page root: root-level clipping goes through the layer path and stops painting content once scrolled mid-page;
- for a long scrolling page prefer `ui.SetCacheLayers(false)` - auto layer caching is a net loss while scrolling.

### Theme switch and built-in API docs

- The pill on the right of the top bar cycles **dark / light / follow system**. Site colours live in `theme.go` (runtime palette variables); framework widgets (Markdown, buttons) follow `ui.UseTheme`, so both layers switch together.
- "API Docs" in the top bar opens the in-site manual: grouped table of contents on the left, native Markdown rendering of `docs/api/*.md` on the right. The Markdown is embedded via `guis/docs` (`go:embed`), so the binary ships with the full manual and works offline.
- Debug entry points: `?page=api&theme=light` (browser), `GUIS_SITE_PAGE=api` + `GUIS_SITE_THEME=light` (desktop).

```bash
pwsh ./build-linux.ps1                # cross-compile dist/guis-site-linux-amd64 (single static file)
pwsh ./build-linux.ps1 -Arch arm64    # other architectures
```

The result is a `CGO_ENABLED=0` static ELF: no glibc version dependency, just `chmod +x` on CentOS 7/8/9. It needs an X11 session; on a bare server install `wqy-zenhei-fonts` for CJK glyphs.

## Layout

`Row` / `Column` are flex containers, defaulting to `AlignStretch`.

| Method | Meaning |
|---|---|
| `.W(v)` `.H(v)` | fixed size |
| `.Wp(p)` `.Hp(p)` | percentage of parent |
| `.MinWidth` `.MaxWidth` `.MinHeight` `.MaxHeight` | size constraints |
| `.GrowTo(n)` | distribute remaining main-axis space |
| `.Padding(v)` `.PadXY(h,v)` `.PadOnly(t,r,b,l)` | inner spacing |
| `.GapOf(v)` | gap between children |
| `.AlignTo(a)` `.JustifyTo(a)` | cross-axis alignment / main-axis distribution |
| `.Self(a)` | `align-self` override |
| `.Clipped()` | clip overflow |
| `.CenterY` | vertically center text inside its box |

Additional containers: `Grid`, `Wrap`, `Masonry`, `EqualRow`, `EqualCol`, plus responsive helpers `Pick(xs, sm, md, lg)`, `BP(...)`, `ViewportW()` / `ViewportH()`.

## Styling

```go
ui.St().
    Text(15, 600, "#e8ecff").            // size / weight / color
    BgGrad("#1e293b", "#0f172a", 90).    // linear gradient (angle)
    R(14).                               // radius (per-corner via Rx)
    Stroke(1, "#2c3550").                // border
    Shadow(24, 8, 0, "rgba(0,0,0,0.4)")  // blur / offsetY / spread / color
```

Colors accept `#rgb`, `#rrggbb`, `#rrggbbaa`, `rgb()` / `rgba()`, `0xRRGGBB` and `gpu.Paint`. Hover/pressed states are composed by the framework.

Themes: `ui.UseTheme(ui.ThemeDark | ui.ThemeLight | ui.ThemeSystem)` — every token (`ColBg`, `ColText`, `ColStroke`, `ColGlass`, …) follows the active theme, including the Markdown palette and scrollbar color.

## Rendering pipeline

1. `measure` — bottom-up sizing (text measured through opentype)
2. `arrange` — top-down placement and grow distribution
3. paint — shape/text/image vertices are batched; a batch is flushed only on kind or texture change
4. clip — `glScissor` with nested intersection; scroll containers clip automatically
5. optional resolve pass — downsample the supersampled target into the present target

## Project layout

```
guis/
├── ui/             tree, style, layout, events, theme, widgets, dialogs, media
│   ├── app.go      window, event loop, painting
│   ├── layout.go   measure + arrange, font cache
│   ├── scale.go    UI zoom + supersampling control
│   ├── node.go     declarative nodes and constructors
│   ├── style.go    style DSL
│   ├── surface*.go pure-CPU canvas (per-pixel raster, partial invalidation, dirty upload)
│   └── softui/     pure-CPU immediate-mode widget library (runs on ui.Surface)
├── internal/
│   ├── gpu/        GLSL shaders, batching, textures, clip, blur, resolve
│   ├── text/       opentype rasterization, atlas, metrics, emoji
│   ├── win32/      Win32 + WGL bindings (purego), WebView2, Media Foundation
│   └── geom/       geometry primitives
├── cmd/gallery/    full component gallery (8 category pages, in-page tabs)
├── cmd/galleryCPU/ the same 14 pages drawn entirely by ui.Surface (--case <id>)
├── cmd/softuidemo/ pure-CPU widget tour (-png offscreen captures)
└── tools/          fonttest / atlasdump / layouttest
```

## Debugging

```bash
go run ./tools/layouttest      # dump the layout tree (no window)
go run ./tools/fonttest        # print glyph metrics
go run ./tools/atlasdump       # ASCII-dump the glyph atlas
```

Set `ui.Options.DumpLayout = "layout.txt"` to export the first frame's layout tree and exit. `GUIS_MEMSTATS=1` prints heap/atlas/image statistics every 120 frames; `GUIS_TEXT_GAMMA` overrides the glyph coverage gamma.

## Performance notes

- Glyph atlases grow on demand (256² → 1024², 2048² at ≥1.75× raster scale), max 24 font instances with LRU eviction.
- Only dirty atlas regions are re-uploaded (`glTexSubImage2D`).
- Font files are memory-mapped, so they never sit on the Go heap.
- Vertex buffers are orphaned + `glBufferSubData` instead of reallocated.
- Repaint on demand: pointer moves only trigger hit testing; minimized windows skip rendering; off-viewport scroll children are culled.
- Images decode asynchronously (4 workers); media frame ring is capped at 48 MB / 2 s.

## Known limitations

- No rich text (inline mixing, image wrapping) or vertical text yet
- Image nodes stretch to their target box (no cover cropping); use same-ratio art or a gradient placeholder for covers
- Video decoding relies on external `ffmpeg` / `ffprobe` (subprocess; high-res software decode is CPU heavy)
- The embedded WebView is HWND-hosted in default mode (A), so web pixels cannot be covered by menus; the experimental DirectComposition mode (B, `GUIS_COMPOSE=1`) composites them in the same tree

## Platform roadmap

The platform-specific part is `internal/gpu.Backend` plus the window layer; porting does not touch application code.

| Platform | Window | Renderer |
|---|---|---|
| Windows | Win32 (done) | OpenGL 3.3 (done) |
| macOS | Cocoa `NSWindow` + `CAMetalLayer` | Metal / OpenGL 4.1 |
| Linux | X11 / Wayland | OpenGL / Vulkan |
| Android | `ANativeWindow` + EGL | GLES 3 |
| Web | `canvas` (mouse / keyboard / wheel events) | WebGL 2 + WebAssembly (done) |

## License

MIT — see [LICENSE](LICENSE).

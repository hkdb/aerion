# Custom Themes

Aerion ships a set of built-in color themes and lets you add your own. Drop a file into the `themes` folder and it becomes an entry in **Settings → General → Theme**, exactly like a built-in theme: you can pick it directly, or use it as the light or dark half of **System (Custom)** so it follows your desktop's light/dark preference. Files are watched, so edits apply live in the main window and in any open detached composer without restarting Aerion.

Three file formats are accepted:

| Format | File | What Aerion reads |
| --- | --- | --- |
| Aerion palette | `<name>.css` with `name: value;` lines | Everything, exact |
| GNOME / GTK theme | `<name>.css` containing `@define-color` lines | The named colors, best-effort |
| KDE Plasma color scheme | `<name>.colors` | The `[Colors:*]` groups, exact |

Aerion never writes to the themes folder. Conversion happens in memory on every scan, so the file you dropped in stays exactly as it was, and files regenerated in place by other tools keep working.

## Quick start: your own theme in three steps

1. Open the themes folder for your platform (table below). Aerion creates it on first start.
2. Create a text file named after your theme, for example `Midnight.css`, with your colors. Hex works; this is a complete dark theme:

   ```css
   color-scheme: dark;
   --background: #1b1e24;
   --foreground: #e6e9ef;
   --card: #1b1e24;
   --card-foreground: #e6e9ef;
   --popover: #23272f;
   --popover-foreground: #e6e9ef;
   --primary: #7aa2f7;
   --primary-foreground: #0f1117;
   --secondary: #23272f;
   --secondary-foreground: #c0c5ce;
   --muted: #23272f;
   --muted-foreground: #8b93a3;
   --accent: #23272f;
   --accent-foreground: #c0c5ce;
   --destructive: #f7768e;
   --destructive-foreground: #0f1117;
   --border: #2e3340;
   --input: #2e3340;
   --ring: #7aa2f7;
   ```

3. In Aerion open **Settings → General → Theme** and pick **Midnight**. Keep the file open in your editor: every save is applied immediately, so you can tune colors while looking at the result.

Tips:

- **Windows:** make sure the file really ends in `.css`, not `.css.txt` (Explorer hides known extensions by default). Any editor is fine; Notepad's default UTF-8 works, with or without a byte-order mark.
- **macOS:** Finder hides `~/Library`. In Finder press **⌘⇧G** and paste `~/Library/Application Support/Aerion/themes`.
- **Starting points:** every built-in theme is a plain file in the repository under [`frontend/src/themes/`](../frontend/src/themes/). Copy the declarations from inside any `[data-theme="…"] { … }` block into your file and change what you like.
- If a file is rejected, Aerion shows a toast with the file name, the line and the reason.

## Where the files go

Put one `.css` file per theme in the `themes` folder inside Aerion's configuration directory. Aerion creates the folder on startup.

| Platform | Themes folder |
| --- | --- |
| Linux | `~/.config/aerion/themes/` (`$XDG_CONFIG_HOME/aerion/themes/` when set) |
| Linux (Flatpak) | `~/.var/app/io.github.hkdb.Aerion/config/aerion/themes/` |
| macOS | `~/Library/Application Support/Aerion/themes/` |
| Windows | `%APPDATA%\Aerion\themes\` (usually `C:\Users\<you>\AppData\Roaming\Aerion\themes\`) |

**Flatpak:** the sandbox does not see `~/.config/aerion`. Write to the `~/.var/app/…` path above. No extra Flatpak permission is needed; that directory is always available to the app, and tools running on the host can write to it.

The file name becomes the theme's name in the picker. `ocean.css` shows up as **ocean** and has the internal id `custom/ocean`; `BreezeDark.colors` shows up as **BreezeDark**. Names may contain letters, digits, spaces, `.`, `_`, `-` and parentheses, up to 64 characters, and must start with a letter or digit. Renaming a file changes its id, so re-pick it in Settings afterwards.

## Aerion palette files

A theme file is a list of `name: value;` declarations, one per line. It is the *inside* of a theme block; Aerion wraps it in the selector it owns. Blank lines and `/* … */` comments are fine.

```css
/* ocean.css — a dark theme */
color-scheme: dark;

--background: 192 100% 11%;
--foreground: 186 8% 55%;
--card: 192 100% 11%;
--card-foreground: 186 8% 55%;
--popover: 192 81% 14%;
--popover-foreground: 186 8% 55%;
--primary: 205 69% 49%;
--primary-foreground: 44 87% 94%;
--secondary: 192 81% 14%;
--secondary-foreground: 180 7% 60%;
--muted: 192 81% 14%;
--muted-foreground: 180 7% 60%;
--accent: 192 81% 14%;
--accent-foreground: 180 7% 60%;
--destructive: 1 71% 52%;
--destructive-foreground: 44 87% 94%;
--border: 192 50% 20%;
--input: 192 50% 20%;
--ring: 205 69% 49%;
--radius: 0.5rem;

/* Lightness (0–100) of the surface behind dark-mode email bodies */
--dark-mail-bg-l: 14;

/* Optional avatar palette: --avatar-fg plus --avatar-1 … --avatar-14 */
--avatar-fg: 44 87% 94%;
--avatar-1: 45 100% 35%;
--avatar-2: 18 80% 44%;
```

Rules:

- Color values can be written as the bare HSL triplet Aerion uses internally (`205 69% 49%`), or as `#268BD2`, `rgb(38, 139, 210)` or `hsl(205, 69%, 49%)`. The literal forms are converted to the triplet; any alpha component is ignored.
- `color-scheme: light;` or `color-scheme: dark;` tells Aerion which list the theme belongs to and switches dark-mode behaviour (dark email surfaces, `dark:` styling). When omitted, the theme is treated as light.
- Any variable you leave out keeps the built-in default (the default light palette), so a partial file is valid.
- Only custom properties (`--name`) and `color-scheme` are accepted. Apart from the color forms above, values may contain letters, digits, spaces, `.`, `%`, `,`, `/` and `-`.
- Not accepted, and the whole file is rejected: selectors (`:root { … }`, `body { … }`), braces, `@import` or any `@` rule, `url(…)`, `calc(…)`, quotes, `!important`, backslashes, more than one declaration per line.

A rejected file is reported with a toast naming the file and the line, and logged at `warn` level. Nothing from a rejected file is applied; other theme files are unaffected.

Limits: 2 MiB per file (GTK theme files can be large), 1 MiB for the converted output of all theme files together.

## GNOME / GTK themes (also XFCE, MATE, Cinnamon, Budgie, Pantheon)

libadwaita, GTK3 themes and tools such as Gradience and adw-gtk3 publish their palette as `@define-color name value;` statements. Copy such a file into the themes folder with a `.css` extension and Aerion reads the named colors out of it; everything else in the file is ignored and never applied. This is not specific to GNOME: every GTK-based desktop (XFCE, MATE, Cinnamon, Budgie, Pantheon, …) uses GTK3 themes in the same format, so the theme you picked in your desktop's appearance settings can be used the same way.

Typical sources:

- `~/.config/gtk-4.0/gtk.css` and `~/.config/gtk-3.0/gtk.css` (Gradience, adw-gtk3, your own overrides)
- `/usr/share/themes/<Theme>/gtk-3.0/gtk.css` or `~/.themes/<Theme>/gtk-3.0/gtk.css` (the GTK3 theme of any desktop)
- `<Theme>/gtk-4.0/gtk.css` when the theme ships one; prefer it over the gtk-3.0 file because it uses the newer libadwaita names, which map more completely

Stock Adwaita for GTK4 ships no file (its palette is compiled into the library), so there is nothing to copy unless you have overrides in `gtk-4.0/gtk.css`. Desktop-shell stylesheets such as `gnome-shell.css` or `cinnamon.css` style the shell, not GTK applications, and contain no `@define-color` lines; they are not convertible.

Named colors Aerion uses, with fallbacks in order:

| Aerion variable | GTK named colors |
| --- | --- |
| background / foreground | `window_bg_color` / `window_fg_color`, else `theme_bg_color` / `theme_fg_color` (required) |
| card | `card_bg_color`, `view_bg_color`, `theme_base_color` |
| popover | `popover_bg_color`, `headerbar_bg_color`, `view_bg_color` |
| primary, ring | `accent_bg_color`, `theme_selected_bg_color` (else GNOME blue) |
| secondary, muted, accent | `headerbar_bg_color` (else background tinted toward foreground) |
| destructive | `destructive_bg_color`, `error_bg_color`, `error_color` |
| border, input | `borders` (else background tinted toward foreground) |

Values may be hex, `rgb()`/`rgba()`, `@references` to other named colors, or the GTK functions `alpha()`, `mix()`, `shade()`, `lighter()` and `darker()`. Translucent colors are blended over the window background. Anything Aerion cannot evaluate falls back as listed, so the result is a close match rather than a pixel-exact one. Light or dark is decided by the background's brightness.

## KDE Plasma color schemes

Plasma color schemes are `.colors` files in `~/.local/share/color-schemes/` and `/usr/share/color-schemes/`; the active scheme is also embedded in `~/.config/kdeglobals`. Copy one into the themes folder (give a `kdeglobals` copy a `.colors` extension, for example `plasma.colors`). The mapping is exact:

| Aerion variable | Plasma group and key |
| --- | --- |
| background / foreground | `[Colors:Window]` `BackgroundNormal` / `ForegroundNormal` (required) |
| card, popover | `[Colors:View]` `BackgroundNormal` |
| primary, ring | `[General]` `AccentColor` when set, else `[Colors:Selection]` `BackgroundNormal` (required) |
| secondary, muted, accent | `[Colors:Button]` `BackgroundNormal` |
| muted-foreground | `[Colors:Window]` `ForegroundInactive` |
| destructive | `[Colors:Window]` `ForegroundNegative` |
| border, input | window background tinted 15% toward the foreground |

Light or dark is decided by the window background's brightness.

## Live reload

Aerion watches the themes folder. Creating, editing, renaming, replacing or deleting a `.css` file is picked up within a fraction of a second and applied to the main window and to open detached composers. Atomic replacement works too:

```bash
cp generated.css ~/.config/aerion/themes/wallpaper.css.tmp
mv ~/.config/aerion/themes/wallpaper.css.tmp ~/.config/aerion/themes/wallpaper.css
```

Deleting the file of the theme that is currently selected makes Aerion render the built-in default palette until the file comes back; your selection is kept.

**Symlinks** are read, but Aerion watches the themes folder itself, so a change to a symlink's target elsewhere on disk is not noticed until something else in the folder changes or Aerion restarts. For live updates, have the generating tool write (or copy) the file into the themes folder directly.

## Following the desktop light/dark preference

Pick **System (Custom)** in the theme picker and choose any light theme and any dark theme, built-in or custom, as the pair. Aerion switches between them when the desktop preference changes (XDG Settings Portal on Linux, the system appearance setting elsewhere). Two palette files named, for example, `day.css` (`color-scheme: light`) and `night.css` (`color-scheme: dark`) make a complete custom pair.

## Wallpaper-based theming (DankMaterialShell, matugen, and similar)

Tools that generate a palette from the current wallpaper fit this model directly: have them write a file into the themes folder and select that theme once in Settings. Every regeneration is applied live from then on. Aerion has no built-in knowledge of any particular tool; anything that writes a file works.

Aerion ships a ready-made matugen template in [`tools/templates/`](../tools/templates/). It emits the same libadwaita named colors DankMaterialShell applies to every other GTK app, so Aerion matches the rest of your desktop, and light or dark is decided from the background color so one template serves both modes. Install it with `curl`, or copy and paste the contents; the result is identical.

**Flatpak:** in every recipe below, replace `~/.config/aerion/themes/` with `~/.var/app/io.github.hkdb.Aerion/config/aerion/themes/`.

### DankMaterialShell

DMS appends every `.toml` in `~/.config/matugen/dms/configs/` to the matugen config it builds on each wallpaper or theme change, so no DMS setting needs to be enabled.

```bash
curl -fsSL https://raw.githubusercontent.com/hkdb/aerion/main/tools/templates/matugen/aerion.css --create-dirs -o ~/.config/matugen/templates/aerion.css
curl -fsSL https://raw.githubusercontent.com/hkdb/aerion/main/tools/templates/dms/aerion.toml --create-dirs -o ~/.config/matugen/dms/configs/aerion.toml
```

<details>
<summary>Or copy and paste the two files</summary>

`~/.config/matugen/templates/aerion.css`:

```css
@define-color window_bg_color {{colors.surface_container.default.hex}};
@define-color window_fg_color {{colors.on_surface.default.hex}};
@define-color view_bg_color {{colors.surface_container_low.default.hex}};
@define-color view_fg_color {{colors.on_surface.default.hex}};
@define-color headerbar_bg_color {{colors.surface_container_high.default.hex}};
@define-color headerbar_fg_color {{colors.on_surface.default.hex}};
@define-color card_bg_color {{colors.surface_container_high.default.hex}};
@define-color card_fg_color {{colors.on_surface.default.hex}};
@define-color popover_bg_color {{colors.surface_container_high.default.hex}};
@define-color popover_fg_color {{colors.on_surface.default.hex}};
@define-color accent_bg_color {{colors.primary.default.hex}};
@define-color accent_fg_color {{colors.on_primary.default.hex}};
@define-color destructive_bg_color {{colors.error.default.hex}};
@define-color destructive_fg_color {{colors.on_error.default.hex}};
@define-color borders {{colors.outline_variant.default.hex}};
```

`~/.config/matugen/dms/configs/aerion.toml`:

```toml
[templates.aerion]
input_path = '~/.config/matugen/templates/aerion.css'
output_path = '~/.config/aerion/themes/wallpaper.css'
```

</details>

Then trigger a rebuild and pick the theme. Toggling light/dark forces a rebuild in every DMS mode; run it twice to end up back in the mode you started in:

```bash
dms ipc call theme toggle && sleep 3 && dms ipc call theme toggle
```

(`dms ipc call wallpaper set /path/to/image.jpg` also works, but only when the DMS theme source is Dynamic; see below.)

`~/.config/aerion/themes/wallpaper.css` now exists, and **wallpaper** is listed in Aerion's theme picker. Select it once; from then on every DMS theme change recolors Aerion live. For automatic light/dark switching, pair it in **System (Custom)** with a built-in theme for the other mode (DMS writes one file for the current mode, not two).

Wallpaper changes rebuild the theme only when DMS's theme source is **Dynamic** (the wallpaper-based option in Theme & Colors). With a stock or custom DMS theme, only light/dark toggles and theme switches trigger a rebuild, so Aerion follows those but not the wallpaper. On multi-monitor setups DMS themes from its configured target monitor. A quick check that DMS is rebuilding at all: `stat -c '%y' ~/.cache/DankMaterialShell/dms-colors.json` should move after a change.

Without the template, a plain copy of DMS's own GTK output also works, just without live updates: `cp ~/.config/gtk-4.0/dank-colors.css ~/.config/aerion/themes/dms.css`.

### matugen on its own

```bash
curl -fsSL https://raw.githubusercontent.com/hkdb/aerion/main/tools/templates/matugen/aerion.css --create-dirs -o ~/.config/matugen/templates/aerion.css
curl -fsSL https://raw.githubusercontent.com/hkdb/aerion/main/tools/templates/matugen/config-snippet.toml >> ~/.config/matugen/config.toml
```

<details>
<summary>Or copy and paste</summary>

Save the same `aerion.css` as above to `~/.config/matugen/templates/aerion.css` and append to `~/.config/matugen/config.toml`:

```toml
[templates.aerion]
input_path = '~/.config/matugen/templates/aerion.css'
output_path = '~/.config/aerion/themes/wallpaper.css'
```

</details>

Then `matugen image /path/to/wallpaper.jpg` (add `-m light` or `-m dark` as you prefer) and pick **wallpaper** in Settings.

### Other generators (Noctalia, pywal, wallust, …)

Any tool that renders a template can use the same `aerion.css`: register it as a user template with its output set to a file in the themes folder. If the tool only emits hex colors in its own format, a palette file (see [Aerion palette files](#aerion-palette-files)) with those hex values works too; Aerion converts them.

## Security

A theme file can only set colors and a handful of numeric tokens, whatever its format. Aerion parses the file, converts GTK and KDE schemes to the same palette, re-validates the result and emits only what passed, so a theme cannot load remote resources, restyle or hide parts of the interface, or run anything. Downloading a theme from someone else is therefore safe in the same way downloading a color scheme for a terminal is.

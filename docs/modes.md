# Mode Details

<div align="right">
  <a href="modes.ja.md">ja</a> | <b>en</b>
</div>

On launch, select a mode with fzf.

| Mode                               | Description                                                                              |
| ---------------------------------- | ---------------------------------------------------------------------------------------- |
| [today](#today)                    | Open today’s sketch (`.js` / `.mod.js` / `.frag` / `.vert`). Create if it doesn’t exist. |
| [fuzzy](#fuzzy--rg--file)          | Fuzzy search in sketch contents (jumps to line)                                          |
| [rg](#fuzzy--rg--file)             | Ripgrep search in sketch contents (jumps to line and column)                             |
| [hybrid](#fuzzy--rg--hybrid--file) | rg + fzf hybrid search in contents (jumps to line and column)                            |
| [file](#fuzzy--rg--file)           | Search by filename                                                                       |
| [add](#add)                        | Create a new sketch (`.js` / `.mod.js` / `.frag` / `.vert`)                              |
| [record](#record)                  | Record a sketch (requires ffmpeg)                                                        |
| [build](#build)                    | Bundle into static HTML (Bun required for `.mod.js`)                                     |
| [sheet](#sheet)                    | Create a contact sheet (requires ImageMagick)                                            |
| [output](#output)                  | Open record / build / sheet outputs (files or folders)                                   |
| [config](#config)                  | Open config.json                                                                         |

## Common Behavior

Most modes that open a sketch share the following:

- **Editor**: The one set in `config.json` (default: `nvim`)
- **Server**: Starts a local server (stops when the editor exits).  
  If the port is already in use, you are asked whether to open the editor only.
- **Preview** (search modes): `Ctrl+T` to toggle, `Shift+J` / `Shift+K` to scroll

## today

Opens today’s sketch (`YYYY-MM-DD.js` / `.mod.js` / `.frag` / `.vert`).

Always shows the four types:

```
global  : 2026-12-09.js      # exists
instance: create .mod.js     # missing
frag    : 2026-12-09.frag
vert    : create .vert
back    : Back to mode selection
```

- Selecting a missing type creates it from the template
- Select `back` or press Esc to return to mode selection

See [frag.md](frag.md) and [vert.md](vert.md) for details on shader modes.

## fuzzy / rg / hybrid / file

| Mode   | Search tool   | Notes                                                                                                     |
| ------ | ------------- | --------------------------------------------------------------------------------------------------------- |
| fuzzy  | ripgrep + fzf | Fuzzy search on contents. Jumps to line.                                                                  |
| rg     | live ripgrep  | Live search (`--smart-case`). Jumps to line and column.                                                   |
| hybrid | rg + fzf      | Live rg results then fuzzy-filtered by fzf (content only). Jumps to line and column. Freezes left fields. |
| file   | fd + fzf      | Search by filename                                                                                        |

- Content search modes open the editor at the matching position
- The first option is `back:` (select it or press Esc to return to mode selection)
- Sketches listed in `.ignore` / `.gitignore` are excluded
- File search order can be set with `fzfSort` in config (`mtime-` = newest first, etc.). Unset / `""` / `"default"` keeps the original `fd` order.
- In hybrid mode, only the first word of the query is passed to ripgrep as the pattern. A space causes ripgrep to filter on the word before the space, after which fzf applies fuzzy matching to the content of those results.

## ast

Structural search for p5.js sketches using [ast-grep](https://ast-grep.github.io/).

Requires `ast-grep` in PATH.

Searches for common p5.js / JavaScript patterns and opens the matching file at the line.

### Pattern categories

| Kind  | Description | Examples                                                                                   |
| ----- | ----------- | ------------------------------------------------------------------------------------------ |
| `fnc` | Functions   | `function foo()`, arrow functions, methods, `p.draw = function`                            |
| `exp` | Exports     | `export function`, `export const`, `export default`                                        |
| `col` | Colors      | `background()`, `fill()`, `stroke()`, `color()`, `colorMode()` (and `p.` versions)         |
| `evt` | Events      | `mousePressed`, `keyPressed`, `mouseWheel`, `touchStarted`, etc. (function and `p.` forms) |
| `shd` | Shaders     | `createShader()`, `loadShader()`, `shader()`                                               |
| `cls` | Classes     | `class Foo`, `class Foo extends Bar`                                                       |
| `ast` | Assets      | `loadImage()`, `loadFont()`, `loadSound()` (and `p.` versions)                             |
| `ins` | Instance    | `new p5()`                                                                                 |

- Results are shown as `[kind] name :file:line`
- For functions and exports, the function/class name is preferred as the display text
- Preview: Ctrl+T to toggle (bat, highlights the matching line)
- Opens the editor at the matching line
- First option is `back:` (select it or press Esc to return to mode selection)

## add

Creates (or opens) a sketch.

- Enter a name. Empty Enter returns to mode selection.
- If the name ends with `.js`, `.mod.js`, `.frag`, or `.vert`, that mode is used
- Otherwise you are asked to choose:

```
global  : create .js
instance: create .mod.js
frag    : create .frag
vert    : create .vert
back    : Back to mode selection
```

- Invalid names (empty base after removing extension) also return to mode selection
- If the file already exists, it is opened

See [frag.md](frag.md) and [vert.md](vert.md) for details on shader modes.

## record

Select one or more sketches (fzf multi-select) and record them sequentially.

- Requires [ffmpeg](https://ffmpeg.org/) in PATH

- Before start you can change fps / total / start / codec / crf / pixelDensity / timeout / maxFail / p5Version / p5Source etc.
- Output goes to `outDir` from config
- Filename includes the sketch name (e.g. `sketchname_20261128_135000.mp4`)
- Format: `vp9` → webm, otherwise mp4
- Temporarily starts a server on `record.port` (does not start if already in use)

**multi-select keybindings**

| Key              | Action                     |
| ---------------- | -------------------------- |
| `Tab`            | Toggle and move down       |
| `Shift+Tab`      | Toggle and move up         |
| `Ctrl+A`         | Select all (current match) |
| `Ctrl+D`         | Deselect all               |
| `Enter`          | Confirm                    |
| `Ctrl+Q` / `Esc` | Cancel                     |

> **About `total` and `start`**
>
> - `total` accepts integer arithmetic expressions (e.g. `60*30`, `1e4`, `1_000`, `0x10`).  
>   The result must be an integer ≥ 1. Division is integer division.
> - `start` advances the sketch by that many frames before recording begins.

> **About `timeout` and `maxFail`**
>
> - `timeout`: overall timeout in minutes (`0` or negative = disabled, default: 60)
> - `maxFail`: max consecutive frame failures before abort (default: 10)

## build

Bundles a sketch into static HTML.

- **Instance mode (`.mod.js`)**: requires [Bun](https://bun.sh) in PATH (bundling + minify). Relative imports are resolved automatically.
- **Global mode (`.js`)**: no Bun required. The file is copied as-is to preserve `setup`/`draw` names and global scope.
  - Dynamic loading such as `loadScript("utils.js")` is **not** resolved. You must copy any additional scripts/assets manually.
- **Assets** (images, videos, fonts, etc.) are **not** copied. Copy them manually, preserving the directory structure.
- Output:
  - default: `index.html` + `bundle.js`
  - `--single`: single `index.html` (sketch inlined)
- Follows `p5Source` / `p5LocalPath` / `p5Version` in config
- `--inline-p5`: also inline p5.js into the HTML

**Opening the result**

| Mode     | Option              | Can open with `file://` (no server)? |
| -------- | ------------------- | ------------------------------------ |
| Global   | any                 | Yes                                  |
| Instance | split / inlined-p5  | No (`type="module"` requires HTTP)   |
| Instance | single / standalone | Yes (sketch is inlined)              |

**CLI examples**

```bash
sketch build path/to/sketch.js
sketch build --single path/to/sketch.mod.js
sketch build --inline-p5 --outdir ./public path/to/sketch.js
```

| Option        | Description                  | Default |
| ------------- | ---------------------------- | ------- |
| `--outdir`    | Output directory             | `dist`  |
| `--single`    | Single HTML (sketch inlined) | false   |
| `--inline-p5` | Inline p5.js into the HTML   | false   |

In interactive mode the default output directory is `sketchDir/dist`.

## sheet

Captures selected frames and generates a contact sheet.

- Requires magick (ImageMagick) in PATH
- Uses the same Chrome settings as recording
- Select one or more sketches with fzf multi-select  
  (Tab / Shift+Tab to toggle, Ctrl+A to select all current matches, Ctrl+D to deselect)
- In the options screen you can view the selected targets (`list`) or go back
- Output: `sketchDir/sheet/sheet-YYYYMMDD_HHMMSS.png`
- Options: frames / pixelDensity / geometry / columns / label / background / fill

**multi-select keybindings**

| Key              | Action                     |
| ---------------- | -------------------------- |
| `Tab`            | Toggle and move down       |
| `Shift+Tab`      | Toggle and move up         |
| `Ctrl+A`         | Select all (current match) |
| `Ctrl+D`         | Deselect all               |
| `Enter`          | Confirm                    |
| `Ctrl+Q` / `Esc` | Cancel                     |

**frames syntax**

- `30` → frame 30
- `1 5` / `1,5` → multiple frames
- `0..10` → 0 ≤ n < 10
- `0..10..2` → with step
- `0..100/5` → divide the range into 5 equal parts

Other notes:

- Empty `columns` → automatic near-square grid
- `geometry` uses ImageMagick’s `-geometry` format
- Partial failures still produce a sheet (summary shown at the end)

## output

Open recorded videos, built HTML, or contact sheets (or their containing folders).

- Shows `record:`, `build:`, `sheet:` folder entries and individual output files
- Multi-select supported
- Selecting a folder entry opens the corresponding directory
- Selecting a file opens it with the system default application
- First option is `back:` (select it or press Esc to return to mode selection)

## config

Opens `~/.config/sketch/config.json` in the editor.

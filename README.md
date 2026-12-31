# sketch

<div align="right">
  <a href="README.ja.md">ja</a> | <b>en</b>
</div>

For writing every day.

A CLI tool for managing and editing p5.js sketches.

![sketch](.github/sketch_social.webp)

## Quick Start

1. Download the appropriate zip from [Releases](https://github.com/yuruyurau/sketch/releases) and put the binary on your PATH.
2. Create `~/.config/sketch/config.json` (minimal example below).
3. Run `sketch`.

```json
{
  "editor": "nvim",
  "sketchDir": "~/Documents/sketches"
}
```

Full reference: [docs/configuration.md](docs/configuration.md)

> [!NOTE]
> The tool will not start if `config.json` is missing.

## Installation

After downloading and extracting the zip.

### Windows

If you see “Windows protected your PC”, click **More info** → **Run anyway**.

Or in PowerShell:

```powershell
Unblock-File -Path .\sketch.exe
```

Then place it in a directory on your PATH.

### macOS

Remove the quarantine attribute and place it in a directory on your PATH:

```bash
xattr -d com.apple.quarantine sketch
mv sketch /usr/local/bin/
```

### Linux

Place it in a directory on your PATH:

```bash
mv sketch /usr/local/bin/
```

## Requirements

| Tool / Environment                                                                                | Purpose                    | Notes                                            |
| ------------------------------------------------------------------------------------------------- | -------------------------- | ------------------------------------------------ |
| [fzf](https://github.com/junegunn/fzf)                                                            | Mode selection & filtering | Interactive filtering                            |
| [fd](https://github.com/sharkdp/fd)                                                               | File listing               | For `file` mode                                  |
| [ripgrep](https://github.com/BurntSushi/ripgrep)                                                  | Content line listing       | For `fuzzy` / `rg` modes                         |
| [ast-grep](https://ast-grep.github.io/)                                                           | Structural search          | For `ast` mode                                   |
| [bat](https://github.com/sharkdp/bat)                                                             | Preview                    | For fzf preview                                  |
| Browser                                                                                           | Preview                    | Any modern browser                               |
| Editor                                                                                            | Editing                    | One of the supported editors (default is `nvim`) |
| [ffmpeg](https://github.com/FFmpeg/FFmpeg)                                                        | Recording                  | For `record` mode                                |
| Chrome / Chromium or [Chrome for Testing](https://github.com/GoogleChromeLabs/chrome-for-testing) | Recording                  | For `record` mode                                |
| [Bun](https://bun.sh)                                                                             | Build                      | For `build` mode                                 |
| [ImageMagick](https://imagemagick.org/)                                                           | Contact sheet              | For `sheet` mode                                 |

<details>
<summary>Homebrew / Scoop / Winget</summary>

**Core tools**

- **macOS (Homebrew)**
  ```bash
  brew install fzf fd ripgrep bat neovim
  ```
- **Windows (Scoop)**
  ```powershell
  scoop install fzf fd ripgrep bat neovim
  ```
- **Windows (Winget)**
  ```powershell
  winget install --id junegunn.fzf --id sharkdp.fd --id BurntSushi.ripgrep.MSVC --id sharkdp.bat --id Neovim.Neovim
  ```

**Optional**

- ffmpeg: `brew install ffmpeg` / `scoop install ffmpeg` / `winget install Gyan.FFmpeg`
- Bun: https://bun.sh
- ImageMagick: `brew install imagemagick` / `scoop install imagemagick` / `winget install ImageMagick.ImageMagick`

</details>

### Supported Editors

- [nvim](https://github.com/neovim/neovim) / [vim](https://github.com/vim/vim) / `vi` / [neovide](https://github.com/neovide/neovide)
- [nano](https://nano-editor.org/) / [micro](https://github.com/zyedidia/micro) / [edit](https://github.com/microsoft/edit)
- [hx / helix](https://github.com/helix-editor/helix)
- [fresh](https://github.com/sinelaw/fresh)
- [zed / zeditor](https://zed.dev)
- [code / code-insiders](https://code.visualstudio.com/)

Zed / VS Code setup: [docs/editors.md](docs/editors.md)

## Usage

On launch you select a mode with fzf.

https://github.com/user-attachments/assets/37e20539-2a49-4cc4-a0ff-eb6a9a268570

| Mode   | Description                                                                     |
| ------ | ------------------------------------------------------------------------------- |
| today  | Open today’s sketch (`.js` / `.mod.js` / `.frag` / `.vert`). Create if missing. |
| fuzzy  | Fuzzy search in sketch contents (jumps to line)                                 |
| rg     | Ripgrep search in sketch contents (jumps to line and column)                    |
| hybrid | rg + fzf hybrid search in contents (jumps to line and column)                   |
| ast    | p5.js structural search with ast-grep (functions, colors, events, etc.)         |
| file   | Search by filename                                                              |
| add    | Create a new sketch (`.js` / `.mod.js` / `.frag` / `.vert`)                     |
| record | Record a sketch (requires ffmpeg)                                               |
| build  | Bundle into static HTML (Bun required for `.mod.js`)                            |
| sheet  | Create a contact sheet (requires ImageMagick)                                   |
| output | Open record / build / sheet outputs (files or folders)                          |
| config | Open config.json                                                                |

See [docs/modes.md](docs/modes.md) for details.

### Sketch types

| Extension | Mode            | Description                                                                                                               |
| --------- | --------------- | ------------------------------------------------------------------------------------------------------------------------- |
| `.js`     | Global          | Classic p5.js global mode. Quick to start, but does not support ES module `import`. See [docs/global.md](docs/global.md). |
| `.mod.js` | Instance        | p5.js instance mode. Supports `import` / `export`. See [docs/instance.md](docs/instance.md).                              |
| `.frag`   | Fragment shader | Pure GLSL fragment shader. See [docs/frag.md](docs/frag.md).                                                              |
| `.vert`   | Point rendering | Vertex shader for GPU point rendering. See [docs/vert.md](docs/vert.md).                                                  |

When creating a sketch with `today` or `add`, you can choose the type.
If the filename already ends with one of the above extensions, that type is used automatically.

### File organization

Most sketches are a single file (`YYYY-MM-DD.js` / `.mod.js` / `.frag` / `.vert`).
The local server roots at the directory of the opened file, so relative paths work for assets and helper scripts in the same folder or subfolders. `../` is blocked.

```
~/Documents/sketches/
├── 2026-11-28.js          ← open this → this dir is root
├── photo.png              ← ./photo.png works
└── project-a/
    ├── main.js            ← open this → project-a/ is root
    └── assets/image.png   ← ./assets/image.png works
```

See [docs/advanced.md](docs/advanced.md) for details.

### Background Server

The normal `sketch` command occupies the terminal. These flags let you control the preview server in the background, which is useful when calling it from a file manager or an editor's external command.

| Flag       | Short | Behavior                                                                                                                     |
| ---------- | ----- | ---------------------------------------------------------------------------------------------------------------------------- |
| `--watch`  | `-w`  | Start the server in the background if it's not running, or switch the current sketch if it is. Opens the browser by default. |
| `--status` | `-s`  | Show whether the server is running and which file it is serving.                                                             |
| `--quit`   | `-q`  | Stop the server.                                                                                                             |

```bash
# Start (or switch)
sketch --watch path/to/sketch.js

# Switch without opening the browser
sketch -w another.mod.js --no-open

sketch --status
sketch -q
```

Examples for editors and file managers:

- [Neovim](docs/editors.md#neovim)
- [Zed](docs/editors.md#zed)
- [VS Code](docs/editors.md#vs-code)
- <details>
  <summary>vifm</summary>

  ```vifm
  command! Sketch       !sketch --watch %"f
  command! SketchStatus !sketch --status %S
  command! SketchQuit   !sketch --quit

  nnoremap ,o :Sketch<cr>
  nnoremap ,q :SketchQuit<cr>
  ```

  </details>

- <details>
  <summary>yazi</summary>

  ```toml
  [[mgr.prepend_keymap]]
  on   = [",", "o"]
  run  = "shell -- sketch --watch %s"
  desc = "sketch"

  [[mgr.prepend_keymap]]
  on   = [",", "q"]
  run  = "shell -- sketch --quit"
  desc = "sketch quit"
  ```

  </details>

### About search

- `file` uses `fd` to list files.
- `fuzzy` uses `ripgrep` to output all lines, then filters with fzf (fuzzy). Jumps to the matching line.
- `rg` uses live `ripgrep` search (`--smart-case`). Jumps to the matching line and column.
- If `.gitignore` (or `.ignore`) exists, it is respected for exclusion (effective even outside a Git repository).
- `file` sorting can be controlled with `fzfSort` in config (`mtime+` / `mtime-` / `name+` / `name-`). Unset, `""`, or `"default"` keeps the original order.
- Preview layout and size can be controlled with `fzfPreviewLayout`, `fzfPreviewSizeFile`, and `fzfPreviewSizeText` in config.

### fzf Search Syntax

fzf uses extended-search mode by default. Space-separated terms are ANDed.

| Input             | Meaning                        | Example                                  |
| ----------------- | ------------------------------ | ---------------------------------------- |
| `foo`             | Fuzzy match                    | `skch` → sketch                          |
| `'foo`            | Exact match (substring)        | `'sket` → lines containing sketch        |
| `'foo'`           | Exact match with word boundary | `'main'` → standalone main               |
| `^foo`            | Prefix match                   | `^src` → starts with src                 |
| `foo$`            | Suffix match                   | `.md$` → ends with .md                   |
| `=foo`            | Exact match for the whole line | `=sketch` → the line is exactly "sketch" |
| `!foo`            | Inverse match (exact)          | `!test` → does not contain test          |
| `!^foo` / `!foo$` | Inverse prefix/suffix          | `!^tmp` → does not start with tmp        |

- `|` is OR. e.g. `^src \| ^lib` or `md$ \| txt$`

See [fzf Search syntax](https://junegunn.github.io/fzf/search-syntax/) for more details.

### ripgrep Search Syntax (rg mode)

In `rg` mode, the query is passed to ripgrep (`--smart-case`).

| Input      | Meaning                                            | Example               |
| ---------- | -------------------------------------------------- | --------------------- |
| `foo`      | Match anywhere (case-insensitive if all lowercase) | `foo` → Foo, foo, FOO |
| `Foo`      | Case-sensitive match                               | `Foo` → Foo only      |
| `foo bar`  | Match the literal string "foo bar" (with space)    |                       |
| `foo\|bar` | OR                                                 |                       |
| `^foo`     | Start of line                                      |                       |
| `foo$`     | End of line                                        |                       |
| `.`        | Any character                                      |                       |

See [ripgrep User Guide](https://github.com/BurntSushi/ripgrep/blob/master/GUIDE.md) for more details.

### fzf Keybindings

| Key                              | Action                                                                  |
| -------------------------------- | ----------------------------------------------------------------------- |
| `Ctrl+J` / `Ctrl+K` or `↑` / `↓` | Move selection                                                          |
| `Enter`                          | Confirm                                                                 |
| `Esc`                            | Cancel (go back one level)                                              |
| `Ctrl+Q`                         | Exit program                                                            |
| `Ctrl+T`                         | Toggle preview (file / fuzzy / rg)                                      |
| `Shift+J` / `Shift+K`            | Scroll preview (file / fuzzy / rg)                                      |
| `Ctrl+L`                         | Cycle preview layout (right / down / up / left / next)                  |
| `Tab` / `Shift+Tab`              | Confirm (file / fuzzy / rg / build) / Toggle selection (record / sheet) |
| `Ctrl+A` / `Ctrl+D`              | Select all / Deselect all (record / sheet)                              |
| `?`                              | Show keybinding help (header)                                           |
| `.`                              | Reset help header                                                       |

### Architecture

```
sketch
├── Interactive mode (fzf)
│   ├── today / add / file / fuzzy / rg / ast
│   │   └── Select file → start server → open editor
│   ├── record
│   │   └── Select file(s) + options → start recording server → chromedp + ffmpeg
│   ├── build
│   │   └── Select file + options → bundle with Bun → write static HTML
│   ├── sheet
│   │   └── Select sketch(es) + frames → capture → ImageMagick contact sheet
│   ├── output
│   │   └── Select record / build / sheet output(s) → open file or folder
│   └── config
│       └── Open config.json
│
└── Server mode (--server / --watch)
    ├── Serve sketch with p5.js wrapper
    ├── Live reload via SSE
    ├── File watching with fsnotify
    └── Switch / status / quit via HTTP endpoints
```

## Further Reading

- [Editor setup](docs/editors.md)
- [Mode details](docs/modes.md)
- [config.json reference](docs/configuration.md)
- [Recording & Contact Sheet](docs/recording.md)
- [Building from source](docs/building.md)
- [Global Mode (.js)](docs/global.md)
- [Instance Mode (.mod.js)](docs/instance.md)
- [Point rendering (.vert)](docs/vert.md)
- [Fragment shader (.frag)](docs/frag.md)

## Related

- [wincols](https://github.com/yuruyurau/wincols)

  Fixes vifm layout on Windows (such as after `sketch --watch`).

- [vid_encode.nu](https://gist.github.com/yuruyurau/e56e2f9bbd9e0a74d7000eabc4975810)  
  A video encoding script for creative coding.  
  High-quality output for X / YouTube.  
  Includes a vifm command example.

## Credits & Acknowledgments

Some shader helpers in this project are adapted from the following open-source libraries:

- **[Twigl](https://github.com/doxas/twigl)** by doxas — Shader utility snippets (`hsv`, `rotate3D`, `fsnoise`, etc.) from [`noise.glsl`](https://github.com/doxas/twigl/blob/master/src/shader_snippet/noise.glsl)
- **[webgl-noise](https://github.com/ashima/webgl-noise)** by Ashima Arts & Stefan Gustavson (MIT License) — Simplex noise functions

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
  "sketchDir": "~/Documents/sketches",
  "outDir": "~/Documents/sketches/record"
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
| [ripgrep](https://github.com/BurntSushi/ripgrep)                                                  | Content line listing       | For `fuzzy` / `exact` modes                      |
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
| fuzzy  | Fuzzy search in sketch contents                                                 |
| exact  | Exact search in sketch contents                                                 |
| file   | Search by filename                                                              |
| add    | Create a new sketch (`.js` / `.mod.js` / `.frag` / `.vert`)                     |
| record | Record a sketch (requires ffmpeg)                                               |
| build  | Bundle into static HTML (Bun required for `.mod.js`)                            |
| sheet  | Create a contact sheet (requires ImageMagick)                                   |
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

<details>
<summary>vifm</summary>

```vifm
command! SketchWatch  !sketch --watch %"f
command! SketchStatus !sketch --status %S
command! SketchQuit   !sketch --quit

nnoremap ,o :FZFrgFile<cr>
```

</details>

<details>
<summary>yazi</summary>

```toml
[[mgr.prepend_keymap]]
on   = "<C-w>"
run  = "shell -- sketch --watch %s"
desc = "Sketch watch"

[[mgr.prepend_keymap]]
on   = "<C-d>"
run  = "shell -- sketch --quit"
desc = "Sketch quit"
```

</details>

<details>
<summary>Neovim</summary>

Add to `ftplugin/javascript.lua` and `ftplugin/glsl.lua`:

```lua
vim.api.nvim_buf_create_user_command(0, "Sketch", function()
  vim.fn.system("sketch --watch " .. vim.fn.shellescape(vim.fn.expand("%")))
end, {})

vim.api.nvim_buf_create_user_command(0, "SketchStatus", function()
  local result = vim.fn.system("sketch --status"):gsub("%s+$", "")
  vim.notify(result, vim.log.levels.INFO)
end, {})

vim.api.nvim_buf_create_user_command(0, "SketchQuit", function()
  vim.fn.system("sketch -q")
end, {})
```

</details>

<details>
<summary>Zed</summary>

Add to `~/.config/zed/tasks.json` (or project `.zed/tasks.json`):

```json
[
  {
    "label": "Sketch Watch",
    "command": "sketch --watch \"$ZED_FILE\"",
    "cwd": "${ZED_WORKTREE_ROOT:~/Documents}",
    "reveal": "never",
    "hide": "always",
    "use_new_terminal": false,
    "allow_concurrent_runs": true
  },
  {
    "label": "Sketch Status",
    "command": "sketch --status",
    "cwd": "${ZED_WORKTREE_ROOT:~/Documents}",
    "reveal": "always",
    "reveal_target": "center",
    "hide": "never",
    "use_new_terminal": false,
    "allow_concurrent_runs": true
  },
  {
    "label": "Sketch Quit",
    "command": "sketch --quit",
    "cwd": "${ZED_WORKTREE_ROOT:~/Documents}",
    "reveal": "never",
    "hide": "always",
    "use_new_terminal": false,
    "allow_concurrent_runs": true
  }
]
```

Run from the Command Palette. For Status, check the output then close the tab manually.

</details>

<details>
<summary>VS Code</summary>

Add to `.vscode/tasks.json` (or create it):

```json
{
  "version": "2.0.0",
  "tasks": [
    {
      "label": "Sketch Watch",
      "type": "shell",
      "command": "sketch --watch \"${file}\"",
      "problemMatcher": [],
      "options": {
        "cwd": "${workspaceFolder}"
      },
      "presentation": {
        "reveal": "never",
        "panel": "shared",
        "close": true,
        "echo": false,
        "showReuseMessage": false
      }
    },
    {
      "label": "Sketch Status",
      "type": "shell",
      "command": "sketch --status",
      "problemMatcher": [],
      "options": {
        "cwd": "${workspaceFolder}"
      },
      "presentation": {
        "reveal": "always",
        "panel": "shared",
        "focus": true,
        "echo": false,
        "showReuseMessage": false,
        "clear": true
      }
    },
    {
      "label": "Sketch Quit",
      "type": "shell",
      "command": "sketch --quit",
      "problemMatcher": [],
      "options": {
        "cwd": "${workspaceFolder}"
      },
      "presentation": {
        "reveal": "never",
        "panel": "shared",
        "close": true,
        "echo": false,
        "showReuseMessage": false
      }
    }
  ]
}
```

</details>

### About search

- `file` uses `fd` to list files.
- `fuzzy` / `exact` use `ripgrep` to output all lines.
- Actual filtering is done by `fzf` in both cases (`exact` uses `--exact` mode).
- If `.gitignore` (or `.ignore`) exists, it is respected for exclusion (effective even outside a Git repository).
- `file` uses `fd` to list files. Sorting can be controlled with `fzfSort` in config (`mtime+` / `mtime-` / `name+` / `name-`). Unset, `""`, or `"default"` keeps the original order.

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
- In exact mode (`--exact`), the default becomes exact match, and prefixing with `'` switches back to fuzzy.

See [fzf Search syntax](https://junegunn.github.io/fzf/search-syntax/) for more details.

### fzf Keybindings

| Key                              | Action                                                                     |
| -------------------------------- | -------------------------------------------------------------------------- |
| `Ctrl+J` / `Ctrl+K` or `↑` / `↓` | Move selection                                                             |
| `Enter`                          | Confirm                                                                    |
| `Esc`                            | Cancel (go back one level)                                                 |
| `Ctrl+Q`                         | Exit program                                                               |
| `Ctrl+T`                         | Toggle preview (file / fuzzy / exact)                                      |
| `Shift+J` / `Shift+K`            | Scroll preview (file / fuzzy / exact)                                      |
| `Tab` / `Shift+Tab`              | Confirm (file / fuzzy / exact / build) / Toggle selection (record / sheet) |
| `Ctrl+A` / `Ctrl+D`              | Select all / Deselect all (record / sheet)                                 |

### Architecture

```
sketch
├── Interactive mode (fzf)
│   ├── today / add / file / fuzzy / exact
│   │   └── Select file → start server → open editor
│   ├── record
│   │   └── Select file(s) + options → start recording server → chromedp + ffmpeg
│   ├── build
│   │   └── Select file + options → bundle with Bun → write static HTML
│   ├── sheet
│   │   └── Select sketch(es) + frames → capture → ImageMagick contact sheet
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

- [vid_encode.nu](https://gist.github.com/yuruyurau/e56e2f9bbd9e0a74d7000eabc4975810)  
  A video encoding script for creative coding.  
  High-quality output for X / YouTube.  
  Includes a vifm command example.

## Credits & Acknowledgments

Some shader helpers in this project are adapted from the following open-source libraries:

- **[Twigl](https://github.com/doxas/twigl)** by doxas — Shader utility snippets (`hsv`, `rotate3D`, `fsnoise`, etc.) from [`noise.glsl`](https://github.com/doxas/twigl/blob/master/src/shader_snippet/noise.glsl)
- **[webgl-noise](https://github.com/ashima/webgl-noise)** by Ashima Arts & Stefan Gustavson (MIT License) — Simplex noise functions

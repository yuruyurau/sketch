# Recording & Contact Sheet

<div align="right">
  <a href="recording.ja.md">ja</a> | <b>en</b>
</div>

## record

Select one or more sketches (fzf multi-select) and record them sequentially as video.

Before recording starts you can override the following values (press Enter to accept the default):

| Option       | Description                    | Notes / Default                                                   |
| ------------ | ------------------------------ | ----------------------------------------------------------------- |
| fps          | Frame rate                     | `60`                                                              |
| total        | Total frames to record         | `300` (arithmetic expressions allowed, e.g. `60*30`). Integer ≥ 1 |
| start        | Starting frame                 | `0` (advances the sketch by this many frames before recording)    |
| codec        | `vp9` or `h264`                | `vp9` (→ webm, otherwise mp4)                                     |
| crf          | Quality (lower = better)       | `14`                                                              |
| pixelDensity | pixelDensity during recording  | `1.0`                                                             |
| timeout      | Overall timeout in minutes     | `60` (`0` or negative = disabled)                                 |
| maxFail      | Max consecutive frame failures | `10`                                                              |
| p5Version    | p5.js version                  | `"2"`                                                             |
| p5Source     | Source of p5.js                | `"auto"`                                                          |

Output directory is `outDir` from config.  
Filename includes the sketch name (e.g. `sketchname_20261128_135000.mp4`)

A temporary server is started on `record.port` (recording will not start if the port is already in use).

**multi-select keybindings**

| Key              | Action                     |
| ---------------- | -------------------------- |
| `Tab`            | Toggle and move down       |
| `Shift+Tab`      | Toggle and move up         |
| `Ctrl+A`         | Select all (current match) |
| `Ctrl+D`         | Deselect all               |
| `Enter`          | Confirm                    |
| `Ctrl+Q` / `Esc` | Cancel                     |

Recording uses the Chrome/Chromium binary specified in `record.browser.path` (required, launched headless).

### total and start

- `total` accepts integer arithmetic expressions (e.g. `60*30`, `1e4`, `1_000`, `0x10`). The result must be an integer ≥ 1. Division is integer division.
- `start` advances the sketch by that many frames before recording begins.

### timeout and maxFail

- `timeout`: overall timeout in minutes. `0` or negative disables it (default: 60).
- `maxFail`: maximum number of consecutive frame capture failures before aborting (default: 10).

## sheet

Captures selected frames from one or more sketches and generates a contact sheet image.

- Requires magick (ImageMagick) in PATH.
- Uses the same Chrome settings as recording.
- Select one or more sketches with fzf multi-select  
  (Tab / Shift+Tab to toggle, Ctrl+A to select all current matches, Ctrl+D to deselect)
- In the options screen you can view the selected targets (`list`) or go back
- Output: `sketchDir/sheet/sheet-YYYYMMDD_HHMMSS.png`.

**multi-select keybindings**

| Key              | Action                     |
| ---------------- | -------------------------- |
| `Tab`            | Toggle and move down       |
| `Shift+Tab`      | Toggle and move up         |
| `Ctrl+A`         | Select all (current match) |
| `Ctrl+D`         | Deselect all               |
| `Enter`          | Confirm                    |
| `Ctrl+Q` / `Esc` | Cancel                     |

### Options

| Option       | Description                      |
| ------------ | -------------------------------- |
| frames       | Frames to capture                |
| pixelDensity | pixelDensity for capture         |
| geometry     | ImageMagick `-geometry` format   |
| columns      | Number of columns (empty = auto) |
| label        | Whether to show labels           |
| background   | Background color                 |
| fill         | Fill color                       |

### frames syntax

- `30` → frame 30
- `1 5` / `1,5` → multiple frames
- `0..10` → 0 ≤ n < 10
- `0..10..2` → with step
- `0..100/5` → divide the range into 5 equal parts

### Notes

- Empty `columns` → automatic near-square grid.
- Sketches listed in `.ignore` or `.gitignore` are excluded.
- Partial failures still produce a sheet; a summary of successful captures is shown at the end.

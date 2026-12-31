# sketch

<div align="right">
  <b>ja</b> | <a href="README.md">en</a>
</div>

日常的に書くために。

p5.js のスケッチを管理・編集するための CLI ツール。

![sketch](.github/sketch_social.webp)

## Quick Start

1. [Releases](https://github.com/yuruyurau/sketch/releases) から環境に合った zip をダウンロードし、バイナリを PATH の通った場所に置く
2. `~/.config/sketch/config.json` を作成する（最小限の例は下）
3. `sketch` を実行する

```json
{
  "editor": "nvim",
  "sketchDir": "~/Documents/sketches"
}
```

詳細は [docs/configuration.ja.md](docs/configuration.ja.md) を参照。

> [!NOTE]
> `config.json` が存在しない場合は起動しません。初回は必ず作成してください。

## インストール手順

ダウンロードして zip を展開後。

### Windows

「Windows によって PC が保護されました」と表示された場合は **詳細情報** → **実行** をクリック。

または PowerShell で:

```powershell
Unblock-File -Path .\sketch.exe
```

その後、PATH の通った場所へ配置します。

### macOS

隔離属性を解除して、PATH の通った場所へ配置します。

```bash
xattr -d com.apple.quarantine sketch
mv sketch /usr/local/bin/
```

### Linux

PATH の通った場所へ配置します。

```bash
mv sketch /usr/local/bin/
```

## 必要環境

| ツール / 環境                                                                                         | 用途                 | 備考                                          |
| ----------------------------------------------------------------------------------------------------- | -------------------- | --------------------------------------------- |
| [fzf](https://github.com/junegunn/fzf)                                                                | モード選択・絞り込み | インタラクティブな絞り込み                    |
| [fd](https://github.com/sharkdp/fd)                                                                   | ファイル一覧取得     | `file` モード用                               |
| [ripgrep](https://github.com/BurntSushi/ripgrep)                                                      | 内容の行一覧取得     | `fuzzy` / `rg` モード用                       |
| [ast-grep](https://ast-grep.github.io/)                                                               | 構造検索             | `ast` モード用                                |
| [bat](https://github.com/sharkdp/bat)                                                                 | プレビュー           | fzf の preview 用                             |
| ブラウザ                                                                                              | プレビュー           | 任意のモダンブラウザ                          |
| エディタ                                                                                              | 編集                 | 対応エディタのいずれか（デフォルトは `nvim`） |
| [ffmpeg](https://github.com/FFmpeg/FFmpeg)                                                            | 録画                 | `record` モード用                             |
| Chrome / Chromium または [Chrome for Testing](https://github.com/GoogleChromeLabs/chrome-for-testing) | 録画                 | `record` モード用                             |
| [Bun](https://bun.sh)                                                                                 | ビルド               | `build` モード用                              |
| [ImageMagick](https://imagemagick.org/)                                                               | コンタクトシート     | `sheet` モード用                              |

<details>
<summary>Homebrew / Scoop / Winget</summary>

**コアツール**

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

**オプション**

- ffmpeg: `brew install ffmpeg` / `scoop install ffmpeg` / `winget install Gyan.FFmpeg`
- Bun: https://bun.sh
- ImageMagick: `brew install imagemagick` / `scoop install imagemagick` / `winget install ImageMagick.ImageMagick`

</details>

### 対応エディタ

- [nvim](https://github.com/neovim/neovim) / [vim](https://github.com/vim/vim) / `vi` / [neovide](https://github.com/neovide/neovide)
- [nano](https://nano-editor.org/) / [micro](https://github.com/zyedidia/micro) / [edit](https://github.com/microsoft/edit)
- [hx / helix](https://github.com/helix-editor/helix)
- [fresh](https://github.com/sinelaw/fresh)
- [zed / zeditor](https://zed.dev)
- [code / code-insiders](https://code.visualstudio.com/)

Zed / VS Code の連携設定は [docs/editors.ja.md](docs/editors.ja.md) を参照。

## 使い方

起動後、fzf でモードを選択します。

https://github.com/user-attachments/assets/37e20539-2a49-4cc4-a0ff-eb6a9a268570

| Mode   | 説明                                                                        |
| ------ | --------------------------------------------------------------------------- |
| today  | 今日のスケッチを開く（`.js` / `.mod.js` / `.frag` / `.vert`。なければ作成） |
| fuzzy  | スケッチ内容をあいまい検索（行にジャンプ）                                  |
| rg     | スケッチ内容をripgrep検索（行と列にジャンプ）                               |
| hybrid | スケッチ内容をrg+fzfハイブリッド検索（行と列にジャンプ）                    |
| file   | ファイル名で検索                                                            |
| ast    | p5.js の構造検索（ast-grep。関数・色・イベントなど）                        |
| add    | 新しいスケッチを作成（`.js` / `.mod.js` / `.frag` / `.vert`）               |
| record | スケッチを録画（ffmpeg が必要）                                             |
| build  | 静的 HTML にバンドル（`.mod.js` は Bun が必要）                             |
| sheet  | コンタクトシートを作成（ImageMagick が必要）                                |
| output | record / build / sheet の出力を開く（ファイルまたはフォルダ）               |
| config | config.json を開く                                                          |

詳細は [docs/modes.ja.md](docs/modes.ja.md) を参照。

### スケッチの種類

| 拡張子    | モード          | 説明                                                                                                                            |
| --------- | --------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| `.js`     | Global          | 従来の p5.js グローバルモード。詳細は [docs/global.ja.md](docs/global.ja.md)。                                                  |
| `.mod.js` | Instance        | p5.js のインスタンスモード。`import` / `export` によるモジュール分割が可能。詳細は [docs/instance.ja.md](docs/instance.ja.md)。 |
| `.frag`   | Fragment shader | 純粋な GLSL フラグメントシェーダ。詳細は [docs/frag.ja.md](docs/frag.ja.md)。                                                   |
| `.vert`   | Point rendering | ポイント描画用の頂点シェーダー。詳細は [docs/vert.ja.md](docs/vert.ja.md)。                                                     |

`today` や `add` でスケッチを作るときに種類を選べます。
ファイル名がすでに上記の拡張子で終わっている場合は、その種類が自動で使われます。

### ファイルの置き方

普段は **1ファイル**（`YYYY-MM-DD.js` / `.mod.js` / `.frag` / `.vert`）で管理します。
サーバーのルートは開いたファイルがあるディレクトリになるので、同じ階層やサブフォルダにあるアセット・補助スクリプトは相対パスで読めます。`../` はブロックされます。

```
~/Documents/sketches/
├── 2026-11-28.js          ← これを開くとこのディレクトリがルート
├── photo.png              ← ./photo.png で読める
└── project-a/
    ├── main.js            ← これを開くと project-a/ がルート
    └── assets/image.png   ← ./assets/image.png で読める
```

詳細は [docs/advanced.ja.md](docs/advanced.ja.md) を参照。

### バックグラウンドサーバー

通常の `sketch` はターミナルを占有しますが、以下のフラグを使うとサーバーをバックグラウンドで動かせます。  
ファイルマネージャやエディタの外部コマンドから呼び出すときなどに便利です。

| フラグ     | 短縮 | 動作                                                                                                                 |
| ---------- | ---- | -------------------------------------------------------------------------------------------------------------------- |
| `--watch`  | `-w` | サーバーが止まっていればバックグラウンドで起動、動いていればスケッチを切り替えます。デフォルトでブラウザを開きます。 |
| `--status` | `-s` | サーバーが動いているか、どのファイルを見ているかを表示します。                                                       |
| `--quit`   | `-q` | サーバーを停止します。                                                                                               |

```bash
# 起動（または切り替え）
sketch --watch path/to/sketch.js

# ブラウザを開かずに切り替え
sketch -w another.mod.js --no-open

sketch --status
sketch -q
```

エディタ・ファイルマネージャからの呼び出し例:

- [Neovim](docs/editors.ja.md#neovim)
- [Zed](docs/editors.ja.md#zed)
- [VS Code](docs/editors.ja.md#vs-code)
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

### 検索について

- `file` は `fd` でファイルを列挙します。
- `fuzzy` は `ripgrep` で全行を出力し、fzf で曖昧検索します。マッチした行にジャンプします。
- `rg` は `ripgrep` によるリアルタイム検索です（`--smart-case`）。マッチした行と列にジャンプします。
- `.gitignore`（または `.ignore`）がある場合は除外に使われます（Git リポジトリ外でも有効）。
- `file` の並び順は config の `fzfSort` で指定できます（`mtime+` / `mtime-` / `name+` / `name-`）。未指定 / `""` / `"default"` は従来通りです。
- プレビューのレイアウトとサイズは config の `fzfPreviewLayout` / `fzfPreviewSizeFile` / `fzfPreviewSizeText` で指定できます。

### fzf の検索構文

fzf はデフォルトで拡張検索モードです。スペース区切りは AND になります。

| 入力              | 意味                   | 例                                 |
| ----------------- | ---------------------- | ---------------------------------- |
| `foo`             | ファジーマッチ         | `skch` → sketch                    |
| `'foo`            | 完全一致（部分文字列） | `'sket` → sketch を含む行          |
| `'foo'`           | 単語境界での完全一致   | `'main'` → 独立した main           |
| `^foo`            | 前方一致               | `^src` → src で始まる              |
| `foo$`            | 後方一致               | `.md$` → .md で終わる              |
| `=foo`            | 行全体の完全一致       | `=sketch` → 行が完全に sketch だけ |
| `!foo`            | 除外                   | `!test` → test を含まない          |
| `!^foo` / `!foo$` | 前方/後方の除外        | `!^tmp` → tmp で始まらない         |

- `|` は OR。例: `^src \| ^lib` や `md$ \| txt$`

詳しくは [fzf Search syntax](https://junegunn.github.io/fzf/search-syntax/) を参照。

### ripgrep の検索構文（rg モード）

`rg` モードではクエリが ripgrep に渡されます（`--smart-case`）。

| 入力       | 意味                                               | 例                    |
| ---------- | -------------------------------------------------- | --------------------- |
| `foo`      | どこでもマッチ（すべて小文字なら大文字小文字無視） | `foo` → Foo, foo, FOO |
| `Foo`      | 大文字小文字を区別                                 | `Foo` → Foo のみ      |
| `foo bar`  | 「foo bar」（スペースを含む文字列）を探す          |                       |
| `foo\|bar` | OR                                                 |                       |
| `^foo`     | 行頭                                               |                       |
| `foo$`     | 行末                                               |                       |
| `.`        | 任意の1文字                                        |                       |

詳細は [ripgrep User Guide](https://github.com/BurntSushi/ripgrep/blob/master/GUIDE.md) を参照。

### fzf のキー操作

| キー                                 | 動作                                                                 |
| ------------------------------------ | -------------------------------------------------------------------- |
| `Ctrl+J` / `Ctrl+K` または `↑` / `↓` | 選択を移動                                                           |
| `Enter`                              | 決定                                                                 |
| `Esc`                                | キャンセル（1段階戻る）                                              |
| `Ctrl+Q`                             | プログラム終了                                                       |
| `Ctrl+T`                             | プレビューの表示/非表示（file / fuzzy / rg）                         |
| `Shift+J` / `Shift+K`                | プレビューをスクロール（file / fuzzy / rg）                          |
| `Ctrl+L`                             | プレビューレイアウトを切り替え（right / down / up / left / next）    |
| `Tab` / `Shift+Tab`                  | 決定（file / fuzzy / rg / build） / 選択の切り替え（record / sheet） |
| `Ctrl+A` / `Ctrl+D`                  | 全選択 / 全解除（record / sheet）                                    |
| `?`                                  | キー操作のヘルプを表示（ヘッダー）                                   |
| `.`                                  | ヘルプヘッダーを元に戻す                                             |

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

## 詳細ドキュメント

- [エディタ設定](docs/editors.ja.md)
- [モード詳細](docs/modes.ja.md)
- [config.json リファレンス](docs/configuration.ja.md)
- [録画・コンタクトシート](docs/recording.ja.md)
- [ソースからのビルド](docs/building.ja.md)
- [グローバルモード (.js)](docs/global.ja.md)
- [インスタンスモード (.mod.js)](docs/instance.ja.md)
- [フラグメントシェーダー (.frag)](docs/frag.ja.md)
- [点描画 (.vert)](docs/vert.ja.md)

## Related

- [wincols](https://github.com/yuruyurau/wincols)

  Windows で vifm のレイアウト崩れ対策 (`sketch --watch` の実行後など)。

- [vid_encode.nu](https://gist.github.com/yuruyurau/e56e2f9bbd9e0a74d7000eabc4975810)  
  creative coding向けの動画encodeスクリプト。  
  X / YouTube用に高品質で書き出せます。  
  vifmのコマンド例も記載しています。

## Credits & Acknowledgments

シェーダー関数の一部は、以下のオープンソースライブラリを参考にしています。公開してくださっている作者の皆様に感謝いたします。

- **[Twigl](https://github.com/doxas/twigl)** by doxas — シェーダユーティリティスニペット（`hsv`、`rotate3D`、`fsnoise` など）。参照元: [`noise.glsl`](https://github.com/doxas/twigl/blob/master/src/shader_snippet/noise.glsl)
- **[webgl-noise](https://github.com/ashima/webgl-noise)** by Ashima Arts & Stefan Gustavson (MIT License) — Simplex noise functions

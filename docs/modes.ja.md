# モード詳細

<div align="right">
  <b>ja</b> | <a href="modes.md">en</a>
</div>

起動後、fzf でモードを選択します。

| Mode                               | 説明                                                                        |
| ---------------------------------- | --------------------------------------------------------------------------- |
| [today](#today)                    | 今日のスケッチを開く（`.js` / `.mod.js` / `.frag` / `.vert`。なければ作成） |
| [fuzzy](#fuzzy--rg--file)          | スケッチ内容をあいまい検索（行にジャンプ）                                  |
| [rg](#fuzzy--rg--file)             | スケッチ内容をripgrep検索（行と列にジャンプ）                               |
| [hybrid](#fuzzy--rg--hybrid--file) | スケッチ内容をrg+fzfハイブリッド検索（行と列にジャンプ）                    |
| [file](#fuzzy--rg--file)           | ファイル名で検索                                                            |
| [add](#add)                        | 新しいスケッチを作成（`.js` / `.mod.js` / `.frag` / `.vert`）               |
| [record](#record)                  | スケッチを録画（ffmpeg が必要）                                             |
| [build](#build)                    | 静的 HTML にバンドル（`.mod.js` は Bun が必要）                             |
| [sheet](#sheet)                    | コンタクトシートを作成（ImageMagick が必要）                                |
| [output](#output)                  | record / build / sheet の出力を開く（ファイルまたはフォルダ）               |
| [config](#config)                  | config.json を開く                                                          |

## 共通の動作

スケッチを開くモードの多くは以下を共通で行います：

- **エディタ**: `config.json` で設定したもの（デフォルト: `nvim`）
- **サーバー**: ローカルサーバーを起動（エディタ終了後に停止）。  
  ポートが使用中の場合は「エディタのみ開くか」確認する
- **プレビュー**（検索モード）: `Ctrl+T` で表示/非表示、`Shift+J` / `Shift+K` でスクロール

## today

今日のスケッチ（`YYYY-MM-DD.js` / `.mod.js` / `.frag` / `.vert`）を開く。

常に4種類を表示する：

```
global  : 2026-12-09.js      # 存在する場合
instance: create .mod.js     # 存在しない場合
frag    : 2026-12-09.frag
vert    : create .vert
back    : モード選択に戻る
```

- 存在しないものを選ぶとテンプレートから作成する
- `back` を選ぶか Esc でモード選択に戻る

フラグメントシェーダ / ポイント描画の詳細は [frag.ja.md](frag.ja.md) / [vert.ja.md](vert.ja.md) を参照。

## fuzzy / rg / hybrid / file

| モード | 検索ツール    | 備考                                                                                                    |
| ------ | ------------- | ------------------------------------------------------------------------------------------------------- |
| fuzzy  | ripgrep + fzf | 内容をあいまい検索。行にジャンプする。                                                                  |
| rg     | live ripgrep  | リアルタイム検索（`--smart-case`）。行と列にジャンプする。                                              |
| hybrid | rg + fzf      | rg の結果を fzf で内容部分のみあいまい絞り込み。左の `file:line:col` を固定表示。行と列にジャンプする。 |
| file   | fd + fzf      | ファイル名で検索                                                                                        |

- 内容検索ではマッチした位置にカーソルを置いて開く
- リストの先頭に `back:` があります（選択するか Esc でモード選択に戻る）
- `.ignore` / `.gitignore` に書かれたスケッチは除外されます
- file 検索の並び順は config の `fzfSort` で指定できます（`mtime-` が新しい順など）。未指定 / `""` / `"default"` は `fd` の出力順です。
- hybrid モードでは、クエリの最初の単語だけが ripgrep のパターンとして使われます。空白を入れると、空白より前の単語で ripgrep が候補を絞り、その結果に対して fzf が内容部分を fuzzy マッチします。

## ast

[ast-grep](https://ast-grep.github.io/) を使った p5.js スケッチの構造検索。

`ast-grep` が PATH に必要です。

よく使う p5.js / JavaScript のパターンを検索し、該当ファイルの行にジャンプします。

### パターンの種類

| 種類  | 説明         | 例                                                                                            |
| ----- | ------------ | --------------------------------------------------------------------------------------------- |
| `fnc` | 関数         | `function foo()`, アロー関数, メソッド, `p.draw = function`                                   |
| `exp` | export       | `export function`, `export const`, `export default`                                           |
| `col` | 色           | `background()`, `fill()`, `stroke()`, `color()`, `colorMode()`（`p.` 付きも含む）             |
| `evt` | イベント     | `mousePressed`, `keyPressed`, `mouseWheel`, `touchStarted` など（関数定義と `p.` 代入の両方） |
| `shd` | シェーダ     | `createShader()`, `loadShader()`, `shader()`                                                  |
| `cls` | クラス       | `class Foo`, `class Foo extends Bar`                                                          |
| `ast` | アセット     | `loadImage()`, `loadFont()`, `loadSound()`（`p.` 付きも含む）                                 |
| `ins` | インスタンス | `new p5()`                                                                                    |

- 結果は `[種類] 名前 :ファイル:行` の形式で表示
- 関数と export は可能な限り関数名/クラス名を表示
- プレビュー: Ctrl+T でトグル（bat、該当行をハイライト）
- 該当行でエディタを開く
- 最初の項目は `back:`（選択するか Esc でモード選択に戻る）

## add

新しいスケッチを作成（または既存を開く）。

- 名前を入力。空Enterでモード選択に戻る
- 名前が `.js` / `.mod.js` / `.frag` / `.vert` で終わる場合はそのモードを使う
- そうでなければ以下を選択する：

```
global  : create .js
instance: create .mod.js
frag    : create .frag
vert    : create .vert
back    : モード選択に戻る
```

- 拡張子を除いた名前が空になる場合もモード選択に戻る
- すでに存在する場合はそのまま開く

フラグメントシェーダ / ポイント描画の詳細は [frag.ja.md](frag.ja.md) / [vert.ja.md](vert.ja.md) を参照。

## record

スケッチを選んで録画します。

- PATH に [ffmpeg](https://ffmpeg.org/) が必要です

- 開始前に fps / total / start / codec / crf / pixelDensity / timeout / maxFail / p5Version / p5Source などを変更可能
- 出力先は config の `outDir`
- ファイル名にスケッチ名が含まれます（例: `sketchname_20261128_135000.mp4`）
- 形式: `vp9` → webm、それ以外は mp4
- `record.port` で一時的にサーバーを起動（使用中なら開始しない）

**multi-select のキー操作**

| キー             | 動作                   |
| ---------------- | ---------------------- |
| `Tab`            | トグルして下へ移動     |
| `Shift+Tab`      | トグルして上へ移動     |
| `Ctrl+A`         | 全選択（現在のマッチ） |
| `Ctrl+D`         | 全解除                 |
| `Enter`          | 確定                   |
| `Ctrl+Q` / `Esc` | キャンセル             |

> **`total` と `start` について**
>
> - `total` は整数の計算式を入力可能（例: `60*30`, `1e4`, `1_000`, `0x10`）。  
>   結果は 1 以上の整数である必要がある。除算は整数除算。
> - `start` は録画開始前にそのフレーム数だけスケッチを進める

> **`timeout` と `maxFail` について**
>
> - `timeout`: 全体のタイムアウト（分）。`0` または負で無効（デフォルト: 60）
> - `maxFail`: 連続フレーム取得失敗の許容回数（デフォルト: 10）

## build

スケッチを静的 HTML にバンドルします。

- **Instance モード (`.mod.js`)**: PATH に [Bun](https://bun.sh) が必要です（バンドル + minify）。相対 import は自動で解決されます。
- **Global モード (`.js`)**: Bun は不要です。`setup`/`draw` の名前とグローバルスコープを保つため、そのままコピーします。
  - `loadScript("utils.js")` のような動的読み込みは**自動解決されません**。追加のスクリプトやアセットは手動でコピーしてください。
- **アセット**（画像・動画・フォントなど）は**コピーされません**。ディレクトリ構造を保ったまま手動でコピーしてください。
- 出力:
  - デフォルト: `index.html` + `bundle.js`
  - `--single`: 単一の `index.html`（スケッチをインライン）
- config の `p5Source` / `p5LocalPath` / `p5Version` に従います。
- `--inline-p5`: p5.js も HTML にインラインします。

**開くときの注意**

| モード   | オプション          | `file://` で開ける（サーバー不要）？       |
| -------- | ------------------- | ------------------------------------------ |
| Global   | すべて              | 開けます                                   |
| Instance | split / inlined-p5  | 開けません（`type="module"` は HTTP 必須） |
| Instance | single / standalone | 開けます（スケッチがインライン）           |

**CLI 例**

```bash
sketch build path/to/sketch.js
sketch build --single path/to/sketch.mod.js
sketch build --inline-p5 --outdir ./public path/to/sketch.js
```

| オプション    | 説明                              | デフォルト |
| ------------- | --------------------------------- | ---------- |
| `--outdir`    | 出力ディレクトリ                  | `dist`     |
| `--single`    | 単一 HTML（スケッチをインライン） | false      |
| `--inline-p5` | p5.js も HTML にインライン        | false      |

対話モードでのデフォルト出力先は `sketchDir/dist` です。

## sheet

指定フレームをキャプチャしてコンタクトシートを生成します。

- PATH に magick （ImageMagick）が必要
- 録画と同じ Chrome 設定を使用
- fzf の multi-select でスケッチを1つ以上選択  
  （Tab / Shift+Tab でトグル、Ctrl+A で現在のマッチを全選択、Ctrl+D で全解除）
- オプション画面で対象一覧（`list`）を確認したり、戻ったりできる
- 出力先: `sketchDir/sheet/sheet-YYYYMMDD_HHMMSS.png`
- オプション: frames / pixelDensity / geometry / columns / label / background / fill

**multi-select のキー操作**

| キー             | 動作                   |
| ---------------- | ---------------------- |
| `Tab`            | トグルして下へ移動     |
| `Shift+Tab`      | トグルして上へ移動     |
| `Ctrl+A`         | 全選択（現在のマッチ） |
| `Ctrl+D`         | 全解除                 |
| `Enter`          | 確定                   |
| `Ctrl+Q` / `Esc` | キャンセル             |

**frames の記法**

- `30` → フレーム 30
- `1 5` / `1,5` → 複数指定
- `0..10` → 0 以上 10 未満
- `0..10..2` → ステップ指定
- `0..100/5` → 範囲を 5 等分

その他:

- `columns` が空の場合 → 自動で正方形に近いレイアウト
- `geometry` は ImageMagick の `-geometry` 形式
- 一部失敗しても可能な限りシートを作成（最後に成功枚数を表示）

## output

録画した動画、ビルドした HTML、コンタクトシート（またはそのフォルダ）を開く。

- `record:` / `build:` / `sheet:` のフォルダ項目と、個別の出力ファイルを表示
- 複数選択可能
- フォルダ項目を選ぶと対応するディレクトリを開く
- ファイルを選ぶとシステムのデフォルトアプリで開く
- 最初の項目は `back:`（選択するか Esc でモード選択に戻る）

## config

`~/.config/sketch/config.json` をエディタで開く。

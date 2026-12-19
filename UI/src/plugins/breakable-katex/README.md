# KaTeX の長文折り返し

取り込み元は [KaTeX_spliter の 904101b](https://github.com/n-and-n3/KaTeX_spliter/tree/904101b4fb97cd020d24f9dfb49399fc0ae81540) です。

boQete では既定の貪欲法を使います。各行に収まる最後の改行可能な位置まで文字を詰めます。
句読点や括弧の禁則、結合文字、TeX の合字を考慮し、単語の途中でも改行します。
計測後に改行位置を探す処理は、書記素数を n として O(n) です。
単語の境界を優先する DP は、オプションで `strategy: 'dp'` を指定した場合だけ使われます。

`src/lib/markdown.ts` が KaTeX の後に `breakableKatexPlugin` を登録します。
`src/lib/MarkdownContent.vue` は対象の式を含む要素で、描画後、サイズ変更時、フォントの読み込み完了時に `layoutBreakableKatex` を呼びます。
スタイルは `src/main.ts` で読み込みます。

- `index.ts` が markdown-it のインライン数式レンダラーに接続します。
- `text.ts` が装飾を解析し、各行に必要な TeX を復元します。
- `measure.ts` がブラウザで文字と枠の幅を計測します。
- `breaks.ts` が改行できる位置を判定し、行の区切りを決めます。
- `layout.ts` が計測結果を再利用し、描画した各行が幅に収まるか検証します。
- `style.css` が分割した行の表示と、分割できない場合の横スクロールを制御します。

対象は色、枠、サイズなどで装飾された文章です。複数の装飾が並ぶ文章にも対応します。
通常の数式は元の KaTeX 表示を保ちます。512 書記素を超える文章や分割できない式は、幅を超える場合に横スクロールで読めます。

## 更新方法

開発とテストは [KaTeX_spliter](https://github.com/n-and-n3/KaTeX_spliter) で行います。
両リポジトリが同じ親ディレクトリにある場合は、`KaTeX_spliter` で `npm test` が通ったら次のコマンドで反映し、冒頭のコミットを更新します。

```sh
cp src/*.ts style.css LICENSE ../h26w_02/UI/src/plugins/breakable-katex/
```

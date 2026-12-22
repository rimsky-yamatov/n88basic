# n88basic

Windows / Linux で動く N88-BASIC 風インタプリタ(Go + [Ebitengine](https://ebitengine.org/))。

## ビルド

Go 1.24 以降が必要です。

```sh
go build .                 # Windows はこれだけ
./build.sh                 # Linux と Windows の両方を dist/ へ
```

Linux ではビルドに開発パッケージが必要です(Debian/Ubuntu):

```sh
sudo apt install gcc libgl1-mesa-dev libxcursor-dev libxi-dev libxinerama-dev \
  libxrandr-dev libxxf86vm-dev libasound2-dev pkg-config
```

## 使い方

```sh
n88basic [-scale 2] [-run] [プログラム.bas]
```

- 行番号を付けて入力すると記憶、番号なしはすぐ実行
- 画面上のどの行でもカーソルで直して Enter で反映
- 番号だけ入力するとその行を削除
- ESC / Ctrl+C / Pause: 実行中断(`CONT` で再開)
- F1〜F10: ファンクションキー、Shift+Home: 画面消去
- F11: ローマ字カナ入力の切り替え

命令一覧と実機との違いは [docs/reference.md](docs/reference.md) を参照してください。

## サンプル

`examples/` に `tetris.bas`、`snake.bas`、`demo.bas` などがあります。

```sh
n88basic -run examples/tetris.bas
```

ゲーム中に A キーで自動プレイ、Q キーで終了します。

## ライセンス表記

内蔵フォントは GNU Unifont のサブセットです(`basic/font/LICENSE.unifont`)。

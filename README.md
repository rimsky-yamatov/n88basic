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

# 一键打乱桌面

```bash
CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-H windowsgui -s -w" -o dist/shuffle_desktop.
exe main.go && upx --best --lzma dist/shuffle_desktop.exe
```

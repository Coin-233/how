假水印

```bash
CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-H windowsgui -s -w" -o dist/windows_watermark.exe main.go && upx --best --lzma dist/windows_watermark.exe
```

`-q` 静默启动

`-t -s` 设置文本

```bash
./windows_watermark.exe -q -t "主标题" -s "副标题"
```
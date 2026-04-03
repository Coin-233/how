package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	gdi32  = syscall.NewLazyDLL("gdi32.dll")

	registerClassExW           = user32.NewProc("RegisterClassExW")
	createWindowExW            = user32.NewProc("CreateWindowExW")
	defWindowProcW             = user32.NewProc("DefWindowProcW")
	getMessageW                = user32.NewProc("GetMessageW")
	translateMessage           = user32.NewProc("TranslateMessage")
	dispatchMessageW           = user32.NewProc("DispatchMessageW")
	setLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes")
	beginPaint                 = user32.NewProc("BeginPaint")
	endPaint                   = user32.NewProc("EndPaint")
	drawTextW                  = user32.NewProc("DrawTextW")
	getSystemMetrics           = user32.NewProc("GetSystemMetrics")
	postQuitMessage            = user32.NewProc("PostQuitMessage")

	createSolidBrush = gdi32.NewProc("CreateSolidBrush")
	setBkMode        = gdi32.NewProc("SetBkMode")
	setTextColor     = gdi32.NewProc("SetTextColor")
	createFontW      = gdi32.NewProc("CreateFontW")
	selectObject     = gdi32.NewProc("SelectObject")
	deleteObject     = gdi32.NewProc("DeleteObject")
)

var (
	gTitle string
	gSub   string
)

type WNDCLASSEX struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  uintptr
	LpszClassName uintptr
	HIconSm       uintptr
}

type RECT struct{ Left, Top, Right, Bottom int32 }

func strPtr(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	return uintptr(unsafe.Pointer(p))
}

func wndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case 0x000F:
		var ps [128]byte
		hdc, _, _ := beginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

		setBkMode.Call(hdc, 1)
		setTextColor.Call(hdc, 0xFFFFFF)

		fontSize1 := int32(-28)
		hFont1, _, _ := createFontW.Call(
			uintptr(fontSize1), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 4, 0, strPtr("Microsoft YaHei"),
		)
		oldFont, _, _ := selectObject.Call(hdc, hFont1)

		tr := RECT{0, 0, 350, 40}
		drawTextW.Call(hdc, strPtr(gTitle), ^uintptr(0), uintptr(unsafe.Pointer(&tr)), 0x20)

		fontSize2 := int32(-18)
		hFont2, _, _ := createFontW.Call(
			uintptr(fontSize2), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 4, 0, strPtr("Microsoft YaHei"),
		)
		selectObject.Call(hdc, hFont2)

		sr := RECT{0, 40, 350, 80}
		drawTextW.Call(hdc, strPtr(gSub), ^uintptr(0), uintptr(unsafe.Pointer(&sr)), 0x10)

		selectObject.Call(hdc, oldFont)
		deleteObject.Call(hFont1)
		deleteObject.Call(hFont2)

		endPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 0x0002:
		postQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := defWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

func askSettings(defT, defS string) (string, string) {
	psCode := fmt.Sprintf(`Add-Type -AssemblyName System.Windows.Forms; [Console]::OutputEncoding = [System.Text.Encoding]::UTF8; $f = New-Object System.Windows.Forms.Form; $f.Text = '水印设置'; $f.Size = New-Object System.Drawing.Size(320,180); $f.StartPosition = 'CenterScreen'; $f.FormBorderStyle = 'FixedDialog'; $f.MaximizeBox = $false; $f.MinimizeBox = $false; $l1 = New-Object System.Windows.Forms.Label; $l1.Text = '主标题:'; $l1.Location = New-Object System.Drawing.Point(10,15); $l1.AutoSize = $true; $f.Controls.Add($l1); $t1 = New-Object System.Windows.Forms.TextBox; $t1.Text = '%s'; $t1.Location = New-Object System.Drawing.Point(10,35); $t1.Width = 280; $f.Controls.Add($t1); $l2 = New-Object System.Windows.Forms.Label; $l2.Text = '副标题:'; $l2.Location = New-Object System.Drawing.Point(10,65); $l2.AutoSize = $true; $f.Controls.Add($l2); $t2 = New-Object System.Windows.Forms.TextBox; $t2.Text = '%s'; $t2.Location = New-Object System.Drawing.Point(10,85); $t2.Width = 280; $f.Controls.Add($t2); $b = New-Object System.Windows.Forms.Button; $b.Text = '确定'; $b.Location = New-Object System.Drawing.Point(100,115); $b.Add_Click({$f.DialogResult = [System.Windows.Forms.DialogResult]::OK; $f.Close()}); $f.Controls.Add($b); if ($f.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) { Write-Output ($t1.Text + '|#|' + $t2.Text) }`, defT, defS)
	
	out, _ := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", psCode).Output()
	res := strings.TrimSpace(string(out))
	if res == "" {
		return defT, defS
	}
	parts := strings.Split(res, "|#|")
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return defT, defS
}

func main() {
	t := flag.String("t", "已激活 Windows", "")
	s := flag.String("s", "转到“设置”以取消激活 Windows。", "")
	q := flag.Bool("q", false, "")
	flag.Parse()

	gTitle = *t
	gSub = *s

	if !*q && len(os.Args) == 1 {
		gTitle, gSub = askSettings(gTitle, gSub)
	}

	cb := syscall.NewCallback(wndProc)
	brush, _, _ := createSolidBrush.Call(0x000000)

	wc := WNDCLASSEX{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEX{})),
		LpfnWndProc:   cb,
		HbrBackground: brush,
		LpszClassName: strPtr("WatermarkClass"),
	}
	registerClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	cx, _, _ := getSystemMetrics.Call(0)
	cy, _, _ := getSystemMetrics.Call(1)
	
	w, h := int32(350), int32(100)
	x, y := int32(cx)-w-40, int32(cy)-h-60

	exStyle := uintptr(0x00080000 | 0x00000020 | 0x00000008 | 0x00000080)
	style := uintptr(0x80000000 | 0x10000000)

	hwnd, _, _ := createWindowExW.Call(
		exStyle, strPtr("WatermarkClass"), 0, style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		0, 0, 0, 0,
	)

	setLayeredWindowAttributes.Call(hwnd, 0x000000, 150, 3)

	var msg [48]byte
	for {
		if ret, _, _ := getMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0); ret == 0 {
			break
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
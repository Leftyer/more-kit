/* kitwails.go 窗口/对话框/静态资源胶水（wails 宿主样板下沉） by:Leftyer dt:2026-12-03 */

/*
 * 独立子包：把两个宿主里逐字重复的 wails 胶水代码下沉到这里。
 * 关键约束是"独立"——pkg/morekit 不 import 本包，非 UI 宿主只依赖 core 时不会被拖进 wails。
 * 日志走 Logger 注入：宿主启动时写一行 kitwails.Logger = domains.Logf 即可沿用原来的日志文件。
 */
package kitwails

import (
	"context"
	"embed"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

/* Logger 日志出口，宿主可替换；默认打到标准日志。宿主置 nil 表示关闭日志，logf 会兜住 */
var Logger = log.Printf

/* logf 内部统一出口：Logger 被宿主要么换成自己的函数、要么置 nil 关日志，直接调用会空指针 */
func logf(format string, args ...any) {
	if Logger != nil {
		Logger(format, args...)
	}
}

/* FileQuery 保存对话框参数 */
type FileQuery struct {
	/* Message 对话框提示文案 */
	Message string
	/* Filter 文件类型过滤器：显示名 → 扩展名 */
	Filter map[string]string
	/* FileName 默认文件名 */
	FileName string
}

/* DefaultBoxService 主窗口与文件对话框服务；方法名即前端绑定名，改名等于破坏前端 */
type DefaultBoxService struct {
	App *application.App
	/* Box 主窗口 */
	Box *application.WebviewWindow
}

/* ManDefaultBoxService 绑定 wails 应用与主窗口 */
func ManDefaultBoxService(app *application.App, box *application.WebviewWindow) *DefaultBoxService {
	return &DefaultBoxService{App: app, Box: box}
}

/* OpenDefaultBox 创建无边框居中主窗口 */
func OpenDefaultBox(app *application.App, url string) *application.WebviewWindow {
	return app.Window.NewWithOptions(application.WebviewWindowOptions{
		URL: url, Frameless: true, InitialPosition: application.WindowCentered, Width: 1280, Height: 800,
	})
}

/* SaveFileBox 弹出另存为框 */
func (d *DefaultBoxService) SaveFileBox(ctx context.Context, query FileQuery) (string, error) {
	dialog := d.App.Dialog.SaveFile()
	if query.Message != "" {
		dialog = dialog.SetMessage(query.Message)
	}
	/* map 遍历顺序随机，按显示名排序保证过滤器顺序稳定 */
	for _, n := range slices.Sorted(maps.Keys(query.Filter)) {
		dialog = dialog.AddFilter(n, query.Filter[n])
	}
	if query.FileName != "" {
		dialog = dialog.SetFilename(query.FileName)
	}
	file, err := dialog.PromptForSingleSelection()
	if err != nil {
		logf("[FileBox][ERROR] 保存选择取消/失败: %v", err)
		return "", fmt.Errorf("选择保存路径失败: %w", err)
	}
	return file, nil
}

/* SelectDirectory 仅允许选择目录 */
func (d *DefaultBoxService) SelectDirectory(ctx context.Context, title string) (string, error) {
	dir, err := d.App.Dialog.OpenFile().
		SetTitle(title).CanChooseDirectories(true).CanChooseFiles(false).PromptForSingleSelection()
	if err != nil {
		logf("[DirectoryBox][ERROR] 目录选择取消/失败: %v", err)
		return "", fmt.Errorf("选择目录失败: %w", err)
	}
	return dir, nil
}

/* OpenInExplorer 用系统资源管理器定位路径；传入文件时定位其所在目录 */
func (d *DefaultBoxService) OpenInExplorer(ctx context.Context, target string) error {
	/* 空路径下 Stat 必失败、Dir(“”) 得到 “.”，会变成“打开当前工作目录”的误导行为 */
	if strings.TrimSpace(target) == "" {
		return fmt.Errorf("打开路径不能为空")
	}
	if info, err := os.Stat(target); err != nil || !info.IsDir() {
		target = filepath.Dir(target)
	}
	/* 按平台选择文件管理器命令 */
	opener := "xdg-open"
	switch runtime.GOOS {
	case "windows":
		opener = "explorer"
	case "darwin":
		opener = "open"
	}
	cmd := exec.CommandContext(ctx, opener, target)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("打开资源管理器失败: %w", err)
	}
	/* explorer 拉起即返回，不等子进程退出 */
	_ = cmd.Process.Release()
	return nil
}

/* SetWindowTitle 窗口未初始化时返回 false */
func (d *DefaultBoxService) SetWindowTitle(ctx context.Context, title string) bool {
	if d.Box == nil {
		return false
	}
	d.Box.SetTitle(title)
	return true
}

/* SetWindowSize 动态调整窗口尺寸并居中，超出工作区时夹到工作区内；非正尺寸直接拒绝 */
func (d *DefaultBoxService) SetWindowSize(ctx context.Context, width int, height int) bool {
	if d.Box == nil {
		return false
	}
	/* 前端传 0 或负数时 SetBounds 会把窗口缩成不可见，先挡住 */
	if width <= 0 || height <= 0 {
		logf("[WindowSize][ERROR] 非法窗口尺寸: %dx%d", width, height)
		return false
	}
	screen, err := d.Box.GetScreen()
	if err != nil {
		logf("[WindowSize][ERROR] 获取屏幕信息失败: %v", err)
		return false
	}
	if screen == nil {
		return false
	}
	wa := screen.WorkArea
	if wa.Width <= 0 || wa.Height <= 0 {
		logf("[WindowSize][ERROR] 工作区尺寸异常: %dx%d", wa.Width, wa.Height)
		return false
	}
	width, height = min(width, wa.Width), min(height, wa.Height)
	d.Box.SetBounds(application.Rect{
		X: wa.X + (wa.Width-width)/2, Y: wa.Y + (wa.Height-height)/2, Width: width, Height: height,
	})
	return true
}

/* DefaultBoxControl 窗口控制 min/max/close；max 为切换语义 */
func (d *DefaultBoxService) DefaultBoxControl(ctx context.Context, action string) bool {
	if d.Box == nil {
		return false
	}
	switch action {
	case "min":
		d.Box.Minimise()
	case "max":
		if d.Box.IsMaximised() {
			d.Box.Restore()
		} else {
			d.Box.Maximise()
		}
	case "close":
		d.Box.Close()
	default:
		/* 未知 action 不能报成功 */
		logf("[BoxControl][ERROR] 未知 action: %s", action)
		return false
	}
	return true
}

/* AssetHandler 前端静态资源路由；非调试态把无扩展名路径回落到 index.html，交给前端路由。
 * isDebug 用函数而不是布尔值：宿主在 application.New 之后才拿到 Env.Info().Debug，构造期取值会恒为 false。 */
func AssetHandler(fs embed.FS, isDebug func() bool) http.HandlerFunc {
	server := application.AssetFileServerFS(fs)
	return func(w http.ResponseWriter, r *http.Request) {
		if isDebug == nil || !isDebug() {
			urlPath := r.URL.Path
			if !strings.HasPrefix(urlPath, "/api") && !strings.HasPrefix(urlPath, "/wails") && path.Ext(urlPath) == "" {
				r.URL.Path = "/"
				/* RawPath 会与改写后的 Path 冲突，一并清掉，否则带转义的深链仍按旧路径取资源 */
				r.URL.RawPath = ""
			}
		}
		server.ServeHTTP(w, r)
	}
}

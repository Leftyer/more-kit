/** box.go 窗口与文件对话框共用实现 by:Leftyer dt:2024-08-06 */

package moreshell

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

/** 桌面主窗口默认尺寸 by:Leftyer dt:2024-08-06 */
const (
	defaultBoxWidth  = 1280
	defaultBoxHeight = 800
)

/** logOf 空日志兜底 by:Leftyer dt:2024-08-06 */
func logOf(logf func(format string, args ...any)) func(format string, args ...any) {
	if logf == nil {
		return func(string, ...any) {}
	}
	return logf
}

/** MountDefault 创建默认无边框居中主窗口 by:Leftyer dt:2024-08-06 */
func MountDefault(app *application.App, url string) *application.WebviewWindow {
	return OpenBox(app, url, defaultBoxWidth, defaultBoxHeight)
}

/** OpenFilePath 弹出文件选择框，返回用户选定路径，过滤器按显示名排序保证顺序稳定 by:Leftyer dt:2026-12-15 */
func OpenFilePath(app *application.App, message string, filter map[string]string, logf func(format string, args ...any)) (string, error) {
	if app == nil {
		return ``, errors.New(`应用未初始化`)
	}
	dialog := app.Dialog.OpenFile()
	if message != `` {
		dialog = dialog.SetTitle(message)
	}
	for _, name := range slices.Sorted(maps.Keys(filter)) {
		dialog = dialog.AddFilter(name, filter[name])
	}
	path, err := dialog.AddFilter(`All Files`, `*.*`).PromptForSingleSelection()
	if err != nil {
		logOf(logf)(`[FileBox][ERROR] 文件选择取消/失败: %v`, err)
		return ``, fmt.Errorf(`选择文件失败: %w`, err)
	}
	return path, nil
}

/** SaveFilePath 弹出另存为框，返回用户选定路径 by:Leftyer dt:2024-08-06 */
func SaveFilePath(app *application.App, message string, filter map[string]string, fileName string, logf func(format string, args ...any)) (string, error) {
	if app == nil {
		return ``, errors.New(`应用未初始化`)
	}
	dialog := app.Dialog.SaveFile()
	if message != `` {
		dialog = dialog.SetMessage(message)
	}
	/** 按显示名排序，保证过滤器顺序稳定 by:Leftyer dt:2024-08-06 */
	for _, name := range slices.Sorted(maps.Keys(filter)) {
		dialog = dialog.AddFilter(name, filter[name])
	}
	if fileName != `` {
		dialog = dialog.SetFilename(fileName)
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		logOf(logf)(`[FileBox][ERROR] 保存选择取消/失败: %v`, err)
		return ``, fmt.Errorf(`选择保存路径失败: %w`, err)
	}
	return path, nil
}

/** SelectDirectoryPath 只允许选择目录 by:Leftyer dt:2024-08-06 */
func SelectDirectoryPath(app *application.App, title string, logf func(format string, args ...any)) (string, error) {
	if app == nil {
		return ``, errors.New(`应用未初始化`)
	}
	path, err := app.Dialog.OpenFile().SetTitle(title).CanChooseDirectories(true).CanChooseFiles(false).PromptForSingleSelection()
	if err != nil {
		logOf(logf)(`[DirectoryBox][ERROR] 目录选择取消/失败: %v`, err)
		return ``, fmt.Errorf(`选择目录失败: %w`, err)
	}
	return path, nil
}

/** OpenInExplorer 用系统文件管理器打开路径，文件则打开所在目录 by:Leftyer dt:2024-08-06 */
func OpenInExplorer(ctx context.Context, path string) error {
	if strings.TrimSpace(path) == `` {
		return errors.New(`打开路径不能为空`)
	}
	/** 非目录一律退到上级目录 by:Leftyer dt:2024-08-06 */
	target := path
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		target = filepath.Dir(path)
	}
	opener := `xdg-open`
	switch runtime.GOOS {
	case `windows`:
		opener = `explorer`
	case `darwin`:
		opener = `open`
	}
	cmd := exec.CommandContext(ctx, opener, target)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf(`打开资源管理器失败: %w`, err)
	}
	/** 异步回收，避免僵尸进程 by:Leftyer dt:2024-08-06 */
	go func() { _ = cmd.Wait() }()
	return nil
}

/** SetWindowTitle 设置窗口标题 by:Leftyer dt:2024-08-06 */
func SetWindowTitle(win *application.WebviewWindow, title string) bool {
	if win == nil {
		return false
	}
	win.SetTitle(title)
	return true
}

/** ResizeCentered 调整窗口尺寸并居中，超出工作区自动夹取 by:Leftyer dt:2024-08-06 */
func ResizeCentered(win *application.WebviewWindow, width int, height int, logf func(format string, args ...any)) bool {
	if win == nil {
		return false
	}
	if width <= 0 || height <= 0 {
		logOf(logf)(`[WindowSize][ERROR] 非法窗口尺寸: %dx%d`, width, height)
		return false
	}
	screen, err := win.GetScreen()
	if err != nil {
		logOf(logf)(`[WindowSize][ERROR] 获取屏幕信息失败: %v`, err)
		return false
	}
	if screen == nil {
		return false
	}
	area := screen.WorkArea
	if area.Width <= 0 || area.Height <= 0 {
		logOf(logf)(`[WindowSize][ERROR] 工作区尺寸异常: %dx%d`, area.Width, area.Height)
		return false
	}
	width, height = min(width, area.Width), min(height, area.Height)
	win.SetBounds(application.Rect{X: area.X + (area.Width-width)/2, Y: area.Y + (area.Height-height)/2, Width: width, Height: height})
	return true
}

/** SetMaximise 最大化或还原主窗口，窗口未初始化返回 false by:Leftyer dt:2026-12-15 */
func SetMaximise(win *application.WebviewWindow, isMaximise bool) bool {
	if win == nil {
		return false
	}
	if isMaximise {
		win.Maximise()
		return true
	}
	win.Restore()
	return true
}

/** ControlWindow 窗口最小化/最大化/关闭 by:Leftyer dt:2024-08-06 */
func ControlWindow(win *application.WebviewWindow, action string, logf func(format string, args ...any)) bool {
	if win == nil {
		return false
	}
	switch action {
	case `min`:
		win.Minimise()
	case `max`:
		if win.IsMaximised() {
			win.Restore()
		} else {
			win.Maximise()
		}
	case `close`:
		win.Close()
	default:
		/** 未知 action 不能报成功 by:Leftyer dt:2024-08-06 */
		logOf(logf)(`[BoxControl][ERROR] 未知 action: %s`, action)
		return false
	}
	return true
}

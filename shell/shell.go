/** shell.go 桌面壳装配 by:Leftyer dt:2024-08-06 */

package moreshell

import (
	"embed"
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
)

/** Options 桌面壳装配参数 by:Leftyer dt:2024-08-06 */
type Options struct {
	/** 应用名 by:Leftyer dt:2024-08-06 */
	Name string
	/** 应用描述 by:Leftyer dt:2024-08-06 */
	Description string
	/** 单实例标识 by:Leftyer dt:2024-08-06 */
	UniqueID string
	/** 前端静态资源 by:Leftyer dt:2024-08-06 */
	Assets embed.FS
	/** 服务清单 by:Leftyer dt:2024-08-06 */
	Services func() []application.Service
	/** 装配主窗口并注册窗口服务 by:Leftyer dt:2024-08-06 */
	Mount func(app *application.App) *application.WebviewWindow
	/** 建窗前的初始化，失败直接退出 by:Leftyer dt:2024-08-06 */
	BeforeRun func() error
	/** 退出清理，只执行一次 by:Leftyer dt:2024-08-06 */
	BeforeExit func()
	/** 日志输出 by:Leftyer dt:2024-08-06 */
	Logf func(format string, args ...any)
}

/** Run 装配并运行桌面应用，返回即进程应退出 by:Leftyer dt:2024-08-06 */
func Run(opts Options) error {
	if opts.Mount == nil {
		return errors.New(`缺少主窗口装配函数`)
	}
	logf := opts.Logf
	if logf == nil {
		logf = func(string, ...any) {}
	}
	if opts.BeforeRun != nil {
		if err := opts.BeforeRun(); err != nil {
			return fmt.Errorf(`初始化失败: %w`, err)
		}
	}
	/** 主窗口：单实例回调要读 by:Leftyer dt:2024-08-06 */
	var mainWin *application.WebviewWindow
	var exited atomic.Bool
	exit := func() {
		if opts.BeforeExit == nil || !exited.CompareAndSwap(false, true) {
			return
		}
		opts.BeforeExit()
	}
	app := application.New(application.Options{
		Name:        opts.Name,
		Description: opts.Description,
		Services:    opts.Services(),
		Assets:      application.AssetOptions{Handler: AssetHandler(opts.Assets)},
		Windows:     application.WindowsOptions{UseVisualHosting: true},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: opts.UniqueID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				focus(mainWin)
			},
		},
		PanicHandler: func(d *application.PanicDetails) {
			logf("[PANIC] %v\n%s", d.Error, d.FullStackTrace)
		},
		OnShutdown: exit,
	})
	mainWin = opts.Mount(app)
	if err := app.Run(); err != nil {
		exit()
		return fmt.Errorf(`运行失败: %w`, err)
	}
	exit()
	return nil
}

/** focus 把窗口提到前台 by:Leftyer dt:2024-08-06 */
func focus(win *application.WebviewWindow) {
	if win == nil {
		return
	}
	win.Restore()
	win.Show()
	win.Focus()
}

/** OpenBox 创建无边框居中主窗口 by:Leftyer dt:2024-08-06 */
func OpenBox(app *application.App, url string, width int, height int) *application.WebviewWindow {
	return app.Window.NewWithOptions(application.WebviewWindowOptions{URL: url, Frameless: true, InitialPosition: application.WindowCentered, Width: width, Height: height})
}

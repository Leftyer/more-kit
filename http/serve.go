/** serve.go HTTP 服务生命周期：监听、就绪回调、优雅关闭 by:Leftyer dt:2024-08-06 */

package morehttp

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

/** 同步绑定端口后再回调 onReady，并把运行期错误回传调用方 by:Leftyer dt:2024-08-06 */
func Serve(server *http.Server, onReady func()) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ln, err := net.Listen(`tcp`, server.Addr)
	if err != nil {
		return fmt.Errorf(`监听 %s 失败: %w`, server.Addr, err)
	}
	/** 端口已就绪再上报，避免先打印「已启动」随后退出 by:Leftyer dt:2024-08-06 */
	if onReady != nil {
		onReady()
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(ln) }()
	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf(`服务异常退出: %w`, err)
		}
		return nil
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

/** 按地址与处理器组服务；读头 10s、读 30s、写 60s、空闲 120s，长耗时下载由路由自行延长写截止 by:Leftyer dt:2026-12-21 */
func NewServer(addr string, handler *gin.Engine) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
}

/** 把当前响应的写截止延长到 d 之后：流式下载在写响应头之前调用，剔除无上限的解除写截止 by:Leftyer dt:2026-12-21 */
func ExtendWriteDeadline(w http.ResponseWriter, d time.Duration) error {
	if d <= 0 {
		return errors.New(`写截止时长必须为正`)
	}
	return http.NewResponseController(w).SetWriteDeadline(time.Now().Add(d))
}

/** 启动后可选地打开页面，未知平台直接忽略 by:Leftyer dt:2024-08-06 */
func OpenBrowser(url string) {
	commands := map[string][]string{
		`darwin`:  {`open`, url},
		`linux`:   {`xdg-open`, url},
		`windows`: {`rundll32`, `url.dll,FileProtocolHandler`, url},
	}
	args, ok := commands[runtime.GOOS]
	if !ok {
		return
	}
	if err := exec.Command(args[0], args[1:]...).Start(); err != nil {
		log.Printf(`打开浏览器失败: %v`, err)
	}
}

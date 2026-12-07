/** serve.go HTTP 服务生命周期：监听、就绪回调、优雅关闭 by:Leftyer dt:2024-08-06 */

package morehttp

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

/** Serve 启动服务并在收到中断信号后优雅关闭，onReady 用于打印地址或打开浏览器 by:Leftyer dt:2024-08-06 */
func Serve(server *http.Server, onReady func()) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		if onReady != nil {
			onReady()
		}
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf(`监听失败: %v`, err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

/** NewServer 按地址与处理器组服务，读头超时默认 10 秒 by:Leftyer dt:2024-08-06 */
func NewServer(addr string, handler *gin.Engine) *http.Server {
	return &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 10 * time.Second}
}

/** OpenBrowser 启动后可选地打开页面，未知平台直接忽略 by:Leftyer dt:2024-08-06 */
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

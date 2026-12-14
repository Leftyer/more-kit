/** asset.go 前端静态资源托管 by:Leftyer dt:2024-08-06 */

package moreshell

import (
	"embed"
	"net/http"
	"path"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

/** 不参与回落的路径前缀，/@ 为 vite 内部资源 by:Leftyer dt:2024-08-06 */
var passthroughPrefixes = []string{`/api/`, `/wails/`, `/@`}

/** ShouldFallback 无扩展名且非接口请求时回落到首页 by:Leftyer dt:2024-08-06 */
func ShouldFallback(urlPath string) bool {
	withSlash := urlPath + `/`
	for _, prefix := range passthroughPrefixes {
		if strings.HasPrefix(withSlash, prefix) {
			return false
		}
	}
	return path.Ext(urlPath) == ``
}

/** SPAHandler 给静态服务加前端路由回落，调试与生产一致，避免裸构建打开即 404 by:Leftyer dt:2024-08-06 */
func SPAHandler(server http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ShouldFallback(r.URL.Path) {
			r.URL.Path = `/`
			r.URL.RawPath = ``
		}
		server.ServeHTTP(w, r)
	})
}

/** AssetHandler 用内嵌资源装配 SPA 托管 by:Leftyer dt:2024-08-06 */
func AssetHandler(fs embed.FS) http.Handler {
	return SPAHandler(application.AssetFileServerFS(fs))
}

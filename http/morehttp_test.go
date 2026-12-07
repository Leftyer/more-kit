/** morehttp_test.go 引擎装配兜底：SPA 回落、越界路径、开关门禁 by:Leftyer dt:2024-08-06 */

package morehttp

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

/** newSPAEngine 用临时静态目录装配只有 SPA 回落的引擎 by:Leftyer dt:2024-08-06 */
func newSPAEngine(t *testing.T) *gin.Engine {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, `assets`), 0o755); err != nil {
		t.Fatalf(`建目录失败: %v`, err)
	}
	if err := os.WriteFile(filepath.Join(dir, `index.html`), []byte(`<html>index</html>`), 0o644); err != nil {
		t.Fatalf(`写首页失败: %v`, err)
	}
	if err := os.WriteFile(filepath.Join(dir, `assets`, `app.js`), []byte(`console.log(1)`), 0o644); err != nil {
		t.Fatalf(`写资源失败: %v`, err)
	}
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.NoRoute(SPA(dir, ``, `/api`))
	return engine
}

/** TestSPARoutes 静态命中、前端路由回落、接口未命中与越界路径 by:Leftyer dt:2024-08-06 */
func TestSPARoutes(t *testing.T) {
	engine := newSPAEngine(t)
	cases := []struct {
		target  string
		expect  string
		status  int
		contain string
	}{
		{`/assets/app.js`, `console.log(1)`, http.StatusOK, `console.log(1)`},
		{`/setting/user`, `index`, http.StatusOK, `<html>index</html>`},
		{`/api/not-exist`, `404`, http.StatusNotFound, `接口不存在`},
	}
	for _, item := range cases {
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, item.target, nil))
		if rec.Code != item.status || !strings.Contains(rec.Body.String(), item.contain) {
			t.Fatalf(`%s 期望 %d 含 %q，实际 %d %s`, item.target, item.status, item.contain, rec.Code, rec.Body.String())
		}
	}
	for _, target := range []string{`/../../Windows/win.ini`, `/%2e%2e/%2e%2e/Windows/win.ini`, `/assets\..\..\Windows\win.ini`} {
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		if strings.Contains(rec.Body.String(), `[fonts]`) {
			t.Fatalf(`%s 读到了站点外文件`, target)
		}
	}
}

/** TestSwitchGate 开关关闭返回未启用，打开后放行 by:Leftyer dt:2024-08-06 */
func TestSwitchGate(t *testing.T) {
	open := false
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET(`/gated`, SwitchGate(func() bool { return open }, `审批功能未启用`), func(c *gin.Context) { c.String(http.StatusOK, `pass`) })
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, `/gated`, nil))
	if !strings.Contains(rec.Body.String(), `审批功能未启用`) {
		t.Fatalf(`关闭态应拒绝: %s`, rec.Body.String())
	}
	open = true
	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, `/gated`, nil))
	if rec.Body.String() != `pass` {
		t.Fatalf(`开启态应放行: %s`, rec.Body.String())
	}
}

/** TestBuildCORS 通配与白名单两种配置 by:Leftyer dt:2024-08-06 */
func TestBuildCORS(t *testing.T) {
	if conf := BuildCORS([]string{`*`}); !conf.AllowAllOrigins {
		t.Fatalf(`通配应走 AllowAllOrigins`)
	}
	conf := BuildCORS([]string{`http://localhost:5173`})
	if conf.AllowAllOrigins || len(conf.AllowOrigins) != 1 {
		t.Fatalf(`白名单应指定 AllowOrigins`)
	}
}

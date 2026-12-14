/** shell_test.go 静态托管回落与标准服务回归 by:Leftyer dt:2024-08-06 */

package moreshell

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

/** stubHandler 记录最终落到静态服务的路径 by:Leftyer dt:2024-08-06 */
type stubHandler struct{ got string }

/** ServeHTTP 记录路径 by:Leftyer dt:2024-08-06 */
func (s *stubHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.got = r.URL.Path
	w.WriteHeader(http.StatusOK)
}

/** TestShouldFallback 无扩展名才回落 by:Leftyer dt:2024-08-06 */
func TestShouldFallback(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{`/home`, true},
		{`/settings/profile`, true},
		{`/api`, false},
		{`/api/login`, false},
		{`/wails/runtime`, false},
		{`/@vite/client`, false},
		{`/@react-refresh`, false},
		{`/assets/index.js`, false},
		{`/favicon.ico`, false},
	}
	for _, c := range cases {
		if got := ShouldFallback(c.path); got != c.want {
			t.Fatalf(`ShouldFallback(%s)=%v want %v`, c.path, got, c.want)
		}
	}
}

/** TestSPAHandler 路由回落与直通 by:Leftyer dt:2024-08-06 */
func TestSPAHandler(t *testing.T) {
	for _, target := range []string{`/orders/42`, `/home`, `/settings/profile`} {
		stub := &stubHandler{}
		SPAHandler(stub).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, target, nil))
		if stub.got != `/` {
			t.Fatalf(`%s 未回落到首页，实际 %s`, target, stub.got)
		}
	}
	for _, target := range []string{`/assets/app.js`, `/@vite/client`, `/api/login`} {
		stub := &stubHandler{}
		SPAHandler(stub).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, target, nil))
		if stub.got != target {
			t.Fatalf(`%s 不应回落，实际 %s`, target, stub.got)
		}
	}
}

/** TestStandardServices 底座服务数量稳定 by:Leftyer dt:2024-08-06 */
func TestStandardServices(t *testing.T) {
	if got := len(StandardServices()); got != 17 {
		t.Fatalf(`底座服务应为 17 个，实际 %d`, got)
	}
}

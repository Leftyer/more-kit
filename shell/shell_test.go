/** shell_test.go 静态托管回落与标准服务回归 by:Leftyer dt:2024-08-06 */

package moreshell

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

/** stubHandler 记录最终落到静态服务的路径 */
type stubHandler struct{ got string }

/** ServeHTTP 记录路径 */
func (s *stubHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.got = r.URL.Path
	w.WriteHeader(http.StatusOK)
}

/** TestShouldFallback 无扩展名才回落 */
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
		{`/assets/index.js`, false},
		{`/favicon.ico`, false},
	}
	for _, c := range cases {
		if got := ShouldFallback(c.path); got != c.want {
			t.Fatalf(`ShouldFallback(%s)=%v want %v`, c.path, got, c.want)
		}
	}
}

/** TestSPAHandler 生产回落与调试直通 */
func TestSPAHandler(t *testing.T) {
	req := func(target string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, target, nil)
		w := httptest.NewRecorder()
		stub := &stubHandler{}
		SPAHandler(stub, func() bool { return false }).ServeHTTP(w, r)
		if stub.got != `/` {
			t.Fatalf(`%s 未回落到首页，实际 %s`, target, stub.got)
		}
		return w
	}
	req(`/orders/42`)
	stub := &stubHandler{}
	r := httptest.NewRequest(http.MethodGet, `/assets/app.js`, nil)
	SPAHandler(stub, func() bool { return false }).ServeHTTP(httptest.NewRecorder(), r)
	if stub.got != `/assets/app.js` {
		t.Fatalf(`静态文件不应回落，实际 %s`, stub.got)
	}
	stub = &stubHandler{}
	r = httptest.NewRequest(http.MethodGet, `/home`, nil)
	SPAHandler(stub, func() bool { return true }).ServeHTTP(httptest.NewRecorder(), r)
	if stub.got != `/home` {
		t.Fatalf(`调试模式不应回落，实际 %s`, stub.got)
	}
}

/** TestStandardServices 底座服务数量稳定 */
func TestStandardServices(t *testing.T) {
	if got := len(StandardServices()); got != 17 {
		t.Fatalf(`底座服务应为 17 个，实际 %d`, got)
	}
}

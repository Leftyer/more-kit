/* kitllm_online_test.go 线上库查询编码与删除模型错误帧用例 by:Leftyer dt:2026-12-04 */

package kitllm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

/* TestGetOnlineModelsEncodesQuery 关键字含空格与 & 时必须编码，不能把查询串拆坏 by:Leftyer dt:2026-12-04 */
func TestGetOnlineModelsEncodesQuery(t *testing.T) {
	var gotQ, gotPage, gotSort string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/tags") {
			_, _ = w.Write([]byte(`<a href="/library/llama3:8b">`))
			return
		}
		gotQ, gotPage, gotSort = r.URL.Query().Get("q"), r.URL.Query().Get("page"), r.URL.Query().Get("sort")
		_, _ = w.Write([]byte(`<a href="/library/llama3">`))
	}))
	defer srv.Close()
	old := ollamaBaseURL
	ollamaBaseURL = srv.URL
	defer func() { ollamaBaseURL = old }()

	res, err := GetOnlineModels(context.Background(), "qwen 2.5&x=1", "popular", 3)
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if gotQ != "qwen 2.5&x=1" {
		t.Fatalf("关键字被拆坏: %q", gotQ)
	}
	if gotPage != "3" || gotSort != "popular" {
		t.Fatalf("分页或排序丢失: page=%q sort=%q", gotPage, gotSort)
	}
	if res.Offline || len(res.List) == 0 || res.List[0] != "llama3:8b" {
		t.Fatalf("列表结果不符: %+v", res)
	}
}

/* TestDeleteModelErrorFrame 删除不存在的模型回 200 + error 帧，必须报错 by:Leftyer dt:2026-12-04 */
func TestDeleteModelErrorFrame(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"error":"model 'gone' not found"}`))
	}))
	defer srv.Close()

	if err := DeleteModel(context.Background(), srv.URL, "gone"); err == nil ||
		!strings.Contains(err.Error(), "not found") {
		t.Fatalf("期望透出 error 帧，实际 %v", err)
	}
}

/* TestDeleteModelRejectsEmptyName 空模型名不发请求直接拒绝 by:Leftyer dt:2026-12-04 */
func TestDeleteModelRejectsEmptyName(t *testing.T) {
	if err := DeleteModel(context.Background(), "http://127.0.0.1:1", "  "); err == nil ||
		!strings.Contains(err.Error(), "模型名为空") {
		t.Fatalf("期望拒绝空模型名，实际 %v", err)
	}
}

/* kitllm_list_test.go 模型列表与卸载的错误帧处理用例 by:Leftyer dt:2026-12-04 */

package kitllm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

/* TestListModelsOllamaErrorFrame Ollama 出错也回 200，错误在 body 的 error 字段，必须报错而不是空列表 by:Leftyer dt:2026-12-04 */
func TestListModelsOllamaErrorFrame(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":"ollama service unavailable"}`))
	}))
	defer srv.Close()

	if _, err := ListModels(context.Background(), "ollama", srv.URL, ""); err == nil ||
		!strings.Contains(err.Error(), "ollama service unavailable") {
		t.Fatalf("期望透出 error 帧，实际 %v", err)
	}
}

/* TestListModelsRejectsEmptyBase 空地址直接拒绝，不去拼一个残缺 URL by:Leftyer dt:2026-12-04 */
func TestListModelsRejectsEmptyBase(t *testing.T) {
	if _, err := ListModels(context.Background(), "deepseek", "   ", "k"); err == nil ||
		!strings.Contains(err.Error(), "模型服务地址不能为空") {
		t.Fatalf("期望拒绝空地址，实际 %v", err)
	}
}

/* TestListModelsCloudV1Base baseURL 已带 /v1 时只能拼 /models，不能拼成 /v1/v1/models by:Leftyer dt:2026-12-04 */
func TestListModelsCloudV1Base(t *testing.T) {
	var path, auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, auth = r.URL.Path, r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"data":[{"id":"m1"},{"id":"m2"}]}`))
	}))
	defer srv.Close()

	names, err := ListModels(context.Background(), "deepseek", srv.URL+"/v1/", "sk-test")
	if err != nil {
		t.Fatalf("列表查询失败: %v", err)
	}
	if path != "/v1/models" {
		t.Fatalf("请求路径应为 /v1/models，实际 %s", path)
	}
	if auth != "Bearer sk-test" {
		t.Fatalf("鉴权头不符: %s", auth)
	}
	if len(names) != 2 || names[0] != "m1" {
		t.Fatalf("模型列表不符: %v", names)
	}
}

/* TestUnloadOllamaModelErrorFrame 卸载接口 200 + error 帧同样要报错 by:Leftyer dt:2026-12-04 */
func TestUnloadOllamaModelErrorFrame(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"error":"model 'gone' not found"}`))
	}))
	defer srv.Close()

	if err := UnloadOllamaModel(context.Background(), srv.URL, "gone"); err == nil ||
		!strings.Contains(err.Error(), "not found") {
		t.Fatalf("期望透出 error 帧，实际 %v", err)
	}
}

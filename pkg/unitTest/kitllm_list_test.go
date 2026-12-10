/** kitllm_list_test.go 模型列表、卸载与删除的错误帧处理 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitllm"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
)

/** TestKitLLMListModelsErrorFrame Ollama 出错也回 200，错误在 body 的 error 字段，必须报错 by:Leftyer dt:2024-08-06 */
func TestKitLLMListModelsErrorFrame(t *testing.T) {
	url, _ := llmServer(t, ctJSON, `{"error":"ollama service unavailable"}`)
	if _, err := kitllm.ListModels(kitrepository.SystemContext(context.Background()), `ollama`, url, ``); err == nil || !strings.Contains(err.Error(), `ollama service unavailable`) {
		t.Fatalf(`期望透出 error 帧，实际 %v`, err)
	}
}

/** TestKitLLMListModelsRejectsEmptyBase 空地址直接拒绝，不去拼一个残缺 URL by:Leftyer dt:2024-08-06 */
func TestKitLLMListModelsRejectsEmptyBase(t *testing.T) {
	if _, err := kitllm.ListModels(kitrepository.SystemContext(context.Background()), `deepseek`, `   `, `k`); err == nil || !strings.Contains(err.Error(), `模型服务地址不能为空`) {
		t.Fatalf(`期望拒绝空地址，实际 %v`, err)
	}
}

/** TestKitLLMListModelsCloudV1Base baseURL 已带 /v1 时只能拼 /models，不能拼成 /v1/v1/models by:Leftyer dt:2024-08-06 */
func TestKitLLMListModelsCloudV1Base(t *testing.T) {
	var path, auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, auth = r.URL.Path, r.Header.Get(`Authorization`)
		_, _ = w.Write([]byte(`{"data":[{"id":"m1"},{"id":"m2"}]}`))
	}))
	t.Cleanup(srv.Close)
	names, err := kitllm.ListModels(kitrepository.SystemContext(context.Background()), `deepseek`, srv.URL+`/v1/`, `sk-test`)
	if err != nil || path != `/v1/models` || auth != `Bearer sk-test` || len(names) != 2 || names[0] != `m1` {
		t.Fatalf(`列表请求或结果不符: path=%q auth=%q names=%v err=%v`, path, auth, names, err)
	}
}

/** TestKitLLMUnloadErrorFrame 卸载接口 200 + error 帧同样要报错 by:Leftyer dt:2024-08-06 */
func TestKitLLMUnloadErrorFrame(t *testing.T) {
	url, _ := llmServer(t, ctJSON, `{"error":"model 'gone' not found"}`)
	if err := kitllm.UnloadOllamaModel(kitrepository.SystemContext(context.Background()), url, `gone`); err == nil || !strings.Contains(err.Error(), `not found`) {
		t.Fatalf(`期望透出 error 帧，实际 %v`, err)
	}
}

/** TestKitLLMDeleteModelErrorFrame 删除不存在的模型回 200 + error 帧，必须报错 by:Leftyer dt:2024-08-06 */
func TestKitLLMDeleteModelErrorFrame(t *testing.T) {
	url, _ := llmServer(t, ctJSON, `{"error":"model 'gone' not found"}`)
	if err := kitllm.DeleteModel(kitrepository.SystemContext(context.Background()), url, `gone`); err == nil || !strings.Contains(err.Error(), `not found`) {
		t.Fatalf(`期望透出 error 帧，实际 %v`, err)
	}
}

/** TestKitLLMDeleteModelRejectsEmptyName 空模型名不发请求直接拒绝 by:Leftyer dt:2024-08-06 */
func TestKitLLMDeleteModelRejectsEmptyName(t *testing.T) {
	if err := kitllm.DeleteModel(kitrepository.SystemContext(context.Background()), `http://127.0.0.1:1`, `  `); err == nil || !strings.Contains(err.Error(), `模型名为空`) {
		t.Fatalf(`期望拒绝空模型名，实际 %v`, err)
	}
}

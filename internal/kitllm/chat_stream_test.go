/* chat_stream_test.go 双协议流式解析回归测试 by:Leftyer dt:2024-08-06 */

package kitllm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

/* sseServer 起一个固定返回给定 SSE 正文的假服务，并回传最后一次请求体 by:Leftyer dt:2024-08-06 */
func sseServer(t *testing.T, payload string) (*httptest.Server, *map[string]any) {
	t.Helper()
	got := map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &got)
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, payload)
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

/* TestChatOpenAIFinishWithoutDone 兼容只发 finish_reason 就关流的服务：正文完整必须按成功返回 by:Leftyer dt:2024-08-06 */
func TestChatOpenAIFinishWithoutDone(t *testing.T) {
	payload := "data: {\"choices\":[{\"delta\":{\"content\":\"你\"}}]}\n\n" +
		"data: {\"choices\":[{\"delta\":{\"content\":\"好\"},\"finish_reason\":\"stop\"}]}\n\n"
	srv, _ := sseServer(t, payload)
	res, err := Chat(context.Background(), "deepseek", srv.URL, "k", "m", []Message{{Role: "user", Content: "hi"}}, nil, nil, "")
	if err != nil {
		t.Fatalf("缺 [DONE] 但已发 finish 应视为成功，实际报错: %v", err)
	}
	if res.Text != "你好" || res.FinishReason != "stop" {
		t.Fatalf("聚合结果不符: %+v", res)
	}
}

/* TestChatOpenAIEmptyStream 既无内容也无 finish 时必须仍报流中断 by:Leftyer dt:2024-08-06 */
func TestChatOpenAIEmptyStream(t *testing.T) {
	srv, _ := sseServer(t, "")
	_, err := Chat(context.Background(), "deepseek", srv.URL, "k", "m", []Message{{Role: "user", Content: "hi"}}, nil, nil, "")
	if err == nil {
		t.Fatal("空流应返回错误")
	}
}

/* TestChatOptionNumericCompat 宿主经 YAML/JSON 传 float64 时 max_tokens 与 temperature 不能丢 by:Leftyer dt:2024-08-06 */
func TestChatOptionNumericCompat(t *testing.T) {
	payload := "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"
	srv, got := sseServer(t, payload)
	opts := map[string]any{"num_predict": float64(128), "temperature": json.Number("0.7")}
	if _, err := Chat(context.Background(), "kimi", srv.URL, "k", "m", []Message{{Role: "user", Content: "hi"}}, nil, opts, ""); err != nil {
		t.Fatalf("调用失败: %v", err)
	}
	if v, _ := (*got)["max_tokens"].(float64); int(v) != 128 {
		t.Fatalf("max_tokens 丢了，实际请求体: %v", *got)
	}
	if v, _ := (*got)["temperature"].(float64); v != 0.7 {
		t.Fatalf("temperature 丢了，实际请求体: %v", *got)
	}
}

/* TestPullModelErrorChunk 下载中断时 Ollama 只回一帧 error，不能被当成下载完成 by:Leftyer dt:2024-08-06 */
func TestPullModelErrorChunk(t *testing.T) {
	payload := "{\"status\":\"pulling manifest\"}\n" +
		"{\"error\":\"pull model manifest: file does not exist\"}\n"
	srv, _ := sseServer(t, payload)
	progress := 0
	err := PullModel(context.Background(), srv.URL, "qwen3:8b", func(string, string, int64, int64) { progress++ })
	if err == nil || !strings.Contains(err.Error(), "file does not exist") {
		t.Fatalf("应返回下载失败原因，实际: %v", err)
	}
	if progress != 1 {
		t.Fatalf("错误帧不应上报进度，实际回调 %d 次", progress)
	}
}

/* TestChatOllamaThink 默认关闭思考，opts 显式 think=true 时必须放行 by:Leftyer dt:2024-08-06 */
func TestChatOllamaThink(t *testing.T) {
	payload := "{\"message\":{\"content\":\"ok\"},\"done\":false}\n" +
		"{\"message\":{\"content\":\"\"},\"done\":true,\"done_reason\":\"stop\",\"prompt_eval_count\":3,\"eval_count\":2}\n"
	for _, want := range []bool{false, true} {
		srv, got := sseServer(t, payload)
		opts := map[string]any{}
		if want {
			opts["think"] = true
		}
		res, err := Chat(context.Background(), "ollama", srv.URL, "", "qwen3", []Message{{Role: "user", Content: "hi"}}, nil, opts, "")
		if err != nil {
			t.Fatalf("think=%v 调用失败: %v", want, err)
		}
		if res.Text != "ok" || res.FinishReason != "stop" || res.Usage.OutputTokens != 2 || res.Usage.Estimated {
			t.Fatalf("think=%v 聚合结果不符: %+v", want, res)
		}
		if v, _ := (*got)["think"].(bool); v != want {
			t.Fatalf("think 期望 %v，实际请求体: %v", want, *got)
		}
	}
}

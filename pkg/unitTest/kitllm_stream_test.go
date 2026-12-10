/** kitllm_stream_test.go 双协议流式解析与思考帧回归 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitllm"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
)

const (
	ctSSE  = `text/event-stream`
	ctJSON = `application/json`
)

/** llmServer 起假模型服务：返回固定正文，并回传最后一次请求体 by:Leftyer dt:2024-08-06 */
func llmServer(t *testing.T, contentType, payload string) (string, *map[string]any) {
	t.Helper()
	got := map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.Header().Set(`Content-Type`, contentType)
		_, _ = io.WriteString(w, payload)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &got
}

/** TestKitLLMChatFinishWithoutDone 只发 finish_reason 就关流的服务，正文完整必须按成功返回 by:Leftyer dt:2024-08-06 */
func TestKitLLMChatFinishWithoutDone(t *testing.T) {
	url, _ := llmServer(t, ctSSE, `data: {"choices":[{"delta":{"content":"你"}}]}

data: {"choices":[{"delta":{"content":"好"},"finish_reason":"stop"}]}

`)
	res, err := kitllm.Chat(kitrepository.SystemContext(context.Background()), `deepseek`, url, `k`, `m`, []kitllm.Message{{Role: `user`, Content: `hi`}}, nil, nil, ``)
	if err != nil || res.Text != `你好` || res.FinishReason != `stop` {
		t.Fatalf(`缺 [DONE] 但已发 finish 应视为成功: %+v %v`, res, err)
	}
}

/** TestKitLLMChatEmptyStream 既无内容也无 finish 时必须报流中断 by:Leftyer dt:2024-08-06 */
func TestKitLLMChatEmptyStream(t *testing.T) {
	url, _ := llmServer(t, ctSSE, ``)
	if _, err := kitllm.Chat(kitrepository.SystemContext(context.Background()), `deepseek`, url, `k`, `m`, []kitllm.Message{{Role: `user`, Content: `hi`}}, nil, nil, ``); err == nil {
		t.Fatal(`空流应返回错误`)
	}
}

/** TestKitLLMChatOptionNumeric 宿主经 YAML/JSON 传 float64 时 max_tokens 与 temperature 不能丢 by:Leftyer dt:2024-08-06 */
func TestKitLLMChatOptionNumeric(t *testing.T) {
	url, got := llmServer(t, ctSSE, `data: {"choices":[{"delta":{"content":"ok"},"finish_reason":"stop"}]} data: [DONE]`)
	opts := map[string]any{`num_predict`: float64(128), `temperature`: json.Number(`0.7`)}
	if _, err := kitllm.Chat(kitrepository.SystemContext(context.Background()), `kimi`, url, `k`, `m`, []kitllm.Message{{Role: `user`, Content: `hi`}}, nil, opts, ``); err != nil {
		t.Fatalf(`调用失败: %v`, err)
	}
	if v, _ := (*got)[`max_tokens`].(float64); int(v) != 128 {
		t.Fatalf(`max_tokens 丢了，实际请求体: %v`, *got)
	}
	if v, _ := (*got)[`temperature`].(float64); v != 0.7 {
		t.Fatalf(`temperature 丢了，实际请求体: %v`, *got)
	}
}

/** TestKitLLMPullModelErrorChunk 下载中断时 Ollama 只回一帧 error，不能当成下载完成 by:Leftyer dt:2024-08-06 */
func TestKitLLMPullModelErrorChunk(t *testing.T) {
	url, _ := llmServer(t, ctSSE, `{"status":"pulling manifest"} {"error":"pull model manifest: file does not exist"}`)
	progress := 0
	err := kitllm.PullModel(kitrepository.SystemContext(context.Background()), url, `qwen3:8b`, func(string, string, int64, int64) { progress++ })
	if err == nil || !strings.Contains(err.Error(), `file does not exist`) || progress != 1 {
		t.Fatalf(`应返回失败原因且错误帧不上报进度: progress=%d err=%v`, progress, err)
	}
}

/** TestKitLLMChatOllamaThink 默认关闭思考，opts 显式 think=true 时必须放行 by:Leftyer dt:2024-08-06 */
func TestKitLLMChatOllamaThink(t *testing.T) {
	payload := `{"message":{"content":"ok"},"done":false} {"message":{"content":""},"done":true,"done_reason":"stop","prompt_eval_count":3,"eval_count":2}`
	for _, want := range []bool{false, true} {
		url, got := llmServer(t, ctSSE, payload)
		opts := map[string]any{`think`: want}
		res, err := kitllm.Chat(kitrepository.SystemContext(context.Background()), `ollama`, url, ``, `qwen3`, []kitllm.Message{{Role: `user`, Content: `hi`}}, nil, opts, ``)
		if err != nil || res.Text != `ok` || res.FinishReason != `stop` || res.Usage.OutputTokens != 2 || res.Usage.Estimated {
			t.Fatalf(`think=%v 聚合结果不符: %+v %v`, want, res, err)
		}
		if v, _ := (*got)[`think`].(bool); v != want {
			t.Fatalf(`think 期望 %v，实际请求体: %v`, want, *got)
		}
	}
}

/** TestKitLLMChatOllamaReasoningFrames 思考内容走 message.thinking，必须作为 reasoning 帧单独推出 by:Leftyer dt:2024-08-06 */
func TestKitLLMChatOllamaReasoningFrames(t *testing.T) {
	url, _ := llmServer(t, ctSSE, `{"message":{"thinking":"先想"},"done":false} {"message":{"content":"答案"},"done":false} {"message":{"content":""},"done":true,"done_reason":"stop","prompt_eval_count":5,"eval_count":3}`)
	var reasoning, text []string
	err := kitllm.ChatStream(kitrepository.SystemContext(context.Background()), `ollama`, url, ``, `qwen3`, []kitllm.Message{{Role: `user`, Content: `hi`}}, nil, nil, map[string]any{`think`: true}, ``, func(f kitllm.Frame) error {
		if f.Type == `reasoning` {
			reasoning = append(reasoning, f.Delta)
		} else {
			text = append(text, f.Delta)
		}
		return nil
	})
	if err != nil || strings.Join(reasoning, ``) != `先想` || strings.Join(text, ``) != `答案` {
		t.Fatalf(`思考帧或正文帧不符: %v %v %v`, reasoning, text, err)
	}
}

/** TestKitLLMChatStreamMissingDone 无 done 帧就断流时必须报错并带模型名 by:Leftyer dt:2024-08-06 */
func TestKitLLMChatStreamMissingDone(t *testing.T) {
	url, _ := llmServer(t, ctSSE, `{"message":{"content":"半"},"done":false}`)
	err := kitllm.ChatStream(kitrepository.SystemContext(context.Background()), `ollama`, url, ``, `qwen3`,
		[]kitllm.Message{{Role: `user`, Content: `hi`}}, nil, nil, nil, ``, func(kitllm.Frame) error { return nil })
	if err == nil || !strings.Contains(err.Error(), `qwen3`) || !strings.Contains(err.Error(), `done`) {
		t.Fatalf(`期望带模型名的断流错误，实际 %v`, err)
	}
}

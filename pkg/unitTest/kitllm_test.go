/** kitllm_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitllm"
	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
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

/** LLM 用例固定的 provider 与消息角色 by:Leftyer dt:2024-08-06 */
const (
	llmProviderOllama = `ollama`
	llmRoleUser       = `user`
)

/** TestLLMResolverRejectsDuplicateRole 验证同一角色不能指向多个模型 by:Leftyer dt:2024-08-06 */
func TestLLMResolverRejectsDuplicateRole(t *testing.T) {
	models := []morekit.LLMModelEntry{
		{Name: `first`, Roles: []string{`planner`}},
		{Name: `second`, Roles: []string{`planner`}},
	}
	_, err := morekit.LLMNewResolver(kitrepository.SystemContext(context.Background()), models)
	if err == nil || !strings.Contains(err.Error(), `角色 "planner" 重复配置`) {
		t.Fatalf(`重复角色错误不符合约定：%v`, err)
	}
}

/** TestLLMResolverRequiresConfiguredRole 验证未配置角色不会回落到其他模型 by:Leftyer dt:2024-08-06 */
func TestLLMResolverRequiresConfiguredRole(t *testing.T) {
	resolver, err := morekit.LLMNewResolver(kitrepository.SystemContext(context.Background()), nil)
	if err != nil {
		t.Fatalf(`空路由装配失败：%v`, err)
	}
	_, err = resolver.ForRole(`code`)
	if err == nil || !strings.Contains(err.Error(), `角色 "code" 未配置模型`) {
		t.Fatalf(`未配置角色错误不符合约定：%v`, err)
	}
}

/** TestLLMFrameFields 验证通用帧不携带宿主任务字段且保留负载 by:Leftyer dt:2024-08-06 */
func TestLLMFrameFields(t *testing.T) {
	usage := morekit.LLMTokenUsage{InputTokens: 3, OutputTokens: 5}
	frame := morekit.LLMFrame{Type: `usage`, Delta: `增量`, Data: usage}
	if frame.Type != `usage` || frame.Delta != `增量` || frame.Data != usage {
		t.Fatalf(`流式帧字段丢失：%+v`, frame)
	}
}

/** TestLLMChatStreamRejectsFormatWithTools 验证两个 Provider 都在联网前拒绝互斥参数 by:Leftyer dt:2024-08-06 */
func TestLLMChatStreamRejectsFormatWithTools(t *testing.T) {
	for _, provider := range []string{llmProviderOllama, `deepseek`} {
		t.Run(provider, func(t *testing.T) {
			err := morekit.LLMChatStream(kitrepository.SystemContext(context.Background()), provider, `http://127.0.0.1:1`, ``, `model`, nil, []morekit.LLMTool{{Type: `function`}}, map[string]any{`type`: `json_object`}, nil, ``, nil)
			if err == nil || err.Error() != `llm: format 与 tools 互斥` {
				t.Fatalf(`互斥参数错误不符合约定：%v`, err)
			}
		})
	}
}

/** TestLLMChatOllama 验证 NDJSON 文本、结束原因与服务端 Token 用量 by:Leftyer dt:2024-08-06 */
func TestLLMChatOllama(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != `/api/chat` {
			t.Fatalf(`Ollama 请求路径错误：%s`, r.URL.Path)
		}
		w.Header().Set(`Content-Type`, `application/x-ndjson`)
		_, _ = fmt.Fprintln(w, `{"message":{"role":"assistant","content":"你好"},"done":false}`)
		_, _ = fmt.Fprintln(w, `{"message":{"role":"assistant","content":"世界"},"done":true,`+`"done_reason":"stop","prompt_eval_count":7,"eval_count":2}`)
	}))
	defer server.Close()
	result, err := morekit.LLMChat(kitrepository.SystemContext(context.Background()), llmProviderOllama, server.URL, ``, `qwen`, []morekit.LLMMessage{{Role: llmRoleUser, Content: `打招呼`}}, nil, nil, `5s`)
	if err != nil {
		t.Fatalf(`Ollama 对话失败：%v`, err)
	}
	if result.Text != `你好世界` || result.FinishReason != `stop` ||
		result.Usage.InputTokens != 7 || result.Usage.OutputTokens != 2 {
		t.Fatalf(`Ollama 聚合结果不符合约定：%+v`, result)
	}
	if result.Usage.Estimated {
		t.Fatal(`服务端已返回 Token 用量时不应估算`)
	}
}

/** TestLLMChatOpenAI 验证 SSE 文本、结束原因、usage 与 DONE 终止 by:Leftyer dt:2024-08-06 */
func TestLLMChatOpenAI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != `/v1/chat/completions` ||
			r.Header.Get(`Authorization`) != `Bearer secret` {
			t.Fatalf(`OpenAI 请求不符合约定：%s`, r.URL.Path)
		}
		w.Header().Set(`Content-Type`, `text/event-stream`)
		_, _ = fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"你好"},"finish_reason":""}]}`)
		_, _ = fmt.Fprintln(w, `data: {"choices":[{"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":11,"completion_tokens":1}}`)
		_, _ = fmt.Fprintln(w, `data: [DONE]`)
	}))
	defer server.Close()
	result, err := morekit.LLMChat(kitrepository.SystemContext(context.Background()), `deepseek`, server.URL, `secret`, `model`, []morekit.LLMMessage{{Role: llmRoleUser, Content: `打招呼`}}, nil, nil, ``)
	if err != nil {
		t.Fatalf(`OpenAI 对话失败：%v`, err)
	}
	if result.Text != `你好` || result.FinishReason != `stop` || result.Usage.InputTokens != 11 || result.Usage.OutputTokens != 1 {
		t.Fatalf(`OpenAI 聚合结果不符合约定：%+v`, result)
	}
}

/** TestLLMChatOpenAIReasoningContent 验证思考型模型的 reasoning_content 被单独聚合，正文与思考互不污染 by:Leftyer dt:2024-08-06 */
func TestLLMChatOpenAIReasoningContent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(`Content-Type`, `text/event-stream`)
		_, _ = fmt.Fprintln(w, `data: {"choices":[{"delta":{"reasoning_content":"先分析任务"},"finish_reason":""}]}`)
		_, _ = fmt.Fprintln(w, `data: {"choices":[{"delta":{"reasoning_content":"再写计划"},"finish_reason":""}]}`)
		_, _ = fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"{\"tasks\":[]}"},"finish_reason":"length"}]}`)
		_, _ = fmt.Fprintln(w, `data: [DONE]`)
	}))
	defer server.Close()
	result, err := morekit.LLMChat(kitrepository.SystemContext(context.Background()), `deepseek`, server.URL, ``, `reasoner`, []morekit.LLMMessage{{Role: llmRoleUser, Content: `规划`}}, nil, nil, ``)
	if err != nil {
		t.Fatalf(`思考型模型对话失败：%v`, err)
	}
	if result.Text != `{"tasks":[]}` {
		t.Fatalf(`正文必须只包含 content，实际 %q`, result.Text)
	}
	if result.Reasoning != `先分析任务再写计划` {
		t.Fatalf(`思考内容应按序聚合，实际 %q`, result.Reasoning)
	}
	if result.FinishReason != `length` {
		t.Fatalf(`结束原因应原样透传，实际 %q`, result.FinishReason)
	}
}

/** TestLLMChatStreamToolCalls 验证 NDJSON 与 SSE 都原样上报工具调用 by:Leftyer dt:2024-08-06 */
func TestLLMChatStreamToolCalls(t *testing.T) {
	for _, provider := range []string{llmProviderOllama, `deepseek`} {
		t.Run(provider, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if provider == llmProviderOllama {
					_, _ = fmt.Fprintln(w, `{"message":{"tool_calls":[{"function":{"name":"scan_folder","arguments":{"path":"."}}}]},"done":false}`)
					_, _ = fmt.Fprintln(w, `{"message":{},"done":true,"done_reason":"stop"}`)
					return
				}
				_, _ = fmt.Fprintln(w, `data: {"choices":[{"delta":{"tool_calls":[{"function":{"name":"scan_folder","arguments":{"path":"."}}}]}}]}`)
				_, _ = fmt.Fprintln(w, `data: [DONE]`)
			}))
			defer server.Close()
			var calls []morekit.LLMToolCall
			err := morekit.LLMChatStream(kitrepository.SystemContext(context.Background()), provider, server.URL, ``, `model`, nil, nil, nil, nil, ``, func(frame morekit.LLMFrame) error {
				if frame.Type == `tool_call` {
					call, ok := frame.Data.(morekit.LLMToolCall)
					if !ok {
						t.Fatalf(`工具调用负载类型错误：%T`, frame.Data)
					}
					calls = append(calls, call)
				}
				return nil
			})
			if err != nil {
				t.Fatalf(`工具调用解析失败：%v`, err)
			}
			if len(calls) != 1 || calls[0].Function.Name != `scan_folder` {
				t.Fatalf(`工具调用内容丢失：%+v`, calls)
			}
		})
	}
}

/** TestLLMChatEstimatesUsage 验证服务端无用量时按消息与回复字符数估算 by:Leftyer dt:2024-08-06 */
func TestLLMChatEstimatesUsage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintln(w, `{"message":{"content":"好"},"done":true,"done_reason":"stop"}`)
	}))
	defer server.Close()
	result, err := morekit.LLMChat(kitrepository.SystemContext(context.Background()), llmProviderOllama, server.URL, ``, `model`, []morekit.LLMMessage{{Role: llmRoleUser, Content: `你好`}}, nil, nil, ``)
	if err != nil {
		t.Fatalf(`估算场景对话失败：%v`, err)
	}
	if !result.Usage.Estimated || result.Usage.InputTokens != 2 || result.Usage.OutputTokens != 1 {
		t.Fatalf(`Token 估算不符合约定：%+v`, result.Usage)
	}
}

/** TestLLMOnlineModelsJSONContract 验证线上模型库与前端约定的小写字段契约 by:Leftyer dt:2024-08-06 */
func TestLLMOnlineModelsJSONContract(t *testing.T) {
	raw, err := json.Marshal(morekit.LLMOnlineModelsResult{List: []string{`qwen3`}, HasMore: true})
	if err != nil {
		t.Fatalf(`模型库结果序列化失败：%v`, err)
	}
	const expected = `{"list":["qwen3"],"hasMore":true,"offline":false}`
	if string(raw) != expected {
		t.Fatalf(`模型库 JSON 契约错误：got=%s want=%s`, raw, expected)
	}
}

/** TestLLMChatOpenAIDisableThinking 验证 reasoning_effort=off 时请求体携带关闭思考的多厂商兼容字段 by:Leftyer dt:2024-08-06 */
func TestLLMChatOpenAIDisableThinking(t *testing.T) {
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set(`Content-Type`, `text/event-stream`)
		_, _ = fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"{}"},"finish_reason":"stop"}]}`)
		_, _ = fmt.Fprintln(w, `data: [DONE]`)
	}))
	defer server.Close()
	result, err := morekit.LLMChat(kitrepository.SystemContext(context.Background()), `deepseek`, server.URL, ``, `model`, []morekit.LLMMessage{{Role: llmRoleUser, Content: `规划`}}, nil, map[string]any{`reasoning_effort`: `off`}, ``)
	if err != nil {
		t.Fatalf(`关闭思考对话失败：%v`, err)
	}
	if result.Text != `{}` {
		t.Fatalf(`关闭思考聚合文本错误：%q`, result.Text)
	}
	thinking, _ := body[`thinking`].(map[string]any)
	if thinking[`type`] != `disabled` {
		t.Fatalf(`thinking 字段应为 disabled：%v`, body[`thinking`])
	}
	if enabled, ok := body[`enable_thinking`].(bool); !ok || enabled {
		t.Fatalf(`enable_thinking 应为 false：%v`, body[`enable_thinking`])
	}
	if kwargs, ok := body[`chat_template_kwargs`].(map[string]any); !ok || kwargs[`enable_thinking`] != false {
		t.Fatalf(`chat_template_kwargs.enable_thinking 应为 false：%v`, body[`chat_template_kwargs`])
	}
}

/* kitllm_chat.go 双协议对话入口与 Token 估算 by:Leftyer dt:2024-08-06 */

package kitllm

import (
	"context"
	"encoding/json"
	"strings"
)

/* 流式帧类型由 provider 适配层产出、聚合层消费，两侧必须同值，改名等于改协议 by:Leftyer dt:2024-08-06 */
const (
	frameToken     = `token`
	frameReasoning = `reasoning`
	frameToolCall  = `tool_call`
	frameUsage     = `usage`
	frameFinish    = `finish`
)

/* ChatStream 统一流式对话入口：Ollama 走 NDJSON，其余 Provider 走 OpenAI SSE by:Leftyer dt:2024-08-06 */
func ChatStream(ctx context.Context, provider, baseURL, apiKey, model string, messages []Message, tools []Tool, format any, opts map[string]any, keepAlive string, onFrame func(Frame) error) error {
	if onFrame == nil {
		onFrame = func(Frame) error { return nil }
	}
	if strings.ToLower(provider) == `ollama` {
		return chatStreamOllama(ctx, baseURL, model, messages, tools, format, opts, keepAlive, onFrame)
	}
	return chatStreamOpenAI(ctx, baseURL, apiKey, model, messages, tools, format, opts, onFrame)
}

/* Chat 非流式对话并返回实际或估算的 Token 使用量 by:Leftyer dt:2024-08-06 */
func Chat(
	ctx context.Context,
	provider, baseURL, apiKey, model string,
	messages []Message,
	format any,
	opts map[string]any,
	keepAlive string,
) (ChatResult, error) {
	var sb strings.Builder
	var reasoning strings.Builder
	usage := TokenUsage{}
	finishReason := ``
	err := ChatStream(ctx, provider, baseURL, apiKey, model, messages, nil, format, opts, keepAlive, func(f Frame) error {
		switch f.Type {
		case frameToken:
			sb.WriteString(f.Delta)
		case frameReasoning:
			reasoning.WriteString(f.Delta)
		case frameUsage:
			if value, ok := f.Data.(TokenUsage); ok {
				usage = value
			}
		case frameFinish:
			finishReason, _ = f.Data.(string)
		}
		return nil
	})
	if usage.InputTokens == 0 && usage.OutputTokens == 0 {
		for _, message := range messages {
			usage.InputTokens += len([]rune(message.Content))
		}
		usage.OutputTokens = len([]rune(sb.String()))
		usage.Estimated = true
	}
	return ChatResult{Text: sb.String(), Reasoning: reasoning.String(), Usage: usage, FinishReason: finishReason}, err
}

/* intOption 从补全参数里取整数；宿主经 YAML/JSON 传入时数值是 float64 或 json.Number，一律兼容 by:Leftyer dt:2024-08-06 */
func intOption(opts map[string]any, key string) (int, bool) {
	switch v := opts[key].(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return int(n), true
		}
	}
	return 0, false
}

/* floatOption 从补全参数里取浮点数，同样兼容 int / int64 / json.Number by:Leftyer dt:2024-08-06 */
func floatOption(opts map[string]any, key string) (float64, bool) {
	switch v := opts[key].(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case json.Number:
		if f, err := v.Float64(); err == nil {
			return f, true
		}
	}
	return 0, false
}

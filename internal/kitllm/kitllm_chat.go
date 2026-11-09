/* kitllm_chat.go 双协议对话入口与 Token 估算 by:Leftyer dt:2026-11-09 */

package kitllm

import (
	"context"
	"strings"
)

/** ChatStream 统一流式对话入口：Ollama 走 NDJSON，其余 Provider 走 OpenAI SSE */
func ChatStream(
	ctx context.Context,
	provider, baseURL, apiKey, model string,
	messages []Message,
	tools []Tool,
	format any,
	opts map[string]any,
	keepAlive string,
	onFrame func(Frame) error,
) error {
	if onFrame == nil {
		onFrame = func(Frame) error { return nil }
	}
	if strings.ToLower(provider) == "ollama" {
		return chatStreamOllama(ctx, baseURL, model, messages, tools, format, opts, keepAlive, onFrame)
	}
	return chatStreamOpenAI(ctx, baseURL, apiKey, model, messages, tools, format, opts, onFrame)
}

/** Chat 非流式对话并返回实际或估算的 Token 使用量 */
func Chat(
	ctx context.Context,
	provider, baseURL, apiKey, model string,
	messages []Message,
	format any,
	opts map[string]any,
	keepAlive string,
) (ChatResult, error) {
	var sb strings.Builder
	usage := TokenUsage{}
	finishReason := ""
	err := ChatStream(ctx, provider, baseURL, apiKey, model, messages, nil, format, opts, keepAlive, func(f Frame) error {
		switch f.Type {
		case "token":
			sb.WriteString(f.Delta)
		case "usage":
			if value, ok := f.Data.(TokenUsage); ok {
				usage = value
			}
		case "finish":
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
	return ChatResult{Text: sb.String(), Usage: usage, FinishReason: finishReason}, err
}

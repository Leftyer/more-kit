/* kitllm_chat_openai.go OpenAI 兼容 SSE 流式解析 by:Leftyer dt:2026-11-09 */

package kitllm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

/** OpenAI /v1/chat/completions 请求体 */
type openAIRequest struct {
	Model           string            `json:"model"`
	Messages        []Message         `json:"messages"`
	Stream          bool              `json:"stream"`
	StreamOptions   map[string]any    `json:"stream_options,omitempty"`
	Tools           []Tool            `json:"tools,omitempty"`
	Temperature     float64           `json:"temperature,omitempty"`
	MaxTokens       int               `json:"max_tokens,omitempty"`
	ResponseFmt     any               `json:"response_format,omitempty"`
	ReasoningEffort string            `json:"reasoning_effort,omitempty"`
	Thinking        map[string]string `json:"thinking,omitempty"`
}

/** OpenAI SSE 单行响应 */
type openAIChunk struct {
	Choices []struct {
		Delta struct {
			Content   string     `json:"content"`
			ToolCalls []ToolCall `json:"tool_calls,omitempty"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *TokenUsage `json:"usage"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

/** chatStreamOpenAI 解析 DeepSeek、Kimi 等 OpenAI 兼容 SSE 响应 */
func chatStreamOpenAI(
	ctx context.Context,
	baseURL, apiKey, model string,
	messages []Message,
	tools []Tool,
	format any,
	opts map[string]any,
	onFrame func(Frame) error,
) error {
	if format != nil && len(tools) > 0 {
		return errors.New("llm: format 与 tools 互斥")
	}
	reqBody := openAIRequest{
		Model: model, Messages: messages, Stream: true,
		StreamOptions: map[string]any{"include_usage": true}, Tools: tools,
	}
	if opts != nil {
		if v, ok := opts["temperature"].(float64); ok {
			reqBody.Temperature = v
		}
		if v, ok := opts["num_predict"].(int); ok {
			reqBody.MaxTokens = v
		}
		if v, ok := opts["reasoning_effort"].(string); ok && v != "" {
			switch v {
			case "low", "high", "max":
				reqBody.ReasoningEffort = v
				reqBody.Thinking = map[string]string{"type": "enabled"}
			default:
				return fmt.Errorf("llm: 不支持的推理强度 %q，仅允许 low / high / max", v)
			}
		}
	}
	if format != nil {
		reqBody.ResponseFmt = map[string]any{"type": "json_object"}
	}

	raw, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}
	url := strings.TrimRight(baseURL, "/") + "/chat/completions"
	if !strings.HasSuffix(baseURL, "/v1") && !strings.Contains(baseURL, "/v1/") {
		url = strings.TrimRight(baseURL, "/") + "/v1/chat/completions"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("http %d: %s", resp.StatusCode, string(errBody))
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			return nil
		}
		var chunk openAIChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if chunk.Error.Message != "" {
			return fmt.Errorf("remote error: %s", chunk.Error.Message)
		}
		if chunk.Usage != nil {
			if err := onFrame(Frame{Type: "usage", Data: *chunk.Usage}); err != nil {
				return err
			}
		}
		if len(chunk.Choices) > 0 {
			choice := chunk.Choices[0]
			for _, tc := range choice.Delta.ToolCalls {
				if err := onFrame(Frame{Type: "tool_call", Data: tc}); err != nil {
					return err
				}
			}
			if choice.Delta.Content != "" {
				if err := onFrame(Frame{Type: "token", Delta: choice.Delta.Content}); err != nil {
					return err
				}
			}
			if choice.FinishReason != "" {
				if err := onFrame(Frame{Type: "finish", Data: choice.FinishReason}); err != nil {
					return err
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return io.ErrUnexpectedEOF
}

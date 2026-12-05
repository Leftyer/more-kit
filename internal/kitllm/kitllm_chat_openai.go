/* kitllm_chat_openai.go OpenAI 兼容 SSE 流式解析 by:Leftyer dt:2024-08-06 */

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

/* OpenAI /v1/chat/completions 请求体 */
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
	/* 以下三个字段是关闭思考的多厂商兼容写法：DashScope/vLLM 认 enable_thinking，SGLang 认 chat_template_kwargs */
	EnableThinking     *bool          `json:"enable_thinking,omitempty"`
	ChatTemplateKwargs map[string]any `json:"chat_template_kwargs,omitempty"`
}

/* OpenAI SSE 单行响应 */
type openAIChunk struct {
	Choices []struct {
		Delta struct {
			Content          string     `json:"content"`
			ReasoningContent string     `json:"reasoning_content"`
			ToolCalls        []ToolCall `json:"tool_calls,omitempty"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *TokenUsage `json:"usage"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

/* chatStreamOpenAI 解析 DeepSeek、Kimi、goinfer 等 OpenAI 兼容 SSE 响应 by:Leftyer dt:2024-08-06 */
func chatStreamOpenAI(
	ctx context.Context,
	provider, baseURL, apiKey, model string,
	messages []Message,
	tools []Tool,
	format any,
	opts map[string]any,
	onFrame func(Frame) error,
) error {
	if format != nil && len(tools) > 0 {
		return errors.New(`llm: format 与 tools 互斥`)
	}
	reqBody := openAIRequest{Model: model, Messages: messages, Stream: true, StreamOptions: map[string]any{`include_usage`: true}, Tools: tools}
	if opts != nil {
		if v, ok := floatOption(opts, `temperature`); ok {
			reqBody.Temperature = v
		}
		if v, ok := intOption(opts, `num_predict`); ok {
			reqBody.MaxTokens = v
		}
		if v, ok := opts[`reasoning_effort`].(string); ok && v != `` {
			switch v {
			case `low`, `high`, `max`:
				reqBody.ReasoningEffort = v
				reqBody.Thinking = map[string]string{`type`: `enabled`}
			case `off`:
				/* 关闭思考：同时携带 GLM/DashScope 的 thinking 与 Qwen/vLLM/SGLang 的兼容字段，不支持的厂商会忽略或报错回退 */
				disabled := false
				reqBody.Thinking = map[string]string{`type`: `disabled`}
				reqBody.EnableThinking = &disabled
				reqBody.ChatTemplateKwargs = map[string]any{`enable_thinking`: false}
			default:
				return fmt.Errorf(`llm: 不支持的推理强度 %q，仅允许 off / low / high / max`, v)
			}
		}
	}
	if format != nil || opts[`response_format`] != nil {
		/* 调用方显式给出 response_format 时原样透传，否则退回宽松的 json_object，兼容只认 json_object 的云端接口 */
		if raw, ok := opts[`response_format`]; ok {
			reqBody.ResponseFmt = raw
		} else {
			reqBody.ResponseFmt = map[string]any{`type`: `json_object`}
		}
	}

	raw, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf(`序列化 OpenAI 对话请求体: %w`, err)
	}
	url := strings.TrimRight(baseURL, `/`) + `/chat/completions`
	if !strings.HasSuffix(baseURL, `/v1`) && !strings.Contains(baseURL, `/v1/`) {
		url = strings.TrimRight(baseURL, `/`) + `/v1/chat/completions`
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf(`构建 OpenAI 对话请求: %w`, err)
	}
	req.Header.Set(`Content-Type`, `application/json`)
	req.Header.Set(`Authorization`, `Bearer `+apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf(`请求 OpenAI 对话接口 %s: %w`, url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf(`http %d: %s`, resp.StatusCode, string(errBody))
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	sawFinish := false
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, `data: `) {
			continue
		}
		data := strings.TrimPrefix(line, `data: `)
		if data == `[DONE]` {
			return nil
		}
		var chunk openAIChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if chunk.Error.Message != `` {
			return fmt.Errorf(`remote error: %s`, chunk.Error.Message)
		}
		if chunk.Usage != nil {
			if err := onFrame(Frame{Type: frameUsage, Data: *chunk.Usage}); err != nil {
				return fmt.Errorf(`推送 usage 帧（模型 %s）: %w`, model, err)
			}
		}
		if len(chunk.Choices) > 0 {
			choice := chunk.Choices[0]
			for _, tc := range choice.Delta.ToolCalls {
				if err := onFrame(Frame{Type: frameToolCall, Data: tc}); err != nil {
					return fmt.Errorf(`推送工具调用帧（模型 %s）: %w`, model, err)
				}
			}
			/* DeepSeek R1、GLM、Qwen3 等思考型模型把推理过程放在 reasoning_content，正文可能被思考耗尽输出预算 */
			if choice.Delta.ReasoningContent != `` {
				if err := onFrame(Frame{Type: frameReasoning, Delta: choice.Delta.ReasoningContent}); err != nil {
					return fmt.Errorf(`推送思考帧（模型 %s）: %w`, model, err)
				}
			}
			if choice.Delta.Content != `` {
				if err := onFrame(Frame{Type: frameToken, Delta: choice.Delta.Content}); err != nil {
					return fmt.Errorf(`推送增量文本帧（模型 %s）: %w`, model, err)
				}
			}
			if choice.FinishReason != `` {
				sawFinish = true
				if err := onFrame(Frame{Type: frameFinish, Data: choice.FinishReason}); err != nil {
					return fmt.Errorf(`推送结束帧（模型 %s）: %w`, model, err)
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf(`读取 OpenAI SSE 响应流（模型 %s）: %w`, model, err)
	}
	/* 部分兼容实现给出 finish_reason 后直接关流、不发 [DONE]，此时正文已完整，不能当异常 */
	if sawFinish {
		return nil
	}
	return io.ErrUnexpectedEOF
}

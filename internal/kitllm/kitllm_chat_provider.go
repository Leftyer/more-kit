/** kitllm_chat_provider.go 对话流式解析：Ollama NDJSON 与 OpenAI 兼容 SSE by:Leftyer dt:2024-08-06 */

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

/** 统一发请求并校验状态码：非 2xx 限长读错误体后连同状态码一起转 error，调用方只关心成功分支 by:Leftyer dt:2026-12-23 */
func send(req *http.Request, failPrefix string) (*http.Response, error) {
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(`%s: %w`, failPrefix, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer func() { _ = resp.Body.Close() }()
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf(`%s，http %d: %s`, failPrefix, resp.StatusCode, string(errBody))
	}
	return resp, nil
}

/** Ollama /api/chat 请求体 by:Leftyer dt:2024-08-06 */
type chatRequest struct {
	Model     string         `json:"model"`
	Messages  []Message      `json:"messages"`
	Stream    bool           `json:"stream"`
	Format    any            `json:"format,omitempty"`
	Tools     []Tool         `json:"tools,omitempty"`
	Options   map[string]any `json:"options,omitempty"`
	KeepAlive string         `json:"keep_alive,omitempty"`
	Think     *bool          `json:"think,omitempty"`
}

/** Ollama NDJSON 单行响应 by:Leftyer dt:2024-08-06 */
type ollamaChunk struct {
	Message struct {
		Role      string     `json:"role"`
		Content   string     `json:"content"`
		Thinking  string     `json:"thinking,omitempty"`
		ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	} `json:"message"`
	Done            bool   `json:"done"`
	DoneReason      string `json:"done_reason"`
	Error           string `json:"error,omitempty"`
	PromptEvalCount int    `json:"prompt_eval_count"`
	EvalCount       int    `json:"eval_count"`
}

/** 解析 Ollama /api/chat NDJSON by:Leftyer dt:2024-08-06 */
func chatStreamOllama(ctx context.Context, baseURL, model string, messages []Message, tools []Tool, format any, opts map[string]any, keepAlive string, onFrame func(Frame) error) error {
	if format != nil && len(tools) > 0 {
		return errors.New(`llm: format 与 tools 互斥`)
	}
	think := false
	if v, ok := opts[`think`].(bool); ok {
		think = v
	}
	body := chatRequest{Model: model, Messages: messages, Stream: true, Format: format, Tools: tools, Options: opts, KeepAlive: keepAlive, Think: &think}
	raw, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf(`marshal: %w`, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, `/`)+`/api/chat`, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf(`构建 Ollama 对话请求: %w`, err)
	}
	req.Header.Set(`Content-Type`, `application/json`)
	resp, err := send(req, fmt.Sprintf(`请求 Ollama 对话接口（模型 %s）`, model))
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	dec := json.NewDecoder(resp.Body)
	for {
		var chunk ollamaChunk
		if err := dec.Decode(&chunk); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return fmt.Errorf(`解析 Ollama NDJSON 帧（模型 %s）: %w`, model, err)
		}
		if chunk.Error != `` {
			return fmt.Errorf(`remote error: %s`, chunk.Error)
		}
		for _, tc := range chunk.Message.ToolCalls {
			if err := onFrame(Frame{Type: frameToolCall, Data: tc}); err != nil {
				return fmt.Errorf(`推送工具调用帧（模型 %s）: %w`, model, err)
			}
		}
		if chunk.Message.Thinking != `` {
			if err := onFrame(Frame{Type: frameReasoning, Delta: chunk.Message.Thinking}); err != nil {
				return fmt.Errorf(`推送思考帧（模型 %s）: %w`, model, err)
			}
		}
		if chunk.Message.Content != `` {
			if err := onFrame(Frame{Type: frameToken, Delta: chunk.Message.Content}); err != nil {
				return fmt.Errorf(`推送增量文本帧（模型 %s）: %w`, model, err)
			}
		}
		if chunk.Done {
			if err := onFrame(Frame{Type: frameFinish, Data: chunk.DoneReason}); err != nil {
				return fmt.Errorf(`推送结束帧（模型 %s）: %w`, model, err)
			}
			usage := TokenUsage{InputTokens: chunk.PromptEvalCount, OutputTokens: chunk.EvalCount}
			return onFrame(Frame{Type: frameUsage, Data: usage})
		}
	}
	return fmt.Errorf(`响应流提前结束：Ollama 模型 %s 未返回 done 帧: %w`, model, io.ErrUnexpectedEOF)
}

/** OpenAI /v1/chat/completions 请求体 by:Leftyer dt:2024-08-06 */
type openAIRequest struct {
	Model              string            `json:"model"`
	Messages           []Message         `json:"messages"`
	Stream             bool              `json:"stream"`
	StreamOptions      map[string]any    `json:"stream_options,omitempty"`
	Tools              []Tool            `json:"tools,omitempty"`
	Temperature        float64           `json:"temperature,omitempty"`
	MaxTokens          int               `json:"max_tokens,omitempty"`
	ResponseFmt        any               `json:"response_format,omitempty"`
	ReasoningEffort    string            `json:"reasoning_effort,omitempty"`
	Thinking           map[string]string `json:"thinking,omitempty"`
	EnableThinking     *bool             `json:"enable_thinking,omitempty"`
	ChatTemplateKwargs map[string]any    `json:"chat_template_kwargs,omitempty"`
}

/** OpenAI SSE 单行响应 by:Leftyer dt:2024-08-06 */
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

/** 解析 DeepSeek、Kimi、goinfer 等 OpenAI 兼容 SSE 响应 by:Leftyer dt:2024-08-06 */
func chatStreamOpenAI(ctx context.Context, baseURL, apiKey, model string, messages []Message, tools []Tool, format any, opts map[string]any, onFrame func(Frame) error) error {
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

	resp, err := send(req, fmt.Sprintf(`请求 OpenAI 对话接口 %s`, url))
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	br := bufio.NewReaderSize(resp.Body, 64*1024)
	sawFinish := false
	emit := func(chunk openAIChunk) error {
		if chunk.Error.Message != `` {
			return fmt.Errorf(`remote error: %s`, chunk.Error.Message)
		}
		if chunk.Usage != nil {
			if err := onFrame(Frame{Type: frameUsage, Data: *chunk.Usage}); err != nil {
				return fmt.Errorf(`推送 usage 帧（模型 %s）: %w`, model, err)
			}
		}
		if len(chunk.Choices) == 0 {
			return nil
		}
		choice := chunk.Choices[0]
		for _, tc := range choice.Delta.ToolCalls {
			if err := onFrame(Frame{Type: frameToolCall, Data: tc}); err != nil {
				return fmt.Errorf(`推送工具调用帧（模型 %s）: %w`, model, err)
			}
		}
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
		return nil
	}
	for {
		line, readErr := br.ReadString('\n')
		for pending := line; pending != ``; {
			_, after, ok := strings.Cut(pending, `data:`)
			if !ok {
				break
			}
			pending = strings.TrimLeft(after, ` `)
			if strings.HasPrefix(pending, `[DONE]`) {
				return nil
			}
			dec := json.NewDecoder(strings.NewReader(pending))
			var chunk openAIChunk
			if err := dec.Decode(&chunk); err != nil {
				break
			}
			pending = pending[dec.InputOffset():]
			if err := emit(chunk); err != nil {
				return err
			}
		}
		if readErr != nil {
			if readErr != io.EOF {
				return fmt.Errorf(`读取 OpenAI SSE 响应流（模型 %s）: %w`, model, readErr)
			}
			break
		}
	}
	if sawFinish {
		return nil
	}
	return io.ErrUnexpectedEOF
}

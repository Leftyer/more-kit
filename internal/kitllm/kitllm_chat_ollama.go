/* kitllm_chat_ollama.go Ollama NDJSON 流式解析 by:Leftyer dt:2024-08-06 */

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

/* Ollama /api/chat 请求体 */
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

/* Ollama NDJSON 单行响应 */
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

/* chatStreamOllama 解析 Ollama /api/chat NDJSON；format 与 tools 互斥 by:Leftyer dt:2024-08-06 */
func chatStreamOllama(
	ctx context.Context,
	baseURL, model string,
	messages []Message,
	tools []Tool,
	format any,
	opts map[string]any,
	keepAlive string,
	onFrame func(Frame) error,
) error {
	if format != nil && len(tools) > 0 {
		return errors.New(`llm: format 与 tools 互斥`)
	}
	/* 默认关闭思考以省算力；调用方在 opts 里显式给 think=true 时必须放行，否则思考型模型永远出不了推理 */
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
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf(`请求 Ollama 对话接口（模型 %s）: %w`, model, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf(`http %d: %s`, resp.StatusCode, string(errBody))
	}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var chunk ollamaChunk
		if err := json.Unmarshal(line, &chunk); err != nil {
			return fmt.Errorf(`解析 Ollama NDJSON 行（模型 %s）: %w`, model, err)
		}
		if chunk.Error != `` {
			return fmt.Errorf(`remote error: %s`, chunk.Error)
		}
		for _, tc := range chunk.Message.ToolCalls {
			if err := onFrame(Frame{Type: frameToolCall, Data: tc}); err != nil {
				return fmt.Errorf(`推送工具调用帧（模型 %s）: %w`, model, err)
			}
		}
		/* think=true 时思考内容走 message.thinking，与正文分开推，前端才能折叠展示 */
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
	if err := scanner.Err(); err != nil {
		return fmt.Errorf(`读取 Ollama NDJSON 响应流（模型 %s）: %w`, model, err)
	}
	/* 连接正常关闭但始终没等到 done 帧：服务端半途收尾，不能让调用方把半截回答当完整结果 */
	return fmt.Errorf(`响应流提前结束：Ollama 模型 %s 未返回 done 帧: %w`, model, io.ErrUnexpectedEOF)
}

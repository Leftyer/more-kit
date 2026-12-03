/* kitllm_chat_ollama_test.go Ollama 思考帧与流提前结束用例 by:Leftyer dt:2026-12-04 */

package kitllm

import (
	"context"
	"strings"
	"testing"
)

/* TestChatOllamaReasoningFrames 思考内容走 message.thinking，必须作为 reasoning 帧单独推出 by:Leftyer dt:2026-12-04 */
func TestChatOllamaReasoningFrames(t *testing.T) {
	payload := "{\"message\":{\"thinking\":\"先想\"},\"done\":false}\n" +
		"{\"message\":{\"content\":\"答案\"},\"done\":false}\n" +
		"{\"message\":{\"content\":\"\"},\"done\":true,\"done_reason\":\"stop\",\"prompt_eval_count\":5,\"eval_count\":3}\n"
	srv, _ := sseServer(t, payload)

	var reasoning, text []string
	err := ChatStream(context.Background(), "ollama", srv.URL, "", "qwen3",
		[]Message{{Role: "user", Content: "hi"}}, nil, nil, map[string]any{"think": true}, "",
		func(f Frame) error {
			switch f.Type {
			case frameReasoning:
				reasoning = append(reasoning, f.Delta)
			case frameToken:
				text = append(text, f.Delta)
			}
			return nil
		})
	if err != nil {
		t.Fatalf("调用失败: %v", err)
	}
	if strings.Join(reasoning, "") != "先想" {
		t.Fatalf("思考帧未推出: %v", reasoning)
	}
	if strings.Join(text, "") != "答案" {
		t.Fatalf("正文帧不符: %v", text)
	}
}

/* TestChatStreamOllamaMissingDone 无 done 帧就断流时必须报错并带模型名，不能当完整回答 by:Leftyer dt:2026-12-04 */
func TestChatStreamOllamaMissingDone(t *testing.T) {
	srv, _ := sseServer(t, "{\"message\":{\"content\":\"半\"},\"done\":false}\n")
	err := ChatStream(context.Background(), "ollama", srv.URL, "", "qwen3",
		[]Message{{Role: "user", Content: "hi"}}, nil, nil, nil, "", func(Frame) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "qwen3") || !strings.Contains(err.Error(), "done") {
		t.Fatalf("期望带模型名的断流错误，实际 %v", err)
	}
}

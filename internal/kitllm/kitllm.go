/** kitllm.go 通用模型对话类型、路由配置与 Ollama 状态 by:Leftyer dt:2024-08-06 */

package kitllm

/** Frame 流式帧；Type 取值 token / reasoning / tool_call / usage / finish by:Leftyer dt:2024-08-06 */
type Frame struct {
	Type  string
	Delta string
	Data  any
}

/** Message 统一对话消息；Ollama NDJSON 与 OpenAI SSE 共用同一结构 by:Leftyer dt:2024-08-06 */
type Message struct {
	Role      string     `json:"role"`
	Content   string     `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

/** ToolCall 一次工具调用；Arguments 为模型原始 JSON 参数，未做类型约束 by:Leftyer dt:2024-08-06 */
type ToolCall struct {
	Function FunctionCall `json:"function"`
}

/** FunctionCall 工具调用函数体；Name 为工具名，Arguments 保持模型原始输出 by:Leftyer dt:2024-08-06 */
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments any    `json:"arguments"`
}

/** Tool 工具声明；Type 固定为 function，Function 为函数签名 by:Leftyer dt:2024-08-06 */
type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

/** ToolFunction 工具函数签名；Parameters 为 JSON Schema，由调用方提供 by:Leftyer dt:2024-08-06 */
type ToolFunction struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  any    `json:"parameters"`
}

/** TokenUsage Token 用量；Estimated=true 表示按字符数估算，非服务端返回 by:Leftyer dt:2024-08-06 */
type TokenUsage struct {
	InputTokens  int  `json:"prompt_tokens"`
	OutputTokens int  `json:"completion_tokens"`
	Estimated    bool `json:"estimated"`
}

/** ChatResult 非流式调用结果；Usage 在服务端未返回时为按字符数估算，Reasoning 为思考型模型的思考过程文本 by:Leftyer dt:2024-08-06 */
type ChatResult struct {
	Text         string
	Reasoning    string
	Usage        TokenUsage
	FinishReason string
}

/** ModelEntry 模型条目及其角色、能力和默认补全参数 by:Leftyer dt:2024-08-06 */
type ModelEntry struct {
	Name string `yaml:"name"`
	/** 可选厂商：ollama / deepseek / kimi by:Leftyer dt:2024-08-06 */
	Provider                 string            `yaml:"provider"`
	Model                    string            `yaml:"model"`
	APIBase                  string            `yaml:"apiBase"`
	APIKey                   string            `yaml:"apiKey"`
	Roles                    []string          `yaml:"roles"`
	Capabilities             ModelCapabilities `yaml:"capabilities"`
	DefaultCompletionOptions CompletionOptions `yaml:"defaultCompletionOptions"`
	SystemPrompt             string            `yaml:"systemPrompt"`
}

/** CompletionOptions 默认补全参数 by:Leftyer dt:2024-08-06 */
type CompletionOptions struct {
	Temperature   float64 `yaml:"temperature"`
	ContextLength int     `yaml:"contextLength"`
	MaxTokens     int     `yaml:"maxTokens"`
	/** 云端推理强度：low / high / max by:Leftyer dt:2024-08-06 */
	ReasoningEffort string `yaml:"reasoningEffort"`
}

/** ModelCapabilities 模型结构化输出与工具调用能力声明 by:Leftyer dt:2024-08-06 */
type ModelCapabilities struct {
	StructuredOutput bool `yaml:"structuredOutput"`
	Tools            bool `yaml:"tools"`
}

/** OllamaStatus Ollama 安装与服务状态 by:Leftyer dt:2024-08-06 */
type OllamaStatus struct {
	Installed  bool   `json:"installed"`
	Running    bool   `json:"running"`
	Version    string `json:"version"`
	Message    string `json:"message"`
	InstallURL string `json:"installUrl"`
}

/** OllamaLoadedModel Ollama 当前已加载模型及实际资源占用 by:Leftyer dt:2024-08-06 */
type OllamaLoadedModel struct {
	Name      string `json:"name"`
	Model     string `json:"model"`
	SizeMB    int    `json:"sizeMB"`
	VRAMMB    int    `json:"vramMB"`
	ExpiresAt string `json:"expiresAt,omitempty"`
}

/** OnlineModelsResult 线上模型库分页结果 by:Leftyer dt:2024-08-06 */
type OnlineModelsResult struct {
	List    []string `json:"list"`
	HasMore bool     `json:"hasMore"`
	Offline bool     `json:"offline"`
}

/** PullProgress 模型拉取进度回调；total 为 0 表示未知 by:Leftyer dt:2024-08-06 */
type PullProgress func(name, status string, completed, total int64)

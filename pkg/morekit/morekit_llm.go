/** morekit_llm.go 大模型对话、Ollama 安装与线上模型库门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"

	"github.com/LeftyerPro/more-kit/internal/kitllm"
)

/**---------------  大模型 --------------- by:Leftyer dt:2024-08-06 */

type (
	/** LLMMessage 跨 Provider 的对话消息 by:Leftyer dt:2024-08-06 */
	LLMMessage = kitllm.Message
	/** LLMToolCall 模型返回的一次工具调用 by:Leftyer dt:2024-08-06 */
	LLMToolCall = kitllm.ToolCall
	/** LLMFunctionCall 工具函数名与原始参数 by:Leftyer dt:2024-08-06 */
	LLMFunctionCall = kitllm.FunctionCall
	/** LLMTool 可提供给模型的工具声明 by:Leftyer dt:2024-08-06 */
	LLMTool = kitllm.Tool
	/** LLMToolFunction 工具函数签名与 JSON Schema by:Leftyer dt:2024-08-06 */
	LLMToolFunction = kitllm.ToolFunction
	/** LLMTokenUsage 实际或估算的 Token 用量 by:Leftyer dt:2024-08-06 */
	LLMTokenUsage = kitllm.TokenUsage
	/** LLMChatResult 聚合后的非流式对话结果 by:Leftyer dt:2024-08-06 */
	LLMChatResult = kitllm.ChatResult
	/** LLMFrame 不包含宿主任务 ID 的通用流式帧 by:Leftyer dt:2024-08-06 */
	LLMFrame = kitllm.Frame
	/** LLMModelEntry 模型路由与默认补全配置 by:Leftyer dt:2024-08-06 */
	LLMModelEntry = kitllm.ModelEntry
	/** LLMCompletionOptions 模型默认补全参数 by:Leftyer dt:2024-08-06 */
	LLMCompletionOptions = kitllm.CompletionOptions
	/** LLMModelCapabilities 模型能力声明 by:Leftyer dt:2024-08-06 */
	LLMModelCapabilities = kitllm.ModelCapabilities
	/** LLMResolver 角色到模型的内存路由 by:Leftyer dt:2024-08-06 */
	LLMResolver = kitllm.Resolver
	/** LLMResolvedModel 指定角色的完整模型配置 by:Leftyer dt:2024-08-06 */
	LLMResolvedModel = kitllm.ResolvedModel
	/** LLMOllamaStatus Ollama 安装与服务状态 by:Leftyer dt:2024-08-06 */
	LLMOllamaStatus = kitllm.OllamaStatus
	/** LLMOllamaLoadedModel 已加载模型的内存占用 by:Leftyer dt:2024-08-06 */
	LLMOllamaLoadedModel = kitllm.OllamaLoadedModel
	/** LLMOnlineModelsResult 线上模型库分页结果 by:Leftyer dt:2024-08-06 */
	LLMOnlineModelsResult = kitllm.OnlineModelsResult
	/** LLMPullProgress 模型拉取原始字节进度回调 by:Leftyer dt:2024-08-06 */
	LLMPullProgress = kitllm.PullProgress
)

/** LLMChatStream 按 Provider 执行 Ollama NDJSON 或 OpenAI SSE 流式对话 by:Leftyer dt:2024-08-06 */
func LLMChatStream(ctx context.Context, provider, baseURL, apiKey, model string, messages []LLMMessage, tools []LLMTool, format any, opts map[string]any, keepAlive string, onFrame func(LLMFrame) error) error {
	return kitllm.ChatStream(ctx, provider, baseURL, apiKey, model, messages, tools, format, opts, keepAlive, onFrame)
}

/** LLMChat 聚合完整回复并返回实际或估算的 Token 用量 by:Leftyer dt:2024-08-06 */
func LLMChat(ctx context.Context, provider, baseURL, apiKey, model string, messages []LLMMessage, format any, opts map[string]any, keepAlive string) (LLMChatResult, error) {
	return kitllm.Chat(ctx, provider, baseURL, apiKey, model, messages, format, opts, keepAlive)
}

/** LLMListModels 查询 Ollama 或 OpenAI 兼容服务的模型名 by:Leftyer dt:2024-08-06 */
func LLMListModels(ctx context.Context, provider, baseURL, apiKey string) ([]string, error) {
	return kitllm.ListModels(ctx, provider, baseURL, apiKey)
}

/** LLMNewResolver 装配角色路由并拒绝重复角色 by:Leftyer dt:2024-08-06 */
func LLMNewResolver(ctx context.Context, models []LLMModelEntry) (*LLMResolver, error) {
	return kitllm.NewResolver(ctx, models)
}

/** LLMCheckOllama 检测 Ollama 安装与 API 服务状态 by:Leftyer dt:2024-08-06 */
func LLMCheckOllama(ctx context.Context, baseURL string) LLMOllamaStatus {
	return kitllm.CheckOllama(ctx, baseURL)
}

/** LLMInstallOllama 安装或启动 Ollama 后重新检测 by:Leftyer dt:2024-08-06 */
func LLMInstallOllama(ctx context.Context, baseURL string) LLMOllamaStatus {
	return kitllm.InstallOllama(ctx, baseURL)
}

/** LLMValidateOllamaModel 验证模型可运行并在结束后卸载 by:Leftyer dt:2024-08-06 */
func LLMValidateOllamaModel(ctx context.Context, baseURL, model string) error {
	return kitllm.ValidateOllamaModel(ctx, baseURL, model)
}

/** LLMListLoadedOllamaModels 查询当前已加载模型及资源占用 by:Leftyer dt:2024-08-06 */
func LLMListLoadedOllamaModels(ctx context.Context, baseURL string) ([]LLMOllamaLoadedModel, error) {
	return kitllm.ListLoadedOllamaModels(ctx, baseURL)
}

/** LLMUnloadOllamaModel 从内存卸载模型但保留本地文件 by:Leftyer dt:2024-08-06 */
func LLMUnloadOllamaModel(ctx context.Context, baseURL, model string) error {
	return kitllm.UnloadOllamaModel(ctx, baseURL, model)
}

/** LLMGetOnlineModels 查询 Ollama 官网模型及 Tag 分页 by:Leftyer dt:2024-08-06 */
func LLMGetOnlineModels(ctx context.Context, keyword, sortBy string, page int) (*LLMOnlineModelsResult, error) {
	return kitllm.GetOnlineModels(ctx, keyword, sortBy, page)
}

/** LLMPullModel 拉取模型并上报原始字节进度 by:Leftyer dt:2024-08-06 */
func LLMPullModel(ctx context.Context, baseURL, name string, onProgress LLMPullProgress) error {
	return kitllm.PullModel(ctx, baseURL, name, onProgress)
}

/** LLMDeleteModel 删除本地模型文件 by:Leftyer dt:2024-08-06 */
func LLMDeleteModel(ctx context.Context, baseURL, name string) error {
	return kitllm.DeleteModel(ctx, baseURL, name)
}

/** LLMSetLogger 在宿主初始化时注入模型安装与验证日志 by:Leftyer dt:2024-08-06 */
func LLMSetLogger(logger func(format string, args ...any)) {
	kitllm.SetLogger(logger)
}

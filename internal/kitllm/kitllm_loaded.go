/* kitllm_loaded.go Ollama 已加载模型查询与内存卸载 by:Leftyer dt:2024-08-06 */

package kitllm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

/* ListLoadedOllamaModels 查询 Ollama 当前已加载模型及实际内存占用 by:Leftyer dt:2024-08-06 */
func ListLoadedOllamaModels(ctx context.Context, baseURL string) ([]OllamaLoadedModel, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, `/`)+`/api/ps`, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf(`查询 Ollama 已加载模型失败：%w`, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(`查询 Ollama 已加载模型失败：HTTP %d`, resp.StatusCode)
	}
	var result struct {
		Models []struct {
			Name      string `json:"name"`
			Model     string `json:"model"`
			Size      int64  `json:"size"`
			SizeVRAM  int64  `json:"size_vram"`
			ExpiresAt string `json:"expires_at"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf(`解析 Ollama 已加载模型失败：%w`, err)
	}
	models := make([]OllamaLoadedModel, 0, len(result.Models))
	for _, model := range result.Models {
		models = append(models, OllamaLoadedModel{Name: model.Name, Model: model.Model, SizeMB: bytesToMB(model.Size), VRAMMB: bytesToMB(model.SizeVRAM), ExpiresAt: model.ExpiresAt})
	}
	return models, nil
}

/* UnloadOllamaModel 仅从内存卸载指定模型，不删除本地模型文件 by:Leftyer dt:2024-08-06 */
func UnloadOllamaModel(ctx context.Context, baseURL, model string) error {
	model = strings.TrimSpace(model)
	if model == `` {
		return fmt.Errorf(`卸载 Ollama 模型失败：模型名为空`)
	}
	body, err := json.Marshal(map[string]any{`model`: model, `keep_alive`: 0, `stream`: false})
	if err != nil {
		return fmt.Errorf(`序列化卸载 Ollama 模型 %s 的请求: %w`, model, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, `/`)+`/api/generate`, strings.NewReader(string(body)))
	if err != nil {
		return fmt.Errorf(`构建卸载 Ollama 模型 %s 的请求: %w`, model, err)
	}
	req.Header.Set(`Content-Type`, `application/json`)
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf(`卸载 Ollama 模型 %s 失败：%w`, model, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf(`卸载 Ollama 模型 %s 失败：HTTP %d`, model, resp.StatusCode)
	}
	/* Ollama 出错时同样回 200，错误写在 body 的 error 字段里，不看 body 等于把失败当成功 */
	var payload struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err == nil && payload.Error != `` {
		return fmt.Errorf(`卸载 Ollama 模型 %s 失败：%s`, model, payload.Error)
	}
	return nil
}

/* bytesToMB 字节转换为向上取整的 MB，避免小占用被忽略 by:Leftyer dt:2024-08-06 */
func bytesToMB(value int64) int {
	if value <= 0 {
		return 0
	}
	return int((value + 1024*1024 - 1) / (1024 * 1024))
}

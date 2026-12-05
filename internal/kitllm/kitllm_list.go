/* kitllm_list.go Ollama 与 OpenAI 兼容模型列表 by:Leftyer dt:2024-08-06 */

package kitllm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

var (
	/* 云端 /v1/models 列表请求，10s 超时 */
	showClient = &http.Client{Timeout: 10 * time.Second}
	/* Ollama /api/tags 列表请求，5s 超时 */
	tagsClient = &http.Client{Timeout: 5 * time.Second}
)

/* ListModels 获取模型列表（Ollama 走 tags，云端走 v1/models） by:Leftyer dt:2024-08-06 */
func ListModels(ctx context.Context, provider, baseURL, apiKey string) ([]string, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("模型服务地址不能为空")
	}
	if strings.ToLower(provider) == "ollama" {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/tags", nil)
		if err != nil {
			return nil, err
		}
		resp, err := tagsClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("查询 Ollama 模型列表失败：HTTP %d", resp.StatusCode)
		}
		var result struct {
			Models []struct {
				Name string `json:"name"`
			} `json:"models"`
			/* 出错时 status 仍是 200，错误放在 error 字段 */
			Error string `json:"error"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return nil, fmt.Errorf("解析 Ollama 模型列表失败：%w", err)
		}
		if result.Error != "" {
			return nil, fmt.Errorf("查询 Ollama 模型列表失败：%s", result.Error)
		}
		names := make([]string, 0, len(result.Models))
		for _, m := range result.Models {
			names = append(names, m.Name)
		}
		return names, nil
	}

	/* 云端模型列表（OpenAI 兼容） */
	url := baseURL + "/models"
	if !strings.HasSuffix(baseURL, "/v1") {
		url = baseURL + "/v1/models"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := showClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("models: http %d", resp.StatusCode)
	}
	var result struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(result.Data))
	for _, m := range result.Data {
		names = append(names, m.ID)
	}
	return names, nil
}

/* kitllm_online.go Ollama 线上模型库、拉取与删除 by:Leftyer dt:2026-11-09 */

package kitllm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	/* Ollama 官网库链接，同时匹配 /library/<name> 与 /library/<name>:<tag> */
	onlineLibraryLink = regexp.MustCompile(`<a href="/library/([^"]+)"`)
	/* 线上模型库列表请求，10s 超时 */
	onlineListClient = &http.Client{Timeout: 10 * time.Second}
	/* 线上模型 Tag 请求，5s 超时 */
	onlineTagClient = &http.Client{Timeout: 5 * time.Second}
)

/** GetOnlineModels 获取线上模型库，每次最多 10 个基础模型并并发展开 Tag */
func GetOnlineModels(ctx context.Context, keyword string, sortBy string, page int) (*OnlineModelsResult, error) {
	offline := &OnlineModelsResult{List: []string{}, HasMore: false, Offline: true}
	if page < 1 {
		page = 1
	}
	url := fmt.Sprintf("https://ollama.com/library?q=%s&sort=%s&page=%d", keyword, sortBy, page)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return offline, nil
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	resp, err := onlineListClient.Do(req)
	if err != nil {
		return offline, nil
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 {
		return offline, nil
	}
	body, _ := io.ReadAll(resp.Body)

	matches := onlineLibraryLink.FindAllStringSubmatch(string(body), -1)
	var baseModels []string
	seen := make(map[string]bool)
	for _, m := range matches {
		name := strings.TrimSpace(m[1])
		if name != "" && !strings.Contains(name, "/") && !strings.Contains(name, ":") && !seen[name] {
			seen[name] = true
			baseModels = append(baseModels, name)
		}
	}

	hasMore := len(baseModels) >= 10
	if len(baseModels) > 10 {
		baseModels = baseModels[:10]
	}

	var (
		wg          sync.WaitGroup
		mu          sync.Mutex
		finalModels []string
	)
	sem := make(chan struct{}, 5)

	for _, name := range baseModels {
		wg.Add(1)
		go func(n string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			tagURL := fmt.Sprintf("https://ollama.com/library/%s/tags", n)
			tReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, tagURL, nil)
			tReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
			tRes, tErr := onlineTagClient.Do(tReq)
			if tErr == nil && tRes.StatusCode == 200 {
				b, _ := io.ReadAll(tRes.Body)
				_ = tRes.Body.Close()
				tagMatches := onlineLibraryLink.FindAllStringSubmatch(string(b), -1)
				var tags []string
				for _, tm := range tagMatches {
					if len(tm) > 1 && strings.HasPrefix(tm[1], n+":") {
						tags = append(tags, tm[1])
					}
				}
				if len(tags) > 0 {
					mu.Lock()
					finalModels = append(finalModels, tags...)
					mu.Unlock()
					return
				}
			}
			mu.Lock()
			finalModels = append(finalModels, n)
			mu.Unlock()
		}(name)
	}
	wg.Wait()

	var uniqueModels []string
	seenFinal := make(map[string]bool)
	for _, m := range finalModels {
		if !seenFinal[m] {
			seenFinal[m] = true
			uniqueModels = append(uniqueModels, m)
		}
	}
	return &OnlineModelsResult{List: uniqueModels, HasMore: hasMore, Offline: false}, nil
}

/** PullModel 流式拉取模型，并通过回调上报原始字节进度 */
func PullModel(ctx context.Context, baseURL, name string, onProgress PullProgress) error {
	jsonBody, _ := json.Marshal(map[string]any{"name": name, "stream": true})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/api/pull", baseURL), bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 {
		return fmt.Errorf("下载失败，HTTP 状态: %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var chunk struct {
			Status    string `json:"status"`
			Total     int64  `json:"total"`
			Completed int64  `json:"completed"`
		}
		if err := json.Unmarshal(line, &chunk); err == nil && onProgress != nil {
			onProgress(name, chunk.Status, chunk.Completed, chunk.Total)
		}
	}
	return scanner.Err()
}

/** DeleteModel 删除本地模型文件 */
func DeleteModel(ctx context.Context, baseURL, name string) error {
	jsonBody, _ := json.Marshal(map[string]any{"name": name})
	req, err := http.NewRequestWithContext(
		ctx, http.MethodDelete, fmt.Sprintf("%s/api/delete", baseURL), bytes.NewBuffer(jsonBody),
	)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 {
		return fmt.Errorf("卸载失败，HTTP 状态: %d", resp.StatusCode)
	}
	return nil
}

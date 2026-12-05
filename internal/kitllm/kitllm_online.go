/* kitllm_online.go Ollama 线上模型库、拉取与删除 by:Leftyer dt:2024-08-06 */

package kitllm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"runtime/debug"
	"strconv"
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

const (
	/* onlineModelLimit ollama.com
	   在线列表一页最多展示的基础模型条数，达到该条数即认为还有下一页 */
	onlineModelLimit = 10
	/* onlineUserAgent 官网抓取固定 UA；Go 默认 UA 会被官网直接拒绝，列表与 Tag
	   页必须保持一致 */
	onlineUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64)"
)

/* GetOnlineModels 获取线上模型库，每次最多 10 个基础模型并并发展开 Tag by:Leftyer dt:2024-08-06 */
func GetOnlineModels(ctx context.Context, keyword string, sortBy string, page int) (*OnlineModelsResult, error) {
	offline := &OnlineModelsResult{List: []string{}, HasMore: false, Offline: true}
	if page < 1 {
		page = 1
	}
	/* 关键字带空格、&、中文时直接拼串会把查询串拆坏，交给 url.Values 编码 */
	query := url.Values{"page": {strconv.Itoa(page)}}
	if strings.TrimSpace(keyword) != "" {
		query.Set("q", keyword)
	}
	if sortBy = strings.TrimSpace(sortBy); sortBy != "" {
		query.Set("sort", sortBy)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ollamaBaseURL+"/library?"+query.Encode(), nil)
	if err != nil {
		return offline, nil
	}
	req.Header.Set("User-Agent", onlineUserAgent)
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

	hasMore := len(baseModels) >= onlineModelLimit
	if len(baseModels) > onlineModelLimit {
		baseModels = baseModels[:onlineModelLimit]
	}

	var (
		wg          sync.WaitGroup
		mu          sync.Mutex
		finalModels []string
	)
	sem := make(chan struct{}, 5)

	for _, name := range baseModels {
		wg.Go(func() {
			/* 官网页面结构变化可能让 tReq 为空或解析越界；回退为单模型名，保证 wg.Wait
			   必然返回 */
			defer func() {
				if r := recover(); r != nil {
					logf("[Ollama][ERROR] 抓取模型 %s 的 Tag 失败，回退为基础模型名: %v\n%s", name, r, debug.Stack())
					mu.Lock()
					finalModels = append(finalModels, name)
					mu.Unlock()
				}
			}()
			sem <- struct{}{}
			defer func() { <-sem }()

			tagURL := fmt.Sprintf("%s/library/%s/tags", ollamaBaseURL, name)
			tReq, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, tagURL, nil)
			if reqErr != nil {
				logf("[Ollama][ERROR] 构造模型 %s 的 Tag 请求失败: %v", name, reqErr)
				mu.Lock()
				finalModels = append(finalModels, name)
				mu.Unlock()
				return
			}
			tReq.Header.Set("User-Agent", onlineUserAgent)
			tRes, tErr := onlineTagClient.Do(tReq)
			/* 非 200 分支也要关 Body，否则连接与句柄泄漏 */
			if tErr == nil {
				defer func() { _ = tRes.Body.Close() }()
			}
			if tErr == nil && tRes.StatusCode == 200 {
				b, _ := io.ReadAll(tRes.Body)
				tagMatches := onlineLibraryLink.FindAllStringSubmatch(string(b), -1)
				var tags []string
				for _, tm := range tagMatches {
					if len(tm) > 1 && strings.HasPrefix(tm[1], name+":") {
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
			finalModels = append(finalModels, name)
			mu.Unlock()
		})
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

/* PullModel 流式拉取模型，并通过回调上报原始字节进度 by:Leftyer dt:2024-08-06 */
func PullModel(ctx context.Context, baseURL, name string, onProgress PullProgress) error {
	jsonBody, _ := json.Marshal(map[string]any{"name": name, "stream": true})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/api/pull", baseURL), bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("构建拉取模型 %s 的请求失败: %w", name, err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("拉取模型 %s 失败: %w", name, err)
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
			/* Ollama 下载中断时只回一帧 error，不处理会被当成下载成功 */
			Error string `json:"error"`
		}
		if err := json.Unmarshal(line, &chunk); err != nil {
			continue
		}
		if chunk.Error != "" {
			return fmt.Errorf("拉取模型 %s 失败: %s", name, chunk.Error)
		}
		if onProgress != nil {
			onProgress(name, chunk.Status, chunk.Completed, chunk.Total)
		}
	}
	if err := scanner.Err(); err != nil {
		/* 扫流中断（网络断、ctx 取消）原文多是 "context canceled"，不带上模型名无从定位 */
		return fmt.Errorf("拉取模型 %s 中断: %w", name, err)
	}
	return nil
}

/* DeleteModel 删除本地模型文件 by:Leftyer dt:2024-08-06 */
func DeleteModel(ctx context.Context, baseURL, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("删除模型失败：模型名为空")
	}
	jsonBody, err := json.Marshal(map[string]any{"name": name})
	if err != nil {
		return fmt.Errorf("序列化删除模型 %s 的请求失败: %w", name, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, fmt.Sprintf("%s/api/delete", strings.TrimRight(baseURL, "/")), bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("构建删除模型 %s 的请求失败: %w", name, err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("删除模型 %s 失败: %w", name, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 {
		return fmt.Errorf("删除模型 %s 失败，HTTP 状态: %d", name, resp.StatusCode)
	}
	/* 与卸载同源：Ollama 删不存在的模型也回 200，错误写在 body 的 error 字段 */
	var payload struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err == nil && payload.Error != "" {
		return fmt.Errorf("删除模型 %s 失败：%s", name, payload.Error)
	}
	return nil
}

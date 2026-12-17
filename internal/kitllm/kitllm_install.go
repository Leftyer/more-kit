/** kitllm_install.go Ollama 安装检测、服务启动与模型验证 by:Leftyer dt:2024-08-06 */

package kitllm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/LeftyerPro/more-kit/internal/kitdevice"
)

const (
	/** defaultOllamaBaseURL 本机默认服务地址，调用方未传 baseURL 时使用 by:Leftyer dt:2024-08-06 */
	defaultOllamaBaseURL = `http://127.0.0.1:11434`
	/** pollIntervalMs Ollama 启动后轮询服务就绪的间隔 by:Leftyer dt:2024-08-06 */
	pollIntervalMs = 500
)

var (
	/** ollamaBaseURL Ollama 官网基址；安装页、线上模型列表与 Tag 页共用同一域名，测试可替换成本地桩 by:Leftyer dt:2024-08-06 */
	ollamaBaseURL = `https://ollama.com`
	/** ollamaInstallURL 官方下载页，CheckOllama 未安装时下发给宿主 by:Leftyer dt:2024-08-06 */
	ollamaInstallURL = ollamaBaseURL + `/download`
)

var logf = log.Printf

/** SetLogger 注入宿主日志；仅在初始化阶段调用，nil 恢复标准日志 by:Leftyer dt:2024-08-06 */
func SetLogger(logger func(format string, args ...any)) {
	if logger == nil {
		logf = log.Printf
		return
	}
	logf = logger
}

/** CheckOllama 检测 Ollama 命令行安装状态与 API 服务状态 by:Leftyer dt:2024-08-06 */
func CheckOllama(ctx context.Context, baseURL string) OllamaStatus {
	binary := findOllamaBinary()
	status := OllamaStatus{Installed: binary != ``, InstallURL: ollamaInstallURL}
	if baseURL == `` {
		baseURL = defaultOllamaBaseURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, `/`)+`/api/version`, nil)
	if err == nil {
		client := &http.Client{Timeout: 3 * time.Second}
		resp, requestErr := client.Do(req)
		if requestErr == nil {
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode == http.StatusOK {
				var version struct {
					Version string `json:"version"`
				}
				if json.NewDecoder(resp.Body).Decode(&version) == nil {
					status.Running = true
					status.Installed = true
					status.Version = version.Version
					status.Message = `Ollama 已安装，服务运行正常`
					return status
				}
			}
		} else {
			err = requestErr
		}
	}
	switch {
	case !status.Installed:
		status.Message = `未检测到 Ollama，请先完成安装`
	case err != nil:
		status.Message = `Ollama 已安装，但服务不可用：` + err.Error()
	default:
		status.Message = `Ollama 已安装，但服务不可用，请启动后重新检测`
	}
	return status
}

/** InstallOllama Windows 一键安装 Ollama，安装后启动服务并重新检测 by:Leftyer dt:2024-08-06 */
func InstallOllama(ctx context.Context, baseURL string) OllamaStatus {
	if runtime.GOOS != `windows` {
		status := CheckOllama(ctx, baseURL)
		if !status.Running {
			status.Message = `请通过官方安装包完成 Ollama 安装，然后点击重新检测`
		}
		return status
	}
	if findOllamaBinary() == `` {
		installCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(installCtx, `winget`, `install`, `--id`, `Ollama.Ollama`, `--exact`, `--accept-source-agreements`, `--accept-package-agreements`, `--silent`)
		output, err := cmd.CombinedOutput()
		if err != nil {
			logf(`[Ollama][ERROR] 一键安装失败: %v %s`, err, output)
			status := CheckOllama(context.Background(), baseURL)
			status.Message = `一键安装失败，请使用官方安装包：` + truncateRunes(string(output), 300)
			return status
		}
	}
	if !CheckOllama(ctx, baseURL).Running {
		binary := findOllamaBinary()
		if binary != `` {
			if err := kitdevice.StartProcess(binary, []string{`serve`}, ``); err != nil {
				status := CheckOllama(context.Background(), baseURL)
				status.Message = `Ollama 服务启动失败：` + err.Error()
				return status
			}
		}
	}
	for range 10 {
		select {
		case <-ctx.Done():
			return OllamaStatus{Message: `等待 Ollama 启动已取消：` + ctx.Err().Error()}
		case <-time.After(pollIntervalMs * time.Millisecond):
		}
		if status := CheckOllama(ctx, baseURL); status.Running {
			return status
		}
	}
	status := CheckOllama(context.Background(), baseURL)
	status.Message += `；请确认安装完成后点击重新检测`
	return status
}

/** ValidateOllamaModel 验证模型可非交互运行，验证结束后立即释放内存 by:Leftyer dt:2024-08-06 */
func ValidateOllamaModel(ctx context.Context, baseURL, model string) error {
	binary := findOllamaBinary()
	model = strings.TrimSpace(model)
	if binary == `` || model == `` {
		return fmt.Errorf(`本机不支持此模型：%s。请先安装 Ollama 或选择可用模型`, model)
	}
	runCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(runCtx, binary, `run`, model, `仅回复 OK 后退出`)
	cmd.Stdin = strings.NewReader(``)
	cmd.Env = append(os.Environ(), `OLLAMA_HOST=`+baseURL)
	output, err := cmd.CombinedOutput()
	cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cleanupCancel()
	unloadErr := UnloadOllamaModel(cleanupCtx, baseURL, model)
	if runCtx.Err() != nil || err != nil {
		logf(`[Ollama][ERROR] 模型 %s 运行验证失败: %v %s`, model, err, truncateRunes(string(output), 1000))
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return fmt.Errorf(`模型 %s 验证超时（45s）：显存不足或首次加载过慢，建议改用更小的模型`, model)
		}
		if unloadErr != nil {
			return fmt.Errorf(`本机不支持此模型：%s；验证后的内存释放也失败：%w`, model, unloadErr)
		}
		return fmt.Errorf(`本机不支持此模型：%s。请更换模型或选择可用模型`, model)
	}
	if unloadErr != nil {
		return fmt.Errorf(`模型 %s 验证成功，但内存释放失败：%w`, model, unloadErr)
	}
	return nil
}

/** findOllamaBinary 查找 PATH 与 Windows 默认安装目录中的 Ollama by:Leftyer dt:2024-08-06 */
func findOllamaBinary() string {
	if path, err := exec.LookPath(`ollama`); err == nil {
		return path
	}
	if runtime.GOOS != `windows` {
		return ``
	}
	bases := []struct{ root, sub string }{
		{`LOCALAPPDATA`, filepath.Join(`Programs`, `Ollama`)},
		{`ProgramFiles`, `Ollama`},
		{`ProgramFiles(x86)`, `Ollama`},
	}
	for _, base := range bases {
		root := os.Getenv(base.root)
		if root == `` {
			continue
		}
		candidate := filepath.Join(root, base.sub, `ollama.exe`)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return ``
}

/** truncateRunes 限制命令错误摘要长度，避免日志与提示膨胀 by:Leftyer dt:2024-08-06 */
func truncateRunes(value string, limit int) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit]) + `...`
}

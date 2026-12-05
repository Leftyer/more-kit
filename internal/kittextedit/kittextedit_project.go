/* kittextedit_project.go 多文件动态修改单的解析、试运行与逐文件应用 by:Leftyer dt:2024-08-06 */

package kittextedit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitfile"
)

/* FileEdits 多文件修改单中的一个目标文件及其编辑序列；Path 为空表示沿用调用方的单文件目标 */
type FileEdits struct {
	Path  string
	Edits []Edit
}

/* stripCodeFence 去除修改单外层 Markdown 代码块，与单文件解析保持一致 by:Leftyer dt:2024-08-06 */
func stripCodeFence(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") {
		lines := strings.Split(raw, "\n")
		if len(lines) < 3 || strings.TrimSpace(lines[len(lines)-1]) != "```" {
			return "", fmt.Errorf("修改单代码块未闭合")
		}
		raw = strings.Join(lines[1:len(lines)-1], "\n")
	}
	return raw, nil
}

/* ParseProject 解析单文件 {"edits":[...]} 或多文件 {"files":[{"path":...,"edits":[...]}]} 修改单 by:Leftyer dt:2024-08-06 */
func ParseProject(raw string) ([]FileEdits, error) {
	stripped, err := stripCodeFence(raw)
	if err != nil {
		return nil, err
	}
	var document struct {
		Edits []json.RawMessage `json:"edits"`
		Files []struct {
			Path  string            `json:"path"`
			Edits []json.RawMessage `json:"edits"`
		} `json:"files"`
	}
	if err := json.Unmarshal([]byte(stripped), &document); err != nil {
		return nil, fmt.Errorf("修改单不是有效 JSON：%w", err)
	}
	if len(document.Files) == 0 {
		edits, err := Parse(stripped)
		if err != nil {
			return nil, err
		}
		return []FileEdits{{Edits: edits}}, nil
	}
	if len(document.Edits) > 0 {
		return nil, fmt.Errorf("修改单 edits 与 files 只能二选一")
	}
	entries := make([]FileEdits, 0, len(document.Files))
	/* 同一文件出现两次时两个条目都按原内容试运行，写盘阶段后者覆盖前者，前一份编辑会静默丢失 */
	seen := make(map[string]bool, len(document.Files))
	for i, file := range document.Files {
		if strings.TrimSpace(file.Path) == "" {
			return nil, fmt.Errorf("第 %d 个 files 条目缺少 path", i+1)
		}
		key := strings.ToLower(filepath.Clean(file.Path))
		if seen[key] {
			return nil, fmt.Errorf("第 %d 个 files 条目重复指向 %s", i+1, file.Path)
		}
		seen[key] = true
		payload, err := json.Marshal(struct {
			Edits []json.RawMessage `json:"edits"`
		}{file.Edits})
		if err != nil {
			return nil, fmt.Errorf("序列化第 %d 个文件条目: %w", i+1, err)
		}
		edits, err := Parse(string(payload))
		if err != nil {
			return nil, fmt.Errorf("第 %d 个文件条目 %s：%w", i+1, file.Path, err)
		}
		entries = append(entries, FileEdits{Path: file.Path, Edits: edits})
	}
	return entries, nil
}

/* ValidateProject 试运行多文件修改单：全部条目锚点核对通过才返回 nil，不写盘 by:Leftyer dt:2024-08-06 */
func ValidateProject(root string, entries []FileEdits, maxBytes int64) error {
	for _, entry := range entries {
		data, _, _, err := kitfile.ReadProjectTextFile(root, entry.Path, maxBytes)
		if err != nil {
			return fmt.Errorf("读取待校验文件 %s: %w", entry.Path, err)
		}
		if _, _, err := Apply(data, entry.Edits); err != nil {
			return fmt.Errorf("试运行修改单 %s: %w", entry.Path, err)
		}
	}
	return nil
}

/* ApplyProject 两阶段应用多文件修改单：先全部试运行再统一写盘并读回核对，返回实际变更文件列表；写盘中断时同时回传已落盘的文件 by:Leftyer dt:2024-08-06 */
func ApplyProject(root string, entries []FileEdits, maxBytes int64) ([]string, error) {
	type prepared struct {
		entry    FileEdits
		mode     os.FileMode
		realPath string
		updated  string
		changed  int
	}
	plans := make([]prepared, 0, len(entries))
	for _, entry := range entries {
		data, mode, realPath, err := kitfile.ReadProjectTextFile(root, entry.Path, maxBytes)
		if err != nil {
			return nil, fmt.Errorf("读取 %s: %w", entry.Path, err)
		}
		updated, changed, err := Apply(data, entry.Edits)
		if err != nil {
			return nil, fmt.Errorf("试运行 %s: %w", entry.Path, err)
		}
		plans = append(plans, prepared{entry: entry, mode: mode, realPath: realPath, updated: updated, changed: changed})
	}
	changedFiles := make([]string, 0, len(plans))
	for _, plan := range plans {
		if plan.changed == 0 {
			continue
		}
		if err := kitfile.WriteAtomic(plan.realPath, []byte(plan.updated), plan.mode); err != nil {
			return changedFiles, fmt.Errorf("写入 %s 失败：%w", plan.entry.Path, err)
		}
		saved, err := os.ReadFile(plan.realPath)
		if err != nil {
			return changedFiles, fmt.Errorf("修改 %s 后读回失败: %w", plan.entry.Path, err)
		}
		if string(saved) != plan.updated {
			return changedFiles, fmt.Errorf("修改 %s 后读回内容与内存结果不一致", plan.entry.Path)
		}
		changedFiles = append(changedFiles, plan.realPath)
	}
	return changedFiles, nil
}

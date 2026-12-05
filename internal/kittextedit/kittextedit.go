/* kittextedit.go 结构化文本修改单契约与解析 by:Leftyer dt:2024-08-06 */

package kittextedit

import (
	"encoding/json"
	"fmt"
	"strings"
)

/* 编辑模式取值同时出现在校验与套用两边，新增模式时两处都要处理 */
const (
	modeReplace = `replace`
	modeAppend  = `append`
)

/* Edit 是依据真实文件生成的一次精确替换或末尾追加 */
type Edit struct {
	Mode string
	Old  string
	New  string
}

/* ContainsPlaceholder 拒绝规划说明或上游引用被当成真实代码执行 by:Leftyer dt:2024-08-06 */
func ContainsPlaceholder(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	for _, marker := range []string{
		`上游任务`, `锚点片段`, `占位`, `待提供`, `实际旧内容`, `实际新内容`, `唯一最小`,
		`t2 输出`, `t3 输出`,
	} {
		if strings.Contains(lower, strings.ToLower(marker)) {
			return true
		}
	}
	return false
}

/* Parse 只接受完整 JSON 修改单，并区分空字符串删除与缺失 new 字段 by:Leftyer dt:2024-08-06 */
func Parse(raw string) ([]Edit, error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") {
		lines := strings.Split(raw, "\n")
		if len(lines) < 3 || strings.TrimSpace(lines[len(lines)-1]) != "```" {
			return nil, fmt.Errorf(`修改单代码块未闭合`)
		}
		raw = strings.Join(lines[1:len(lines)-1], "\n")
	}
	type editJSON struct {
		Mode string  `json:"mode"`
		Old  string  `json:"old"`
		New  *string `json:"new"`
	}
	var document struct {
		Edits []editJSON `json:"edits"`
	}
	if err := json.Unmarshal([]byte(raw), &document); err != nil {
		return nil, fmt.Errorf(`修改单不是有效 JSON：%w`, err)
	}
	if len(document.Edits) == 0 {
		var single editJSON
		/* 裸单条对象形态也要接受；这里解不出来说明不是 JSON，直接报原始错误，别让下游报"参数不符合" */
		if err := json.Unmarshal([]byte(raw), &single); err != nil {
			return nil, fmt.Errorf(`修改单不是有效 JSON：%w`, err)
		}
		if single.Mode != `` || single.Old != `` || single.New != nil {
			document.Edits = []editJSON{single}
		}
	}
	if len(document.Edits) == 0 {
		return nil, fmt.Errorf(`修改单 edits 不能为空`)
	}
	edits := make([]Edit, 0, len(document.Edits))
	for i, edit := range document.Edits {
		mode := strings.ToLower(strings.TrimSpace(edit.Mode))
		if mode == `` {
			mode = modeReplace
		}
		if mode != modeReplace && mode != modeAppend {
			return nil, fmt.Errorf(`第 %d 项 mode 只能是 replace 或 append`, i+1)
		}
		if edit.New == nil || (mode == modeReplace && edit.Old == ``) ||
			(mode == modeAppend && (edit.Old != `` || *edit.New == ``)) {
			return nil, fmt.Errorf(`第 %d 项参数不符合 %s 操作协议`, i+1, mode)
		}
		if mode == modeReplace && edit.Old == *edit.New {
			continue
		}
		if ContainsPlaceholder(edit.Old) || ContainsPlaceholder(*edit.New) {
			return nil, fmt.Errorf(`第 %d 项包含占位说明而非真实文件内容`, i+1)
		}
		edits = append(edits, Edit{Mode: mode, Old: edit.Old, New: *edit.New})
	}
	if len(edits) == 0 {
		return nil, fmt.Errorf(`修改单不包含任何有效变更`)
	}
	return edits, nil
}

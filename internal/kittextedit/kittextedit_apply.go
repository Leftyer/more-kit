/* kittextedit_apply.go 结构化文本修改的顺序应用与幂等处理 by:Leftyer dt:2024-08-06 */

package kittextedit

import (
	"fmt"
	"strings"
)

/* Apply 在内存中按顺序应用修改，所有锚点通过后才允许写盘 by:Leftyer dt:2024-08-06 */
func Apply(data []byte, edits []Edit) (string, int, error) {
	text := string(data)
	changed := 0
	for i, edit := range edits {
		if edit.Mode == modeAppend {
			block := strings.Trim(edit.New, "\r\n")
			/* 只认“文件末尾已有该块”为已应用：中间出现同样短句（如单独一行 }）不能算追加过 */
			if strings.HasSuffix(strings.TrimRight(text, "\r\n"), block) {
				continue
			}
			/* 空文件或纯空白文件直接落内容，否则会被前置两个换行顶出空行 */
			if strings.TrimSpace(text) == "" {
				text = block + "\n"
			} else {
				text = strings.TrimRight(text, "\r\n") + "\n\n" + block + "\n"
			}
			changed++
			continue
		}
		count := strings.Count(text, edit.Old)
		if count > 1 {
			return "", 0, fmt.Errorf("第 %d 项 old 出现 %d 次，必须提供唯一最小上下文", i+1, count)
		}
		if count == 0 {
			if edit.New != "" && strings.Contains(text, edit.New) {
				continue
			}
			return "", 0, fmt.Errorf("第 %d 项 old 不存在且无法确认已应用", i+1)
		}
		text = strings.Replace(text, edit.Old, edit.New, 1)
		changed++
	}
	return text, changed, nil
}

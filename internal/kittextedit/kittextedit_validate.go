/** kittextedit_validate.go 修改单协议与真实文件的组合校验 by:Leftyer dt:2024-08-06 */

package kittextedit

import (
	"fmt"

	"github.com/LeftyerPro/more-kit/internal/kitfile"
)

/** ValidateAtPath 核对操作协议、真实文件和唯一锚点；path 为空时只校验修改单 by:Leftyer dt:2024-08-06 */
func ValidateAtPath(root, path, operation, raw string, maxBytes int64) error {
	edits, err := Parse(raw)
	if err != nil {
		return fmt.Errorf(`解析修改单: %w`, err)
	}
	if operation == modeAppend {
		for _, edit := range edits {
			if edit.Mode != modeAppend {
				return fmt.Errorf(`纯新增任务只允许 append，禁止 replace 或复述原文件`)
			}
		}
	}
	if path == `` {
		return nil
	}
	data, _, _, err := kitfile.ReadProjectTextFile(root, path, maxBytes)
	if err != nil {
		return fmt.Errorf(`读取待校验文件 %s: %w`, path, err)
	}
	if _, _, err := Apply(data, edits); err != nil {
		return fmt.Errorf(`试运行修改单 %s: %w`, path, err)
	}
	return nil
}

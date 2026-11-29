/* kityaml.go YAML 时长字符串与纳秒整数兼容解析 by:Leftyer dt:2026-11-09 */

package kityaml

import (
	"fmt"
	"time"

	"go.yaml.in/yaml/v3"
)

/** Duration 支持 YAML 直接写 "5m" 之类的时长字符串，兼容纯数字纳秒 */
type Duration time.Duration

/** UnmarshalYAML 优先按时长字符串解析，失败再按纳秒整数解析 */
func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	parsed, err := time.ParseDuration(value.Value)
	if err == nil {
		*d = Duration(parsed)
		return nil
	}
	var num int64
	if errNum := value.Decode(&num); errNum != nil {
		return fmt.Errorf("invalid duration %q: %w", value.Value, errNum)
	}
	*d = Duration(num)
	return nil
}

/** Value 转回标准库 time.Duration */
func (d Duration) Value() time.Duration { return time.Duration(d) }

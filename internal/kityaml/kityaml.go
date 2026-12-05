/* kityaml.go YAML 时长字符串与纳秒整数兼容解析 by:Leftyer dt:2024-08-06 */

package kityaml

import (
	"fmt"
	"time"

	"go.yaml.in/yaml/v3"
)

/* Duration 支持 YAML 直接写 "5m" 之类的时长字符串，兼容纯数字纳秒 */
type Duration time.Duration

/* UnmarshalYAML 优先按时长字符串解析，失败再按纳秒整数解析；非标量节点直接报错，避免把映射/序列当成空时长 by:Leftyer dt:2024-08-06 */
func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.ScalarNode {
		if value.Kind == yaml.AliasNode && value.Alias != nil {
			return d.UnmarshalYAML(value.Alias)
		}
		return fmt.Errorf(`duration 需要标量（如 5m 或纳秒整数），实际是 %s`, nodeKindName(value.Kind))
	}
	if value.Tag == `!!null` {
		*d = 0
		return nil
	}
	parsed, err := time.ParseDuration(value.Value)
	if err == nil {
		*d = Duration(parsed)
		return nil
	}
	var num int64
	if errNum := value.Decode(&num); errNum != nil {
		return fmt.Errorf(`invalid duration %q: 既不是 5m 这类时长，也不是纳秒整数`, value.Value)
	}
	*d = Duration(num)
	return nil
}

/* nodeKindName 节点类型的中文名，报错里直接指出写成了什么 by:Leftyer dt:2024-08-06 */
func nodeKindName(kind yaml.Kind) string {
	switch kind {
	case yaml.DocumentNode:
		return `文档`
	case yaml.SequenceNode:
		return `序列`
	case yaml.MappingNode:
		return `映射`
	}
	return `未知节点`
}

/* Value 转回标准库 time.Duration by:Leftyer dt:2024-08-06 */
func (d Duration) Value() time.Duration { return time.Duration(d) }

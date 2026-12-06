/** kityaml_duration_test.go 时长解析：字符串、纳秒整数、空值与非标量节点 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"gitee.com/Leftyer/more-kit/internal/kityaml"
)

/** kitDurationYaml 测试用配置载体 by:Leftyer dt:2024-08-06 */
type kitDurationYaml struct {
	Timeout kityaml.Duration `yaml:"timeout"`
}

/** TestKitYamlDurationParse 字符串时长与纳秒整数都要能解出来 by:Leftyer dt:2024-08-06 */
func TestKitYamlDurationParse(t *testing.T) {
	for text, want := range map[string]time.Duration{
		`timeout: 5m`:      5 * time.Minute,
		`timeout: 1h30m`:   90 * time.Minute,
		`timeout: 3000000`: 3 * time.Millisecond,
	} {
		var cfg kitDurationYaml
		if err := yaml.Unmarshal([]byte(text), &cfg); err != nil {
			t.Fatalf(`%q 解析失败: %v`, text, err)
		}
		if cfg.Timeout.Value() != want {
			t.Fatalf(`%q 解析结果 %v，期望 %v`, text, cfg.Timeout.Value(), want)
		}
	}
}

/** TestKitYamlDurationNull 空值按 0 处理，不报错 by:Leftyer dt:2024-08-06 */
func TestKitYamlDurationNull(t *testing.T) {
	var cfg kitDurationYaml
	if err := yaml.Unmarshal([]byte(`timeout: null`), &cfg); err != nil || cfg.Timeout.Value() != 0 {
		t.Fatalf(`null 应解析为 0: %v %v`, cfg.Timeout.Value(), err)
	}
}

/** TestKitYamlDurationBadNode 映射节点报错，且不得写入值 by:Leftyer dt:2024-08-06 */
func TestKitYamlDurationBadNode(t *testing.T) {
	var cfg kitDurationYaml
	if err := yaml.Unmarshal([]byte("timeout:\n  value: 5m"), &cfg); err == nil || cfg.Timeout.Value() != 0 {
		t.Fatalf(`映射节点应当报错且不写入值: %v %v`, cfg.Timeout.Value(), err)
	}
}

/** TestKitYamlDurationBadString 非法时长字符串报错 by:Leftyer dt:2024-08-06 */
func TestKitYamlDurationBadString(t *testing.T) {
	var cfg kitDurationYaml
	if err := yaml.Unmarshal([]byte(`timeout: 5分钟`), &cfg); err == nil {
		t.Fatal(`非法时长应当报错`)
	}
}

/* kityaml_test.go 时长解析：字符串、纳秒整数、空值与非标量节点 by:Leftyer dt:2024-08-06 */

package kityaml

import (
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

/* kitDurationYaml 测试用配置载体 */
type kitDurationYaml struct {
	Timeout Duration `yaml:"timeout"`
}

/* TestDurationParse 字符串时长与纳秒整数都要能解出来 by:Leftyer dt:2024-08-06 */
func TestDurationParse(t *testing.T) {
	cases := map[string]time.Duration{
		"timeout: 5m":      5 * time.Minute,
		"timeout: 1h30m":   90 * time.Minute,
		"timeout: 3000000": 3 * time.Millisecond,
	}
	for text, want := range cases {
		var cfg kitDurationYaml
		if err := yaml.Unmarshal([]byte(text), &cfg); err != nil {
			t.Fatalf("%q 解析失败: %v", text, err)
		}
		if cfg.Timeout.Value() != want {
			t.Fatalf("%q 解析结果 %v，期望 %v", text, cfg.Timeout.Value(), want)
		}
	}
}

/* TestDurationNull 空值按 0 处理，不报错 by:Leftyer dt:2024-08-06 */
func TestDurationNull(t *testing.T) {
	var cfg kitDurationYaml
	if err := yaml.Unmarshal([]byte("timeout: null"), &cfg); err != nil {
		t.Fatalf("null 应解析为 0: %v", err)
	}
	if cfg.Timeout.Value() != 0 {
		t.Fatalf("null 解析结果 %v，期望 0", cfg.Timeout.Value())
	}
}

/* TestDurationBadNode 映射节点报错信息要指出实际类型，不能悄悄给 0 by:Leftyer dt:2024-08-06 */
func TestDurationBadNode(t *testing.T) {
	var cfg kitDurationYaml
	err := yaml.Unmarshal([]byte("timeout:\n  value: 5m"), &cfg)
	if err == nil {
		t.Fatalf("映射节点应当报错")
	}
	if cfg.Timeout.Value() != 0 {
		t.Fatalf("报错后不得写入值，实际 %v", cfg.Timeout.Value())
	}
}

/* TestDurationBadString 非法时长字符串报错 by:Leftyer dt:2024-08-06 */
func TestDurationBadString(t *testing.T) {
	var cfg kitDurationYaml
	if err := yaml.Unmarshal([]byte("timeout: 5分钟"), &cfg); err == nil {
		t.Fatalf("非法时长应当报错")
	}
}

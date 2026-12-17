/** morekit_YAML_test.go YAML Duration 字符串、纳秒与非法输入验证 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"strings"
	"testing"
	"time"

	"github.com/LeftyerPro/more-kit/pkg/morekit"
	"go.yaml.in/yaml/v3"
)

/** TestYAMLDuration 验证时长字符串、纳秒整数、非法字符串和空字符串 by:Leftyer dt:2024-08-06 */
func TestYAMLDuration(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    time.Duration
		wantErr bool
	}{
		{name: `短字符串`, raw: `value: "5s"`, want: 5 * time.Second},
		{name: `长字符串`, raw: `value: "120s"`, want: 120 * time.Second},
		{name: `分钟字符串`, raw: `value: "10m"`, want: 10 * time.Minute},
		{name: `纳秒整数`, raw: `value: 1500000000`, want: 1500000000 * time.Nanosecond},
		{name: `非法字符串`, raw: `value: "abc"`, wantErr: true},
		{name: `空字符串`, raw: `value: ""`, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var target struct {
				Value morekit.Duration `yaml:"value"`
			}
			err := yaml.Unmarshal([]byte(test.raw), &target)
			if test.wantErr {
				if err == nil || !strings.Contains(err.Error(), `invalid duration`) {
					t.Fatalf(`非法输入应返回 invalid duration：%v`, err)
				}
				return
			}
			if err != nil || target.Value.Value() != test.want {
				t.Fatalf(`Duration 解析错误：got=%v want=%v err=%v`, target.Value.Value(), test.want, err)
			}
		})
	}
}

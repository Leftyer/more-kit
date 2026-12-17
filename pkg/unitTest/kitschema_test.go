/** kitschema_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LeftyerPro/more-kit/internal/kitschema"
	"github.com/LeftyerPro/more-kit/internal/kityaml"
	"go.yaml.in/yaml/v3"
)

/** TestKitSchemaStatementsWellFormed 每条 DDL 都必须解析出表名，且不含注释残留、以分号收尾 by:Leftyer dt:2024-08-06 */
func TestKitSchemaStatementsWellFormed(t *testing.T) {
	tables := kitschema.Tables(``)
	if len(tables) < 10 {
		t.Fatalf(`DDL 拆分结果异常，仅 %d 张表`, len(tables))
	}
	for _, table := range tables {
		for _, stmt := range kitschema.SQLForTable(table) {
			if strings.Contains(stmt, `--`) || strings.Contains(stmt, `/*`) {
				t.Fatalf(`%s 的 DDL 残留注释: %.80s`, table, stmt)
			}
			if !strings.HasSuffix(strings.TrimSpace(stmt), `;`) {
				t.Fatalf(`%s 的 DDL 未以分号收尾: %.80s`, table, stmt)
			}
		}
	}
}

/** TestKitSchemaScopeFilter 分作用域取的 DDL 之和必须等于全量，未知作用域必须报错 by:Leftyer dt:2024-08-06 */
func TestKitSchemaScopeFilter(t *testing.T) {
	all, err := kitschema.SQL()
	if err != nil {
		t.Fatalf(`全量取 DDL 失败: %v`, err)
	}
	sys, err := kitschema.SQL(kitschema.ScopeSys)
	if err != nil {
		t.Fatalf(`取 sys 作用域失败: %v`, err)
	}
	biz, err := kitschema.SQL(kitschema.ScopeBiz)
	if err != nil {
		t.Fatalf(`取 biz 作用域失败: %v`, err)
	}
	if len(sys)+len(biz) != len(all) {
		t.Fatalf(`作用域漏表：全量 %d，sys %d + biz %d`, len(all), len(sys), len(biz))
	}
	for _, stmt := range slices.Concat(sys, biz) {
		if !strings.Contains(stmt, `CREATE TABLE IF NOT EXISTS `) && !strings.Contains(stmt, `CREATE INDEX`) {
			t.Fatalf(`未识别的 DDL 类型: %.60s`, stmt)
		}
	}
	if _, err := kitschema.SQL(`unknown`); err == nil {
		t.Fatal(`未知作用域必须报错`)
	}
}

/** TestKitSchemaTables 表名去重、作用域不串味，单表 DDL 能取全 by:Leftyer dt:2024-08-06 */
func TestKitSchemaTables(t *testing.T) {
	seen := make(map[string]bool)
	for _, table := range kitschema.Tables(kitschema.ScopeSys) {
		if seen[table] {
			t.Fatalf(`表名重复: %s`, table)
		}
		seen[table] = true
		if !strings.HasPrefix(table, `sys_`) {
			t.Fatalf(`sys 作用域混入非系统表: %s`, table)
		}
		if len(kitschema.SQLForTable(strings.ToUpper(table))) == 0 {
			t.Fatalf(`表 %s 取不到 DDL`, table)
		}
	}
	if len(seen) == 0 {
		t.Fatal(`sys 作用域表名为空`)
	}
}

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

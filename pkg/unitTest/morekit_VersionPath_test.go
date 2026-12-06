/** morekit_VersionPath_test.go 版本比较与配置目录解析用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"os"
	"path/filepath"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitutility"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** TestCompareVersionToleratesPrefixAndSuffix 带 v 前缀与 -beta 后缀的版本号不能比错 by:Leftyer dt:2024-08-06 */
func TestCompareVersionToleratesPrefixAndSuffix(t *testing.T) {
	cases := []struct {
		cur, latest string
		want        int
	}{
		{`v0.4.29`, `0.4.30`, -1},
		{`V0.4.30`, `v0.4.29`, 1},
		{`0.4.29-beta`, `0.4.29`, 0},
		{`1.10.0`, `1.9.9`, 1},
		{`0.4`, `0.4.1`, -1},
		{``, `0.1`, -1},
	}
	for _, c := range cases {
		if got := morekit.VersionCompare(c.cur, c.latest); got != c.want {
			t.Fatalf(`CompareVersion(%q,%q)=%d want %d`, c.cur, c.latest, got, c.want)
		}
	}
}

/** TestAppDataPathIsAbsolute 配置目录必须是绝对路径且已创建 by:Leftyer dt:2024-08-06 */
func TestAppDataPathIsAbsolute(t *testing.T) {
	if _, err := kitutility.AppDataPath(``); err == nil {
		t.Fatalf(`空应用名应报错`)
	}
	dir, err := kitutility.AppDataPath(`morekit-unit-test`)
	if err != nil {
		t.Fatalf(`解析配置目录失败: %v`, err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	if !filepath.IsAbs(dir) {
		t.Fatalf(`配置目录必须是绝对路径，实际: %q`, dir)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf(`配置目录未创建: %v`, err)
	}
}

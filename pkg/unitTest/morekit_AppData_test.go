/** morekit_AppData_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitutility"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** TestAppDataPathRejectsSeparator 应用名带分隔符或为 . / .. 时直接拒绝，不能跳出配置根目录 by:Leftyer dt:2024-08-06 */
func TestAppDataPathRejectsSeparator(t *testing.T) {
	for _, name := range []string{`../evil`, `a\b`, `a/b`, `.`, `..`} {
		if got, err := morekit.AppDataPath(name); err == nil {
			t.Fatalf(`应用名 %q 应被拒绝，实际返回 %q`, name, got)
		}
	}
	got, err := morekit.AppDataPath(`moreKit`)
	if err != nil {
		t.Fatalf(`正常应用名失败: %v`, err)
	}
	if !strings.HasSuffix(got, `moreKit`) {
		t.Fatalf(`目录=%q 应以应用名结尾`, got)
	}
}

/** TestSqlQuoteNil SqlQuote(nil) 必须产出 NULL，不能变成空串改变比较语义 by:Leftyer dt:2024-08-06 */
func TestSqlQuoteNil(t *testing.T) {
	if got := morekit.SqlQuote(nil); got != `NULL` {
		t.Fatalf(`nil 转义=%q want NULL`, got)
	}
	if got := morekit.SqlQuote(`it's`); got != `'it''s'` {
		t.Fatalf(`引号转义=%q`, got)
	}
}

/** TestSnapshotPostgresPlaceholder 快照表使用 $N 占位符，SQLite 下同样能建表与读写 by:Leftyer dt:2024-08-06 */
func TestSnapshotPostgresPlaceholder(t *testing.T) {
	db := openSchemaDB(t)
	store, err := morekit.NewSQLiteSnapshotStore(db, `pg_style_state`)
	if err != nil {
		t.Fatalf(`建快照表失败: %v`, err)
	}
	if err := store.Save(`k`, []byte(`v1`)); err != nil {
		t.Fatalf(`写入失败: %v`, err)
	}
	if err := store.Save(`k`, []byte(`v2`)); err != nil {
		t.Fatalf(`UPSERT 失败: %v`, err)
	}
	got, err := store.Load(`k`)
	if err != nil {
		t.Fatalf(`读取失败: %v`, err)
	}
	if string(got) != `v2` {
		t.Fatalf(`读取=%q want v2`, got)
	}
	if missing, err := store.Load(`nope`); err != nil || missing != nil {
		t.Fatalf(`缺失键应返回 nil,nil 实际 %q,%v`, missing, err)
	}
}

/** TestPathAndDirExists 路径判定必须区分文件、目录、不存在与空串 by:Leftyer dt:2024-08-06 */
func TestPathAndDirExists(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, `a.txt`)
	if err := os.WriteFile(file, []byte(`x`), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		path      string
		wantPath  bool
		wantIsDir bool
	}{
		{file, true, false},
		{root, true, true},
		{filepath.Join(root, `missing`), false, false},
		{``, false, false},
		{`   `, false, false},
	}
	for _, c := range cases {
		if got := morekit.PathExists(c.path); got != c.wantPath {
			t.Fatalf(`PathExists(%q)=%t want %t`, c.path, got, c.wantPath)
		}
		if got := morekit.DirExists(c.path); got != c.wantIsDir {
			t.Fatalf(`DirExists(%q)=%t want %t`, c.path, got, c.wantIsDir)
		}
	}
	ghost := filepath.Join(root, `ghost`)
	if morekit.DirExists(ghost) {
		t.Fatalf(`DirExists(%q) 不应为 true`, ghost)
	}
	if _, err := os.Stat(ghost); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf(`DirExists 不应创建目录: %v`, err)
	}
}

/** TestExpandEnvPath %VAR% 与 $VAR 都要展开，未定义变量保持原样 by:Leftyer dt:2024-08-06 */
func TestExpandEnvPath(t *testing.T) {
	t.Setenv(`MOREKIT_TEST_ONE`, `alpha`)
	t.Setenv(`MOREKIT_TEST_TWO`, `beta`)
	cases := []struct{ raw, want string }{
		{`%MOREKIT_TEST_ONE%/x`, `alpha/x`},
		{`$MOREKIT_TEST_ONE/x`, `alpha/x`},
		{`${MOREKIT_TEST_TWO}/y`, `beta/y`},
		{`%MOREKIT_TEST_ONE%/%MOREKIT_TEST_TWO%`, `alpha/beta`},
		{`%MOREKIT_TEST_ONE%$MOREKIT_TEST_TWO`, `alphabeta`},
		{`/plain/path`, `/plain/path`},
		{``, ``},
		{`%MOREKIT_TEST_UNDEFINED%/x`, `%MOREKIT_TEST_UNDEFINED%/x`},
	}
	for _, c := range cases {
		if got := morekit.ExpandEnvPath(c.raw); got != c.want {
			t.Fatalf(`ExpandEnvPath(%q)=%q want %q`, c.raw, got, c.want)
		}
	}
}

/** TestMB 字节转 MB 向下取整 by:Leftyer dt:2024-08-06 */
func TestMB(t *testing.T) {
	cases := []struct {
		bytes uint64
		want  int64
	}{
		{0, 0},
		{1024*1024 - 1, 0},
		{1024 * 1024, 1},
		{3 * 1024 * 1024, 3},
		{16 * 1024 * 1024 * 1024, 16384},
	}
	for _, c := range cases {
		if got := morekit.MB(c.bytes); got != c.want {
			t.Fatalf(`MB(%d)=%d want %d`, c.bytes, got, c.want)
		}
	}
}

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

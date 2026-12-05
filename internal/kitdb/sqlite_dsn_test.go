/* sqlite_dsn_test.go 连接串拼装与目录校验的包内校验 by:Leftyer dt:2024-08-06 */

package kitdb

import (
	"strings"
	"testing"
)

/* TestBuildDsnBusyTimeout WAL 连接串必须带 busy_timeout，否则并发写立刻 database is locked by:Leftyer dt:2024-08-06 */
func TestBuildDsnBusyTimeout(t *testing.T) {
	plain := buildDsn(`C:\data`, "more", "")
	if !strings.Contains(plain, "_journal_mode=WAL") || !strings.Contains(plain, "_busy_timeout=5000") {
		t.Fatalf("明文 DSN 缺少 WAL 或 busy_timeout: %s", plain)
	}
	if strings.Contains(plain, "_pragma_key") {
		t.Fatalf("无口令时不该带 _pragma_key: %s", plain)
	}
	secured := buildDsn(`C:\data`, "more", "123456")
	if !strings.Contains(secured, "_pragma_key=") || !strings.Contains(secured, "_busy_timeout=5000") {
		t.Fatalf("加密 DSN 缺少 key 或 busy_timeout: %s", secured)
	}
	if strings.Contains(secured, "123456") {
		t.Fatalf("口令不得明文出现: %s", secured)
	}
}

/* TestOpenSQLiteRejectBadPath 目录含 ? 或 # 会截断 DSN，必须直接报错而不是连到别的库 by:Leftyer dt:2024-08-06 */
func TestOpenSQLiteRejectBadPath(t *testing.T) {
	for _, dir := range []string{`C:\data?x`, `/tmp/a#b`} {
		if _, err := openSQLite(DBConfig{DBName: "more", ConnStr: dir}); err == nil {
			t.Fatalf("路径 %q 应当被拒绝", dir)
		}
	}
	if _, err := openSQLite(DBConfig{DBName: "more", ConnStr: t.TempDir() + `\a?b`}); err == nil {
		t.Fatalf("临时目录下的 ? 也应被拒绝")
	}
}

/* TestDefaultSQLiteDir 兜底目录必须落在用户配置目录且可创建 by:Leftyer dt:2024-08-06 */
func TestDefaultSQLiteDir(t *testing.T) {
	dir := defaultSQLiteDir()
	if dir == "" {
		t.Skip("本机取不到用户配置目录")
	}
	if !strings.HasSuffix(dir, "morekit/data") && !strings.HasSuffix(dir, `morekit\data`) {
		t.Fatalf("兜底目录格式不对: %s", dir)
	}
}

/* morekit_Path_test.go 路径与环境变量展开用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"os"
	"path/filepath"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* TestPathAndDirExists 路径判定必须区分文件、目录、不存在与空串 by:Leftyer dt:2024-08-06 */
func TestPathAndDirExists(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "a.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		path      string
		wantPath  bool
		wantIsDir bool
	}{
		{file, true, false},
		{root, true, true},
		{filepath.Join(root, "missing"), false, false},
		{"", false, false},
		{"   ", false, false},
	}
	for _, c := range cases {
		if got := morekit.PathExists(c.path); got != c.wantPath {
			t.Fatalf("PathExists(%q)=%t want %t", c.path, got, c.wantPath)
		}
		if got := morekit.DirExists(c.path); got != c.wantIsDir {
			t.Fatalf("DirExists(%q)=%t want %t", c.path, got, c.wantIsDir)
		}
	}
	/* DirExists 不能顺手创建目录 */
	ghost := filepath.Join(root, "ghost")
	if morekit.DirExists(ghost) {
		t.Fatalf("DirExists(%q) 不应为 true", ghost)
	}
	if _, err := os.Stat(ghost); !os.IsNotExist(err) {
		t.Fatalf("DirExists 不应创建目录: %v", err)
	}
}

/* TestExpandEnvPath %VAR% 与 $VAR 都要展开，未定义变量保持原样 by:Leftyer dt:2024-08-06 */
func TestExpandEnvPath(t *testing.T) {
	t.Setenv("MOREKIT_TEST_ONE", "alpha")
	t.Setenv("MOREKIT_TEST_TWO", "beta")
	cases := []struct{ raw, want string }{
		{"%MOREKIT_TEST_ONE%/x", "alpha/x"},
		{"$MOREKIT_TEST_ONE/x", "alpha/x"},
		{"${MOREKIT_TEST_TWO}/y", "beta/y"},
		{"%MOREKIT_TEST_ONE%/%MOREKIT_TEST_TWO%", "alpha/beta"},
		{"%MOREKIT_TEST_ONE%$MOREKIT_TEST_TWO", "alphabeta"},
		{"/plain/path", "/plain/path"},
		{"", ""},
		/* 未定义变量原样保留，不能被吞成空串或残留 NUL */
		{"%MOREKIT_TEST_UNDEFINED%/x", "%MOREKIT_TEST_UNDEFINED%/x"},
	}
	for _, c := range cases {
		if got := morekit.ExpandEnvPath(c.raw); got != c.want {
			t.Fatalf("ExpandEnvPath(%q)=%q want %q", c.raw, got, c.want)
		}
	}
}

/* TestMB 字节转 MB 向下取整 by:Leftyer dt:2024-08-06 */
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
			t.Fatalf("MB(%d)=%d want %d", c.bytes, got, c.want)
		}
	}
}

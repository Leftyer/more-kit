/* morekit_Avatar_test.go 头像读取路径、穿越防护与扩展名白名单验证 by:Leftyer dt:2026-12-02 */

package unitTest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* prepareAvatarDir 准备独立缓存目录并写入一张测试头像 */
func prepareAvatarDir(t *testing.T) {
	t.Helper()
	dir := filepath.Join(tmp, "avatar", strings.NewReplacer("/", "_").Replace(t.Name()))
	if err := os.MkdirAll(filepath.Join(dir, "Avatar"), 0o755); err != nil {
		t.Fatalf("创建头像目录失败: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Avatar", "u1.png"), []byte("png-bytes"), 0o644); err != nil {
		t.Fatalf("写入测试头像失败: %v", err)
	}
	morekit.CachePath = dir
}

func TestGetAvatar(t *testing.T) {
	prepareAvatarDir(t)
	service := morekit.ManSysService()
	cases := []struct {
		name string
		in   string
		code float64
	}{
		{"库内路径", "/Avatar/u1.png", 1},
		{"纯文件名", "u1.png", 1},
		{"上级穿越", "/Avatar/../../u1.png", 0},
		{"空文件名", "", 0},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			result := service.GetAvatar(context.Background(), item.in)
			if result.Code != item.code {
				t.Fatalf("GetAvatar(%q) code=%v, want %v, message=%s", item.in, result.Code, item.code, result.Message)
			}
			if item.code == 1 {
				text, _ := result.Data.(string)
				if !strings.HasPrefix(text, "data:image/png;base64,") {
					t.Fatalf("返回值不是 data-uri: %v", result.Data)
				}
			}
		})
	}
}

func TestUpAvatarRejectExt(t *testing.T) {
	prepareAvatarDir(t)
	service := morekit.ManSysService()
	for _, ext := range []string{".sh", ".png/../../evil", ""} {
		if result := service.UpAvatar(context.Background(), "u1", []byte("x"), ext); result.Code != 0 {
			t.Fatalf("扩展名 %q 应被拒绝，实际 code=%v", ext, result.Code)
		}
	}
}

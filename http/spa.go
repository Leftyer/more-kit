/** spa.go 前端单页回落：命中真实文件就返回，否则回落 index.html，越界路径一律不读盘 by:Leftyer dt:2024-08-06 */

package morehttp

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

/** 生成 SPA 回落处理器；apiPrefix 下的未知路径仍返回接口不存在 by:Leftyer dt:2024-08-06 */
func SPA(dir, indexPath, apiPrefix string) gin.HandlerFunc {
	files := http.FileServerFS(os.DirFS(dir))
	index := indexPath
	if index == `` {
		index = filepath.Join(dir, `index.html`)
	}
	return func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, apiPrefix) {
			c.JSON(http.StatusNotFound, gin.H{`code`: 0, `message`: `接口不存在`})
			return
		}
		if SafeAsset(c.Request.URL.Path, dir) {
			files.ServeHTTP(c.Writer, c.Request)
			return
		}
		c.File(index)
	}
}

/** 判断 URL 是否指向站点内的普通文件：.. 段、反斜杠、绝对路径、符号链接一律拒绝，解析后仍须落在 dist 内 by:Leftyer dt:2026-12-20 */
func SafeAsset(urlPath, dir string) bool {
	if urlPath == `` || strings.Contains(urlPath, `..`) || strings.Contains(urlPath, `\`) {
		return false
	}
	rel := strings.TrimPrefix(path.Clean(`/`+urlPath), `/`)
	if rel == `` || rel == `.` || strings.HasPrefix(rel, `../`) {
		return false
	}
	full := filepath.Join(dir, filepath.FromSlash(rel))
	info, err := os.Lstat(full)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return false
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return false
	}
	real, err := filepath.EvalSymlinks(full)
	if err != nil {
		return false
	}
	inside, err := filepath.Rel(root, real)
	return err == nil && inside != `..` && !strings.HasPrefix(inside, `..`+string(filepath.Separator))
}

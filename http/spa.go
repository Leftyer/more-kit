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

/** SPA 生成 SPA 回落处理器；apiPrefix 下的未知路径仍返回接口不存在 by:Leftyer dt:2024-08-06 */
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

/** SafeAsset 判断 URL 是否指向站点内的普通文件，.. 段、反斜杠、绝对路径一律拒绝 by:Leftyer dt:2024-08-06 */
func SafeAsset(urlPath, dir string) bool {
	if urlPath == `` || strings.Contains(urlPath, `..`) || strings.Contains(urlPath, `\`) {
		return false
	}
	rel := strings.TrimPrefix(path.Clean(`/`+urlPath), `/`)
	if rel == `` || rel == `.` || strings.HasPrefix(rel, `../`) {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
	return err == nil && info.Mode().IsRegular()
}

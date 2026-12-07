/** gate.go 功能开关门禁：关闭时统一返回未启用而不是 404，便于接口文档与前端保持一致 by:Leftyer dt:2024-08-06 */

package morehttp

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

/** SwitchGate 开关门禁，enabled 为 nil 视为关闭 by:Leftyer dt:2024-08-06 */
func SwitchGate(enabled func() bool, message string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if enabled != nil && enabled() {
			c.Next()
			return
		}
		c.JSON(http.StatusOK, gin.H{`code`: 0, `message`: message, `data`: nil})
		c.Abort()
	}
}

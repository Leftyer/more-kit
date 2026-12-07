/** cors.go 跨域配置：* 走 AllowAllOrigins，其余按白名单 by:Leftyer dt:2024-08-06 */

package morehttp

import (
	"time"

	"github.com/gin-contrib/cors"
)

/** BuildCORS 生成跨域配置 by:Leftyer dt:2024-08-06 */
func BuildCORS(origins []string) cors.Config {
	conf := cors.Config{
		AllowMethods:  []string{`GET`, `POST`, `PUT`, `DELETE`, `OPTIONS`},
		AllowHeaders:  []string{`Origin`, `Content-Type`, `Authorization`},
		ExposeHeaders: []string{`Content-Length`, `Content-Disposition`},
		MaxAge:        12 * time.Hour,
	}
	if len(origins) == 1 && origins[0] == `*` {
		conf.AllowAllOrigins = true
		return conf
	}
	conf.AllowOrigins = origins
	return conf
}

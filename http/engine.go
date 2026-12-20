/** engine.go gin 引擎装配：CORS、静态资源、Swagger、SPA 回落与业务路由组 by:Leftyer dt:2024-08-06 */

package morehttp

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

/** 非上传类 JSON 请求体上限 1MB，够全量配置下发，也挡住构造超大 body 打满内存 by:Leftyer dt:2024-08-06 */
const defaultBodyLimit int64 = 1 << 20

/** 引擎装配参数，空值走默认 by:Leftyer dt:2024-08-06 */
type EngineConfig struct {
	GinMode        string
	CORSOrigins    []string
	TrustedProxies []string
	APIPrefix      string
	StaticPrefix   string
	StaticDir      string
	SwaggerPath    string
	SPADir         string
	IndexPath      string
	/** 非 multipart 请求体上限，<=0 走 1MB 默认；multipart 由各上传路由自带 MaxBytesReader 单独收紧 by:Leftyer dt:2024-08-06 */
	BodyLimit int64
}

/** 装配引擎并返回业务路由组，宿主只在其上挂路由；可信代理非法时启动即失败，不带病运行 by:Leftyer dt:2026-12-20 */
func NewEngine(cfg EngineConfig) (*gin.Engine, *gin.RouterGroup) {
	engine, api, err := NewEngineE(cfg)
	if err != nil {
		panic(err)
	}
	return engine, api
}

/** 装配引擎的严格版本：可信代理配置非法时返回错误，由宿主决定快速失败还是显式降级 by:Leftyer dt:2026-12-20 */
func NewEngineE(cfg EngineConfig) (*gin.Engine, *gin.RouterGroup, error) {
	gin.SetMode(mode(cfg.GinMode))
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery(), cors.New(BuildCORS(cfg.CORSOrigins)), BodyLimit(cfg.BodyLimit))
	if err := engine.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, nil, fmt.Errorf(`可信代理配置无效: %w`, err)
	}
	if cfg.StaticDir != `` {
		engine.Static(orDefault(cfg.StaticPrefix, `/wwwroot`), cfg.StaticDir)
		engine.StaticFile(`/favicon.ico`, cfg.StaticDir+`/favicon.ico`)
	}
	if cfg.SwaggerPath != `` {
		engine.GET(cfg.SwaggerPath, ginSwagger.WrapHandler(swaggerFiles.Handler))
	}
	api := engine.Group(orDefault(cfg.APIPrefix, `/api`))
	if cfg.SPADir != `` {
		engine.NoRoute(SPA(cfg.SPADir, cfg.IndexPath, orDefault(cfg.APIPrefix, `/api`)))
	}
	return engine, api, nil
}

/** 挡住超大请求体：有 Content-Length 且超限直接 413，没声明的挂 MaxBytesReader 兜住读空 by:Leftyer dt:2024-08-06 */
func BodyLimit(max int64) gin.HandlerFunc {
	if max <= 0 {
		max = defaultBodyLimit
	}
	return func(c *gin.Context) {
		/** multipart 交给上传路由自己的 MaxBytesReader，这里放过，否则 15GB 附件路径会被一刀切 by:Leftyer dt:2024-08-06 */
		if c.Request.Body != nil && !strings.HasPrefix(c.GetHeader(`Content-Type`), `multipart/form-data`) {
			if c.Request.ContentLength > max {
				c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{`code`: http.StatusRequestEntityTooLarge, `msg`: `请求体过大`, `data`: nil})
				return
			}
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max)
		}
		c.Next()
	}
}

/** 未显式指定 gin 模式时读 GIN_MODE，再退回发布模式 by:Leftyer dt:2024-08-06 */
func mode(value string) string {
	if value != `` {
		return value
	}
	if env := os.Getenv(`GIN_MODE`); env != `` {
		return env
	}
	return gin.ReleaseMode
}

/** 空值取默认 by:Leftyer dt:2024-08-06 */
func orDefault(value, fallback string) string {
	if value == `` {
		return fallback
	}
	return value
}

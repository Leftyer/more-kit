/** engine.go gin 引擎装配：CORS、静态资源、Swagger、SPA 回落与业务路由组 by:Leftyer dt:2024-08-06 */

package morehttp

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

/** EngineConfig 引擎装配参数，空值走默认 by:Leftyer dt:2024-08-06 */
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
}

/** NewEngine 装配引擎并返回业务路由组，宿主只在其上挂路由 by:Leftyer dt:2024-08-06 */
func NewEngine(cfg EngineConfig) (*gin.Engine, *gin.RouterGroup) {
	gin.SetMode(mode(cfg.GinMode))
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery(), cors.New(BuildCORS(cfg.CORSOrigins)))
	if err := engine.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Printf(`可信代理配置无效，按直连处理: %v`, err)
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
	return engine, api
}

/** mode 未显式指定 gin 模式时读 GIN_MODE，再退回发布模式 by:Leftyer dt:2024-08-06 */
func mode(value string) string {
	if value != `` {
		return value
	}
	if env := os.Getenv(`GIN_MODE`); env != `` {
		return env
	}
	return gin.ReleaseMode
}

/** orDefault 空值取默认 by:Leftyer dt:2024-08-06 */
func orDefault(value, fallback string) string {
	if value == `` {
		return fallback
	}
	return value
}

/* morekit_template.go 模板配置加载门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kittemplate"
)

/*---------------  Template Area ---------------*/

/* Template-TmplConfig by:Leftyer dt:2025-11-19 */
type TmplConfig = kittemplate.TmplConfig

/* Template-TplLoad by:Leftyer dt:2025-11-01 */
func TplLoad(cfg TmplConfig) error {
	return kittemplate.LoadTpl(cfg)
}

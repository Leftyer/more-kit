/* morekit_template.go 模板配置加载门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kittemplate"
)

/*---------------  模板 ---------------*/

/* Template-TmplConfig by:Leftyer dt:2024-08-06 */
type TmplConfig = kittemplate.TmplConfig

/* Template-TplLoad by:Leftyer dt:2024-08-06 */
func TplLoad(cfg TmplConfig) error {
	return kittemplate.LoadTpl(cfg)
}

/* morekit.go 门面核心实体别名；各业务域实现在同目录 morekit_*.go by:Leftyer dt:2025-11-01 拆分 dt:2026-11-16 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitutility"
	"gitee.com/Leftyer/more-kit/internal/kityaml"
)

type (
	/** Duration 支持 YAML 时长字符串与纳秒整数 */
	Duration = kityaml.Duration

	/* Entity-APIResult by:Leftyer dt:2025-11-01 */
	APIResult = kitutility.APIResult

	/* Entity-BaseIdEntity by:Leftyer dt:2025-11-01 */
	BaseIdEntity = kitutility.BaseIdEntity

	/* Entity-BasePageEntity by:Leftyer dt:2025-11-01 */
	BasePageEntity = kitutility.BasePageEntity

	/* Entity-BaseEntity by:Leftyer dt:2025-11-01 */
	BaseEntity = kitutility.BaseEntity

	/* Entity-PageResult by:Leftyer dt:2025-11-01 */
	PageResult[T any] = kitutility.PageResult[T]
)

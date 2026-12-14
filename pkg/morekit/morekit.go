/** morekit.go 核心 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitutility"
	"gitee.com/Leftyer/more-kit/internal/kityaml"
)

type (
	/** Duration 支持 YAML 时长字符串与纳秒整数 by:Leftyer dt:2024-08-06 */
	Duration = kityaml.Duration

	/** Entity-APIResult by:Leftyer dt:2024-08-06 */
	APIResult = kitutility.APIResult

	/** Entity-BaseIdEntity by:Leftyer dt:2024-08-06 */
	BaseIdEntity = kitutility.BaseIdEntity

	/** Entity-BasePageEntity by:Leftyer dt:2024-08-06 */
	BasePageEntity = kitutility.BasePageEntity

	/** Entity-BaseEntity by:Leftyer dt:2024-08-06 */
	BaseEntity = kitutility.BaseEntity

	/** Entity-PageResult by:Leftyer dt:2024-08-06 */
	PageResult[T any] = kitutility.PageResult[T]
)

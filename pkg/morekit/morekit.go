/** morekit.go 核心 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"fmt"
	"time"

	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
	"github.com/LeftyerPro/more-kit/internal/kityaml"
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

/** morekit_api_reply.go 门面对外统一的 API 回复文案与排序默认值 by:Leftyer dt:2024-08-06 */

/** 回复文案在 20 多个服务门面里重复出现，统一在此维护，避免同一动作在不同接口返回不同措辞 by:Leftyer dt:2024-08-06 */
const (
	msgQueryOK       = `查询成功`
	msgCreateOK      = `新增成功`
	msgUpdateOK      = `编辑成功`
	msgDeleteOK      = `删除成功`
	msgBatchDeleteOK = `批量删除成功`
	msgFetchOK       = `获取成功`
)

/** 列表查询的默认排序列与方向，DB 列名是 snake_case，不能改成驼峰 by:Leftyer dt:2024-08-06 */
const (
	colCTime  = `ctime`
	orderAsc  = `asc`
	orderDesc = `desc`
)

/** 各业务实体在 CRUD 门面中的统一名称，避免同文件内多次重复中文字面量 by:Leftyer dt:2024-08-06 */
const (
	entityApprovalFlow     = `审批链`
	entityApprovalFlowNode = `审批链节点`
	entityApprovalTask     = `审批任务`
	entitySysLog           = `日志`
)

/** morekit_version.go 当前版本写入 sys_dict by:Leftyer dt:2024-08-06 */

/** 版本字典行的固定主键与键名 by:Leftyer dt:2024-08-06 */
const (
	versionDictID  = `01KZZBE993ZS327WF0SNHW1X7A`
	versionDictKey = `CurrtVersion`
)

/** TimeLayout 是 sys_* 与业务表审计时间字段的统一格式，全仓唯一真源，禁止再写字面量 by:Leftyer dt:2026-12-15 */
const TimeLayout = kitrepository.TimeLayout

/** Now 返回 TimeLayout 格式的当前时间，替代各处 time.Now().Format 字面量 by:Leftyer dt:2026-12-15 */
func Now() string { return time.Now().Format(TimeLayout) }

/** DBUpVersion 将当前版本幂等写入 sys_dict(CurrtVersion)，PostgreSQL/SQLite 通用；空版本直接拒绝 by:Leftyer dt:2024-08-06 */
func DBUpVersion(ctx context.Context, db DBer, version string) error {
	if version == `` {
		return fmt.Errorf(`当前版本不能为空`)
	}
	now := time.Now().Format(TimeLayout)
	_, err := db.Exec(ctx, `INSERT INTO sys_dict (id, ctime, utime, isdeleted, remark, dickey, dicval, dictype, sortorder) VALUES ($1, $2, $3, 0, '当前版本', $4, $5, 1, 1) ON CONFLICT(id) DO UPDATE SET utime = excluded.utime, dicval = excluded.dicval`, versionDictID, now, now, versionDictKey, version)
	if err != nil {
		return fmt.Errorf(`写入当前版本 %s 失败: %w`, version, err)
	}
	return nil
}

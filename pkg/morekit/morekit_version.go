/** morekit_version.go 当前版本写入 sys_dict by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"fmt"
	"time"

	"github.com/Leftyer/more-kit/internal/kitrepository"
)

/** 版本字典行的固定主键与键名 by:Leftyer dt:2024-08-06 */
const (
	versionDictID  = `01KZZBE993ZS327WF0SNHW1X7A`
	versionDictKey = `CurrtVersion`
)

/** 是 sys_* 与业务表审计时间字段的统一格式，全仓唯一真源，禁止再写字面量 by:Leftyer dt:2026-12-15 */
const TimeLayout = kitrepository.TimeLayout

/** 返回 TimeLayout 格式的当前时间，替代各处 time.Now().Format 字面量 by:Leftyer dt:2026-12-15 */
func Now() string { return time.Now().Format(TimeLayout) }

/** 将当前版本幂等写入 sys_dict(CurrtVersion)，PostgreSQL/SQLite 通用；空版本直接拒绝 by:Leftyer dt:2024-08-06 */
func DBUpVersion(ctx context.Context, db DBer, version string) error {
	if version == `` {
		return fmt.Errorf(`当前版本不能为空`)
	}
	now := Now()
	_, err := db.Exec(ctx, `INSERT INTO sys_dict (id, ctime, utime, isdeleted, remark, dickey, dicval, dictype, sortorder) VALUES ($1, $2, $3, 0, '当前版本', $4, $5, 1, 1) ON CONFLICT(id) DO UPDATE SET utime = excluded.utime, dicval = excluded.dicval`, versionDictID, now, now, versionDictKey, version)
	if err != nil {
		return fmt.Errorf(`写入当前版本 %s 失败: %w`, version, err)
	}
	return nil
}

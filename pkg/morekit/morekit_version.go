/* morekit_version.go 当前版本写入 sys_dict by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"fmt"
	"time"
)

/* 版本字典行的固定主键与键名 */
const (
	versionDictID  = "01KZZBE993ZS327WF0SNHW1X7A"
	versionDictKey = "CurrtVersion"
	versionLayout  = "2006-01-02 15:04:05"
)

/* DBUpVersion 将当前版本幂等写入 sys_dict(CurrtVersion)，PostgreSQL/SQLite 通用；空版本直接拒绝 by:Leftyer dt:2024-08-06 */
func DBUpVersion(ctx context.Context, db DBer, version string) error {
	/* 空版本写进字典会把库里的 CurrtVersion 冲掉，宿主下次比对就拿不到当前版本 */
	if version == "" {
		return fmt.Errorf("当前版本不能为空")
	}
	now := time.Now().Format(versionLayout)
	_, err := db.Exec(ctx,
		`INSERT INTO sys_dict (id, ctime, utime, isdeleted, remark, dickey, dicval, dictype, sortorder)
		 VALUES ($1, $2, $3, 0, '当前版本', $4, $5, 1, 1)
		 ON CONFLICT(id) DO UPDATE SET utime = excluded.utime, dicval = excluded.dicval`,
		versionDictID, now, now, versionDictKey, version,
	)
	if err != nil {
		return fmt.Errorf("写入当前版本 %s 失败: %w", version, err)
	}
	return nil
}

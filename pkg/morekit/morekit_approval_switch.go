/** morekit_approval_switch.go 审批开关装载 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

/** ApprovalFlagOn 读字典 dicval 判定审批是否开启 by:Leftyer dt:2024-08-06 */
func ApprovalFlagOn(ctx context.Context, db DBer) bool {
	if db == nil {
		return false
	}
	var value string
	if err := db.QueryRow(ctx, `SELECT dicval FROM sys_dict WHERE dickey = 'approval_enabled' AND isdeleted = 0`).Scan(&value); err != nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(value)) {
	case `1`, `true`, `on`, `yes`:
		return true
	}
	return false
}

/** LoadApprovalSwitch 开关注入 more-kit，开启时建表并执行附加种子，最后同步审批菜单 by:Leftyer dt:2024-08-06 */
func LoadApprovalSwitch(ctx context.Context, db DBer, seed ...func(context.Context, DBer) error) error {
	if db == nil {
		return errors.New(`数据库未初始化`)
	}
	enable := ApprovalFlagOn(ctx, db)
	/** 只切审批位，共享位沿用宿主启动时的设置，避免热重载把 enableShare 抹成 false by:Leftyer dt:2024-08-06 */
	SetFeatureFlags(EnableShare, enable)
	if enable {
		if err := DBInitBizSchema(ctx, db); err != nil {
			return fmt.Errorf(`初始化审批表失败: %w`, err)
		}
		for _, fn := range seed {
			if err := fn(ctx, db); err != nil {
				return err
			}
		}
	}
	if err := SyncApprovalMenus(ctx); err != nil {
		return fmt.Errorf(`同步审批菜单失败: %w`, err)
	}
	return nil
}

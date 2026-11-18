/* morekit_sys_helper.go 系统域启动期读取助手（字典值、分类树、用户 DTO 映射）
   by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
)

/*
 * GetSysDictValue: bootstrap-time KV read. Caller MUST pass explicit db (sqlite or PG).
 * Lives here so host main.go does not need to import kitRepository directly.
 * by:Leftyer dt:2026-10-14
 */
func GetSysDictValue(ctx context.Context, db DBer, key string) (string, error) {
	config, err := kitrepository.SysDictRepo(db).GetSingle(ctx, kitrepository.SysDictDto{Dickey: key})
	if err != nil {
		return "", err
	}
	return config.DicVal, nil
}

/* GetSysCategoryListByType: adjacency-list reader over sqlite DBManager by:Leftyer dt:2026-10-14 */
func GetSysCategoryListByType(ctx context.Context, categoryType int) ([]SysCategory, error) {
	list, err := kitrepository.SysCategoryRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysCategoryDto{CategoryType: categoryType},
	)
	if err != nil {
		return nil, err
	}
	out := make([]SysCategory, 0, len(list))
	for _, c := range list {
		if c != nil {
			out = append(out, *c)
		}
	}
	return out, nil
}

/*
 * GetSysUserDtoMapByIds: cross-repo hydrate primitive.
 * This IS the draft enrichOperatorInfo finally materialized (see UOR EnrichInfo #18).
 * Returns id->dto map consumed by SyncCurrentUserInfo / Log audit trail.
 * by:Leftyer dt:2026-10-14
 */
func GetSysUserDtoMapByIds(ctx context.Context, ids []string) (map[string]SysUserDto, error) {
	users, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserDto{IdIn: ids})
	if err != nil {
		return nil, err
	}
	m := make(map[string]SysUserDto, len(users))
	for _, u := range users {
		m[u.Id] = kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserDto](u)
	}
	return m, nil
}

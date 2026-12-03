/* morekit_sys_helper.go 系统域启动期读取助手（字典值、分类树、用户 DTO 映射）
   by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
)

/*
 * GetSysDictValue 启动期读字典值：调用方必须显式传入 db（sqlite 或 PG）
 * 放在这一层是为了让宿主 main.go 不必直接导入 kitrepository
 * by:Leftyer dt:2026-10-14
 */
func GetSysDictValue(ctx context.Context, db DBer, key string) (string, error) {
	/* 空键会让 dickey 过滤条件被跳过，GetSingle 变成"取表里任意一行"，把无关字典值当成配置返回 */
	if key == "" {
		return "", errors.New("字典键不能为空")
	}
	config, err := kitrepository.SysDictRepo(db).GetSingle(ctx, kitrepository.SysDictDto{Dickey: key})
	if err != nil {
		return "", err
	}
	return config.DicVal, nil
}

/* GetSysCategoryListByType 按分类类型查邻接树节点，走 sqlite by:Leftyer dt:2026-10-14 */
func GetSysCategoryListByType(ctx context.Context, categoryType int) ([]SysCategory, error) {
	/* categoryType 零值时 Int 条件被跳过，会把整棵分类树当成"某类型"返回，宿主按树装配菜单会串台 */
	if categoryType <= 0 {
		return nil, errors.New("分类类型必须为正整数")
	}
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
 * GetSysUserDtoMapByIds 跨仓回填原语：按 id 批量取用户 DTO
 * 返回 id → DTO 的映射，供 SyncCurrentUserInfo 与审计日志使用
 * by:Leftyer dt:2026-10-14
 */
func GetSysUserDtoMapByIds(ctx context.Context, ids []string) (map[string]SysUserDto, error) {
	/* 空列表直接空返回：IdIn 为空时 Where 会跳过条件，变成把整张用户表捞回来 */
	clean := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		clean = append(clean, id)
	}
	if len(clean) == 0 {
		return map[string]SysUserDto{}, nil
	}
	users, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserDto{IdIn: clean})
	if err != nil {
		return nil, err
	}
	m := make(map[string]SysUserDto, len(users))
	for _, u := range users {
		m[u.Id] = kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserDto](u)
	}
	return m, nil
}

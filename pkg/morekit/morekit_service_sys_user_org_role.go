/* morekit_service_sys_user_org_role.go 用户-组织-角色绑定服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
	"github.com/jackc/pgx/v5/pgxpool"
)

/* ========================== 用户-组织-角色绑定引擎 ========================== by:Leftyer dt:2026-10-14 */

/* SysUserOrgRoleService 用户-组织-角色绑定服务 by:Leftyer dt:2026-10-14 */
type SysUserOrgRoleService struct{}

/* ManSysUserOrgRoleService 构造函数 by:Leftyer dt:2026-10-14 */
func ManSysUserOrgRoleService() *SysUserOrgRoleService {
	return &SysUserOrgRoleService{}
}

/* GetSysUserOrgRoleSingle 单条查询 by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleSingle(
	ctx context.Context, query kitrepository.SysUserOrgRoleQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetSingle(
		ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), query, "关联记录",
	)
}

/* GetSysUserOrgRoleList 列表查询 by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleList(
	ctx context.Context, query kitrepository.SysUserOrgRoleQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetList(
		ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), query, "关联记录", "", "",
	)
}

/* GetSysUserOrgRoleCount 只查总数 by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleCount(
	ctx context.Context, query kitrepository.SysUserOrgRoleQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetCount(
		ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), query, "关联记录",
	)
}

/* GetSysUserOrgRolePage 分页查询 by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRolePage(
	ctx context.Context, query kitrepository.SysUserOrgRoleQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), query, "关联记录")
}

/* GetSysUserOrgRoleByUser 按用户查绑定 by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleByUser(ctx context.Context, userId string) kitutility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysUserOrgRoleDto{UserId: userId, SortField: colCTime, SortType: orderDesc},
	)
	if err != nil {
		return fail("查询用户关联失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgQueryOK,
		Data: kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](list),
	}
}

/* GetSysUserOrgRoleByOrg 按组织查绑定 by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleByOrg(ctx context.Context, orgId string) kitutility.APIResult {
	if orgId == "" {
		return fail("组织ID不能为空")
	}
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysUserOrgRoleDto{OrgId: orgId, SortField: colCTime, SortType: orderDesc},
	)
	if err != nil {
		return fail("查询组织关联失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgQueryOK,
		Data: kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](list),
	}
}

/* GetSysUserOrgRoleByRole 按角色查绑定 by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleByRole(ctx context.Context, roleId string) kitutility.APIResult {
	if roleId == "" {
		return fail("角色ID不能为空")
	}
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysUserOrgRoleDto{RoleId: roleId, SortField: colCTime, SortType: orderDesc},
	)
	if err != nil {
		return fail("查询角色关联失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgQueryOK,
		Data: kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](list),
	}
}

/* AddSysUserOrgRole 新增绑定 by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) AddSysUserOrgRole(
	ctx context.Context, dto kitrepository.SysUserOrgRoleDto,
) kitutility.APIResult {
	if dto.UserId == "" || dto.OrgId == "" || dto.RoleId == "" {
		return fail("用户ID、组织ID、角色ID均不能为空")
	}
	uor := kitmapper.MapperSingle[kitrepository.SysUserOrgRoleDto, *kitrepository.SysUserOrgRole](dto)
	if err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).Add(ctx, uor); err != nil {
		return fail("新增关联失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](uor),
	}
}

/* BatchAddSysUserOrgRole 批量新增绑定 by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) BatchAddSysUserOrgRole(
	ctx context.Context, dtos []kitrepository.SysUserOrgRoleDto,
) kitutility.APIResult {
	if len(dtos) == 0 {
		return fail("关联数据不能为空")
	}
	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	for _, d := range dtos {
		if d.UserId == "" || d.OrgId == "" || d.RoleId == "" {
			return fail("存在用户ID/组织ID/角色ID为空的记录")
		}
		uor := kitmapper.MapperSingle[kitrepository.SysUserOrgRoleDto, *kitrepository.SysUserOrgRole](d)
		if err := repo.Add(ctx, uor); err != nil {
			return fail("批量新增失败：" + err.Error())
		}
	}
	return kitutility.APIResult{Code: 1, Message: "批量新增成功"}
}

/* EditSysUserOrgRole 编辑绑定 by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) EditSysUserOrgRole(
	ctx context.Context, dto kitrepository.SysUserOrgRoleDto,
) kitutility.APIResult {
	if dto.Id == "" {
		return fail("记录ID不能为空")
	}
	if _, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetSingle(
		ctx, kitrepository.SysUserOrgRoleDto{Id: dto.Id},
	); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该记录")
		}
		return fail("查询失败：" + err.Error())
	}
	updateUor := kitmapper.MapperSingle[kitrepository.SysUserOrgRoleDto, *kitrepository.SysUserOrgRole](dto)
	if err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).Edit(ctx, updateUor); err != nil {
		return fail("编辑失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](updateUor),
	}
}

/* RemoveSysUserOrgRole 删除绑定 by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) RemoveSysUserOrgRole(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), id, "关联记录")
}

/* ClearByUser 清空该用户的全部绑定（软删） by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) ClearByUser(ctx context.Context, userId string) kitutility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil {
		return fail("查询用户关联失败：" + err.Error())
	}
	for _, uor := range list {
		if err := repo.Remove(ctx, uor.Id); err != nil {
			return fail("清除失败：" + err.Error())
		}
	}
	return kitutility.APIResult{Code: 1, Message: "清除成功"}
}

/* BatchRemoveSysUserOrgRole 批量删除绑定 by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) BatchRemoveSysUserOrgRole(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(
		ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), ids, "关联记录",
	)
}

/* BindUserOrgRoles 重新绑定：先清旧绑定再按笛卡尔积插入，事务按方言分支（pgx 用 $N，sqlite 用 ?） by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) BindUserOrgRoles(
	ctx context.Context, userId string, orgIds []string, roleIds []string,
) kitutility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	if len(orgIds) == 0 {
		return fail("组织ID列表不能为空")
	}
	if len(roleIds) == 0 {
		return fail("角色ID列表不能为空")
	}

	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	oldList, err := repo.GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil {
		return fail("查询旧关联失败：" + err.Error())
	}

	existingSet := make(map[string]bool)
	for _, uor := range oldList {
		if uor.IsDeleted == 0 {
			existingSet[uor.OrgId+"|"+uor.RoleId] = true
		}
	}

	type pair struct{ orgId, roleId string }
	toInsert := make([]pair, 0, len(orgIds)*len(roleIds))
	seen := make(map[string]bool)
	for _, orgId := range orgIds {
		for _, roleId := range roleIds {
			key := orgId + "|" + roleId
			if seen[key] || existingSet[key] {
				continue
			}
			seen[key] = true
			toInsert = append(toInsert, pair{orgId: orgId, roleId: roleId})
		}
	}
	toRemove := make([]string, 0, len(oldList))
	for _, uor := range oldList {
		if uor.IsDeleted == 0 && !seen[uor.OrgId+"|"+uor.RoleId] {
			toRemove = append(toRemove, uor.Id)
		}
	}
	if len(toInsert) == 0 && len(toRemove) == 0 {
		return kitutility.APIResult{Code: 1, Message: "绑定成功（无变更）"}
	}

	raw := kitrepository.DBManager.Raw()
	now := time.Now().Format("2006-01-02 15:04:05")

	if pool, ok := raw.(*pgxpool.Pool); ok {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return fail("开启事务失败：" + err.Error())
		}
		defer func() { _ = tx.Rollback(ctx) }()

		for _, id := range toRemove {
			if _, err := tx.Exec(
				ctx, `UPDATE sys_user_org_role SET isdeleted = 1, utime = $1 WHERE id = $2 AND isdeleted = 0`, now, id,
			); err != nil {
				return fail("清除旧关联失败：" + err.Error())
			}
		}

		/* 仅解绑时 toInsert 为空，空 VALUES 会让 INSERT 变成语法错误并回滚整个事务 */
		if len(toInsert) > 0 {
			valueStrings := make([]string, 0, len(toInsert))
			args := make([]any, 0, len(toInsert)*6)
			argPos := 1
			for _, p := range toInsert {
				id := uuid.NewV7().String()
				valueStrings = append(
					valueStrings,
					fmt.Sprintf("($%d, $%d, $%d, 0, '', $%d, $%d, $%d)", argPos, argPos+1, argPos+2, argPos+3, argPos+4, argPos+5),
				)
				args = append(args, id, now, now, userId, p.orgId, p.roleId)
				argPos += 6
			}
			insertSQL := fmt.Sprintf(
				`INSERT INTO sys_user_org_role (id, ctime, utime, isdeleted, remark, userid, orgid, roleid) VALUES %s`,
				strings.Join(valueStrings, ", "),
			)
			if _, err := tx.Exec(ctx, insertSQL, args...); err != nil {
				return fail("写入关联失败：" + err.Error())
			}
		}
		if err := tx.Commit(ctx); err != nil {
			return fail("提交事务失败：" + err.Error())
		}
		return kitutility.APIResult{Code: 1, Message: "绑定成功"}
	}

	if db, ok := raw.(*sql.DB); ok {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fail("开启事务失败：" + err.Error())
		}
		defer func() { _ = tx.Rollback() }()

		for _, id := range toRemove {
			if _, err := tx.ExecContext(
				ctx, `UPDATE sys_user_org_role SET isdeleted = 1, utime = ? WHERE id = ? AND isdeleted = 0`, now, id,
			); err != nil {
				return fail("清除旧关联失败：" + err.Error())
			}
		}

		if len(toInsert) > 0 {
			valueStrings := make([]string, 0, len(toInsert))
			args := make([]any, 0, len(toInsert)*6)
			for _, p := range toInsert {
				id := uuid.NewV7().String()
				valueStrings = append(valueStrings, "(?, ?, ?, 0, '', ?, ?, ?)")
				args = append(args, id, now, now, userId, p.orgId, p.roleId)
			}
			insertSQL := fmt.Sprintf(
				`INSERT INTO sys_user_org_role (id, ctime, utime, isdeleted, remark, userid, orgid, roleid) VALUES %s`,
				strings.Join(valueStrings, ", "),
			)
			if _, err := tx.ExecContext(ctx, insertSQL, args...); err != nil {
				return fail("写入关联失败：" + err.Error())
			}
		}
		if err := tx.Commit(); err != nil {
			return fail("提交事务失败：" + err.Error())
		}
		return kitutility.APIResult{Code: 1, Message: "绑定成功"}
	}

	return fail("不支持的数据库类型")
}

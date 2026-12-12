/** morekit_service_sys_user_org_role.go 用户-组织-角色绑定服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** SysUserOrgRoleService 用户-组织-角色绑定服务 by:Leftyer dt:2024-08-06 */
type SysUserOrgRoleService struct{}

/** ManSysUserOrgRoleService 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysUserOrgRoleService() *SysUserOrgRoleService {
	return &SysUserOrgRoleService{}
}

/** GetSysUserOrgRoleSingle 单条查询：需 UserInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleSingle(ctx context.Context, query kitrepository.SysUserOrgRoleQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `UserInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), query, `关联记录`)
}

/** GetSysUserOrgRoleList 列表查询：需 UserInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleList(ctx context.Context, query kitrepository.SysUserOrgRoleQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `UserInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetList(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), query, `关联记录`, ``, ``)
}

/** GetSysUserOrgRoleCount 只查总数：需 UserInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleCount(ctx context.Context, query kitrepository.SysUserOrgRoleQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `UserInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetCount(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), query, `关联记录`)
}

/** GetSysUserOrgRolePage 分页查询：需 UserInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) GetSysUserOrgRolePage(ctx context.Context, query kitrepository.SysUserOrgRoleQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `UserInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetPage(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), query, `关联记录`)
}

/** GetSysUserOrgRoleByUser 按用户查绑定：本人绑定放行，查他人需 UserInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleByUser(ctx context.Context, userId string) kitutility.APIResult {
	if userId == `` {
		return fail(`用户ID不能为空`)
	}
	if u := kitrepository.CurrentUser(ctx); u == nil || u.UserId() != userId {
		if err := requireReadPermis(ctx, `UserInfoView`, actCodeView); err != nil {
			return fail(err.Error())
		}
	}
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysUserOrgRoleDto{UserId: userId, SortField: colCTime, SortType: orderDesc},
	)
	if err != nil {
		return fail(`查询用户关联失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](list)}
}

/** GetSysUserOrgRoleByOrg 按组织查绑定：需 UserInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleByOrg(ctx context.Context, orgId string) kitutility.APIResult {
	if err := requireReadPermis(ctx, `UserInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	if orgId == `` {
		return fail(`组织ID不能为空`)
	}
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysUserOrgRoleDto{OrgId: orgId, SortField: colCTime, SortType: orderDesc},
	)
	if err != nil {
		return fail(`查询组织关联失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](list)}
}

/** GetSysUserOrgRoleByRole 按角色查绑定：需 UserInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleByRole(ctx context.Context, roleId string) kitutility.APIResult {
	if err := requireReadPermis(ctx, `UserInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	if roleId == `` {
		return fail(`角色ID不能为空`)
	}
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysUserOrgRoleDto{RoleId: roleId, SortField: colCTime, SortType: orderDesc},
	)
	if err != nil {
		return fail(`查询角色关联失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](list)}
}

/** AddSysUserOrgRole 新增绑定 by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) AddSysUserOrgRole(ctx context.Context, dto kitrepository.SysUserOrgRoleDto) kitutility.APIResult {
	if err := requirePermis(ctx, `UserInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.UserId == `` || dto.OrgId == `` || dto.RoleId == `` {
		return fail(`用户ID、组织ID、角色ID均不能为空`)
	}
	uor := kitmapper.MapperSingle[kitrepository.SysUserOrgRoleDto, *kitrepository.SysUserOrgRole](dto)
	if err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).Add(ctx, uor); err != nil {
		return fail(`新增关联失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](uor)}
}

/** BatchAddSysUserOrgRole 批量新增绑定 by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) BatchAddSysUserOrgRole(ctx context.Context, dtos []kitrepository.SysUserOrgRoleDto) kitutility.APIResult {
	if len(dtos) == 0 {
		return fail(`关联数据不能为空`)
	}
	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	userIds := make([]string, 0, len(dtos))
	for _, d := range dtos {
		if d.UserId == `` || d.OrgId == `` || d.RoleId == `` {
			return fail(`存在用户ID/组织ID/角色ID为空的记录`)
		}
		userIds = append(userIds, d.UserId)
	}

	exists := make(map[string]bool)
	uniq := make([]string, 0, len(userIds))
	for _, id := range userIds {
		if !exists[`u|`+id] {
			exists[`u|`+id] = true
			uniq = append(uniq, id)
		}
	}
	oldList, err := repo.GetList(ctx, kitrepository.SysUserOrgRoleDto{UserIdIn: uniq})
	if err != nil {
		return fail(`查询已有绑定失败：` + err.Error())
	}
	for _, uor := range oldList {
		exists[uor.UserId+`|`+uor.OrgId+`|`+uor.RoleId] = true
	}

	pending := make([]*kitrepository.SysUserOrgRole, 0, len(dtos))
	for _, d := range dtos {
		key := d.UserId + `|` + d.OrgId + `|` + d.RoleId
		if exists[key] {
			continue
		}
		exists[key] = true
		pending = append(pending, kitmapper.MapperSingle[kitrepository.SysUserOrgRoleDto, *kitrepository.SysUserOrgRole](d))
	}
	if len(pending) == 0 {
		return kitutility.APIResult{Code: 1, Message: `批量新增成功（无新增）`}
	}
	if err := kitdb.Transact(ctx, kitrepository.DBManager, func(tx kitdb.DBer) error {
		txRepo := kitrepository.SysUserOrgRoleRepo(tx)
		for _, uor := range pending {
			if err := txRepo.Add(ctx, uor); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return fail(`批量新增失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: `批量新增成功`}
}

/** EditSysUserOrgRole 编辑绑定 by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) EditSysUserOrgRole(ctx context.Context, dto kitrepository.SysUserOrgRoleDto) kitutility.APIResult {
	if err := requirePermis(ctx, `UserInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.Id == `` {
		return fail(`记录ID不能为空`)
	}
	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	uor, err := repo.GetSingle(ctx, kitrepository.SysUserOrgRoleDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该记录`)
		}
		return fail(`查询失败：` + err.Error())
	}
	if dto.UserId != `` {
		uor.UserId = dto.UserId
	}
	if dto.OrgId != `` {
		uor.OrgId = dto.OrgId
	}
	if dto.RoleId != `` {
		uor.RoleId = dto.RoleId
	}
	if dto.Remark != `` {
		uor.Remark = dto.Remark
	}
	if err := repo.Edit(ctx, uor); err != nil {
		return fail(`编辑失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](uor)}
}

/** RemoveSysUserOrgRole 删除绑定 by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) RemoveSysUserOrgRole(ctx context.Context, id string) kitutility.APIResult {
	if err := requirePermis(ctx, `UserInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudRemove(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), id, `关联记录`)
}

/** ClearByUser 清空该用户的全部绑定（软删），一次 BatchRemove 不掉半截 by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) ClearByUser(ctx context.Context, userId string) kitutility.APIResult {
	if err := requirePermis(ctx, `UserInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if userId == `` {
		return fail(`用户ID不能为空`)
	}
	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil {
		return fail(`查询用户关联失败：` + err.Error())
	}
	ids := make([]string, 0, len(list))
	for _, uor := range list {
		ids = append(ids, uor.Id)
	}
	if len(ids) == 0 {
		return kitutility.APIResult{Code: 1, Message: `清除成功`}
	}
	if err := repo.BatchRemove(ctx, ids); err != nil {
		return fail(`清除失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: `清除成功`}
}

/** BatchRemoveSysUserOrgRole 批量删除绑定 by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) BatchRemoveSysUserOrgRole(ctx context.Context, ids []string) kitutility.APIResult {
	if err := requirePermis(ctx, `UserInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudBatchRemove(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), ids, `关联记录`)
}

/** BindUserOrgRoles 重新绑定：先清旧绑定再按笛卡尔积插入，两库共用一套 $N 占位符与一个事务 by:Leftyer dt:2024-08-06 */
func (s *SysUserOrgRoleService) BindUserOrgRoles(ctx context.Context, userId string, orgIds []string, roleIds []string) kitutility.APIResult {
	/** 重绑定等于改写他人组织与角色，必须与同组写方法一样过授权 by:Leftyer dt:2024-08-06 */
	if err := requirePermis(ctx, `UserInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if userId == `` {
		return fail(`用户ID不能为空`)
	}
	if len(orgIds) == 0 {
		return fail(`组织ID列表不能为空`)
	}
	if len(roleIds) == 0 {
		return fail(`角色ID列表不能为空`)
	}

	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	oldList, err := repo.GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil {
		return fail(`查询旧关联失败：` + err.Error())
	}

	existingSet := make(map[string]bool)
	for _, uor := range oldList {
		if uor.IsDeleted == 0 {
			existingSet[uor.OrgId+`|`+uor.RoleId] = true
		}
	}

	type pair struct{ orgId, roleId string }
	toInsert := make([]pair, 0, len(orgIds)*len(roleIds))
	seen := make(map[string]bool)
	for _, orgId := range orgIds {
		for _, roleId := range roleIds {
			key := orgId + `|` + roleId
			if seen[key] {
				continue
			}
			seen[key] = true
			if existingSet[key] {
				continue
			}
			toInsert = append(toInsert, pair{orgId: orgId, roleId: roleId})
		}
	}
	toRemove := make([]string, 0, len(oldList))
	for _, uor := range oldList {
		if uor.IsDeleted == 0 && !seen[uor.OrgId+`|`+uor.RoleId] {
			toRemove = append(toRemove, uor.Id)
		}
	}
	if len(toInsert) == 0 && len(toRemove) == 0 {
		return kitutility.APIResult{Code: 1, Message: `绑定成功（无变更）`}
	}

	now := time.Now().Format(`2006-01-02 15:04:05`)
	err = kitdb.Transact(ctx, kitrepository.DBManager, func(tx kitdb.DBer) error {
		txRepo := kitrepository.SysUserOrgRoleRepo(tx)
		if len(toRemove) > 0 {
			if err := txRepo.BatchRemove(ctx, toRemove); err != nil {
				return fmt.Errorf(`清除旧关联失败：%w`, err)
			}
		}
		if len(toInsert) == 0 {
			return nil
		}
		valueStrings := make([]string, 0, len(toInsert))
		args := make([]any, 0, len(toInsert)*6)
		for i, p := range toInsert {
			base := i * 6
			valueStrings = append(valueStrings, fmt.Sprintf(`($%d, $%d, $%d, 0, '', $%d, $%d, $%d)`, base+1, base+2, base+3, base+4, base+5, base+6))
			args = append(args, uuid.NewV7().String(), now, now, userId, p.orgId, p.roleId)
		}
		insertSQL := fmt.Sprintf(`INSERT INTO sys_user_org_role (id, ctime, utime, isdeleted, remark, userid, orgid, roleid) VALUES %s`, strings.Join(valueStrings, `, `))
		if _, err := tx.Exec(ctx, insertSQL, args...); err != nil {
			return fmt.Errorf(`写入关联失败：%w`, err)
		}
		return nil
	})
	if err != nil {
		return fail(err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: `绑定成功`}
}

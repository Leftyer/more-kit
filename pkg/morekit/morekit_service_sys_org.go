/** morekit_service_sys_org.go 组织邻接树服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** SysOrgService 组织域服务 by:Leftyer dt:2024-08-06 */
type SysOrgService struct{}

/** ManSysOrgService 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysOrgService() *SysOrgService {
	return &SysOrgService{}
}

/** GetSysOrgSingle 单条查询 by:Leftyer dt:2024-08-06 */
func (s *SysOrgService) GetSysOrgSingle(ctx context.Context, query kitrepository.SysOrgQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysOrgRepo(kitrepository.DBManager), query, `组织`)
}

/** GetSysOrgList 按 sortorder 升序（历史列名） by:Leftyer dt:2024-08-06 */
func (s *SysOrgService) GetSysOrgList(ctx context.Context, query kitrepository.SysOrgQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.SysOrgRepo(kitrepository.DBManager), query, `组织`, `sortorder`, orderAsc)
}

/** GetSysOrgCount 只查总数 by:Leftyer dt:2024-08-06 */
func (s *SysOrgService) GetSysOrgCount(ctx context.Context, query kitrepository.SysOrgQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysOrgRepo(kitrepository.DBManager), query, `组织`)
}

/** GetSysOrgPage 分页查询 by:Leftyer dt:2024-08-06 */
func (s *SysOrgService) GetSysOrgPage(ctx context.Context, query kitrepository.SysOrgQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysOrgRepo(kitrepository.DBManager), query, `组织`)
}

/** AddSysOrg 新增组织：组织编码唯一 + 校验父级存在 + 排序号自增 by:Leftyer dt:2024-08-06 */
func (s *SysOrgService) AddSysOrg(ctx context.Context, dto kitrepository.SysOrgDto) kitutility.APIResult {
	if err := requirePermis(ctx, `OrgInfoView`, actCodeAdd); err != nil {
		return fail(err.Error())
	}
	dto.OrgCode, dto.OrgName = strings.TrimSpace(dto.OrgCode), strings.TrimSpace(dto.OrgName)
	if dto.OrgCode == `` {
		return fail(`组织编码不能为空`)
	}
	if dto.OrgName == `` {
		return fail(`组织名称不能为空`)
	}
	if dto.SortOrder < 0 {
		return fail(`排序号不能小于0`)
	}

	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)

	list, err := repo.GetList(ctx, kitrepository.SysOrgDto{OrgCode: dto.OrgCode})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	if len(list) > 0 {
		return fail(`组织编码已存在，不能重复添加`)
	}

	if dto.ParentId != `` {
		if _, err := repo.GetSingle(ctx, kitrepository.SysOrgDto{Id: dto.ParentId}); err != nil {
			if errors.Is(err, kitrepository.ErrRecordNotFound) {
				return fail(`父级组织不存在`)
			}
			return fail(`查询父级组织失败：` + err.Error())
		}
	}

	if dto.SortOrder == 0 {
		list, err := repo.GetList(ctx, kitrepository.SysOrgDto{ParentId: dto.ParentId})
		if err != nil {
			return fail(`校验list失败：` + err.Error())
		}
		if len(list) > 0 {
			maxSort := 0
			for _, item := range list {
				maxSort = max(maxSort, item.SortOrder)
			}
			dto.SortOrder = maxSort + 1
		}
	}

	org := kitmapper.MapperSingle[kitrepository.SysOrgDto, *kitrepository.SysOrg](dto)
	if err := repo.Add(ctx, org); err != nil {
		return fail(`新增组织失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.SysOrg, kitrepository.SysOrgDto](org)}
}

/** EditSysOrg 编辑组织：用 visited 集合防环，改编码时重查唯一 by:Leftyer dt:2024-08-06 */
func (s *SysOrgService) EditSysOrg(ctx context.Context, dto kitrepository.SysOrgDto) kitutility.APIResult {
	if err := requirePermis(ctx, `OrgInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.Id == `` {
		return fail(`组织ID不能为空`)
	}
	dto.OrgCode, dto.OrgName = strings.TrimSpace(dto.OrgCode), strings.TrimSpace(dto.OrgName)
	if dto.OrgCode == `` {
		return fail(`组织编码不能为空`)
	}
	if dto.OrgName == `` {
		return fail(`组织名称不能为空`)
	}
	if dto.SortOrder < 0 {
		return fail(`排序号不能小于0`)
	}

	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)

	oldOrg, err := repo.GetSingle(ctx, kitrepository.SysOrgDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该组织`)
		}
		return fail(`查询组织失败：` + err.Error())
	}

	if dto.ParentId != `` && dto.ParentId == dto.Id {
		return fail(`父级组织不能选择自己`)
	}

	if dto.ParentId != `` {
		parent, err := repo.GetSingle(ctx, kitrepository.SysOrgDto{Id: dto.ParentId})
		if err != nil {
			if errors.Is(err, kitrepository.ErrRecordNotFound) {
				return fail(`父级组织不存在`)
			}
			return fail(`查询父级组织失败：` + err.Error())
		}
		visited := make(map[string]struct{}, 8)
		for parent != nil && parent.ParentId != `` {
			if parent.ParentId == dto.Id {
				return fail(`不能将父级设置为自己的子组织，避免循环引用`)
			}
			if _, ok := visited[parent.Id]; ok {
				break
			}
			visited[parent.Id] = struct{}{}
			next, err := repo.GetSingle(ctx, kitrepository.SysOrgDto{Id: parent.ParentId})
			if err != nil {
				if errors.Is(err, kitrepository.ErrRecordNotFound) {
					break
				}
				return fail(`查询父级组织失败：` + err.Error())
			}
			parent = next
		}
	}

	if dto.OrgCode != oldOrg.OrgCode {
		existing, err := repo.GetList(ctx, kitrepository.SysOrgDto{OrgCode: dto.OrgCode})
		if err != nil {
			return fail(`校验existing失败：` + err.Error())
		}
		if len(existing) > 0 {
			return fail(`组织编码已存在，不能重复`)
		}
	}

	updateOrg := kitmapper.MapperSingle[kitrepository.SysOrgDto, *kitrepository.SysOrg](dto)
	if err := repo.Edit(ctx, updateOrg); err != nil {
		return fail(`编辑组织失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.SysOrg, kitrepository.SysOrgDto](updateOrg)}
}

/** RemoveSysOrg 删除组织：存在子节点则拒绝，删完清掉该组织的用户绑定 by:Leftyer dt:2024-08-06 */
func (s *SysOrgService) RemoveSysOrg(ctx context.Context, id string) kitutility.APIResult {
	if err := requirePermis(ctx, `OrgInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	if id == `` {
		return fail(`组织ID不能为空`)
	}
	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)

	if children, err := repo.GetList(ctx, kitrepository.SysOrgDto{ParentId: id}); err != nil {
		return fail(`检查子组织失败：` + err.Error())
	} else if len(children) > 0 {
		return fail(`该组织下存在子组织，无法删除`)
	}

	if err := repo.Remove(ctx, id); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该组织`)
		}
		return fail(`删除组织失败：` + err.Error())
	}
	if err := clearUserBindsByOrgs(ctx, []string{id}); err != nil {
		return fail(`组织已删除，但清理用户组织绑定失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgDeleteOK}
}

/** BatchRemoveSysOrg 批量删除：一次 IN 查子节点，删完整批清掉用户绑定 by:Leftyer dt:2024-08-06 */
func (s *SysOrgService) BatchRemoveSysOrg(ctx context.Context, ids []string) kitutility.APIResult {
	if err := requirePermis(ctx, `OrgInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	if len(ids) == 0 {
		return fail(`组织ID列表不能为空`)
	}
	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)
	if children, err := repo.GetList(ctx, kitrepository.SysOrgDto{ParentIdIn: ids}); err != nil {
		return fail(`检查子组织失败：` + err.Error())
	} else if len(children) > 0 {
		return fail(`组织 ` + children[0].ParentId + ` 下存在子组织，无法删除`)
	}
	if err := repo.BatchRemove(ctx, ids); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到符合条件的组织`)
		}
		if errors.Is(err, kitrepository.ErrEmptyList) {
			return fail(`ID列表为空`)
		}
		return fail(`批量删除组织失败：` + err.Error())
	}
	if err := clearUserBindsByOrgs(ctx, ids); err != nil {
		return fail(`组织已删除，但清理用户组织绑定失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgBatchDeleteOK}
}

/** clearUserBindsByOrgs 按 orgid IN 一次清掉 sys_user_org_role，避免删组织后用户仍挂着已删组织 by:Leftyer dt:2024-08-06 */
func clearUserBindsByOrgs(ctx context.Context, orgIds []string) error {
	if len(orgIds) == 0 {
		return nil
	}
	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.SysUserOrgRoleDto{OrgIdIn: orgIds})
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(list))
	for _, uor := range list {
		ids = append(ids, uor.Id)
	}
	if len(ids) == 0 {
		return nil
	}
	return repo.BatchRemove(ctx, ids)
}

/** GetDescendantOrgIds 广度优先遍历子树，含根节点；用 seen 防脏数据成环时死循环 by:Leftyer dt:2024-08-06 */
func GetDescendantOrgIds(ctx context.Context, rootOrgId string) ([]string, error) {
	if strings.TrimSpace(rootOrgId) == `` {
		return []string{}, nil
	}
	var result []string
	queue := []string{rootOrgId}
	seen := map[string]bool{rootOrgId: true}

	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		result = append(result, current)

		list, err := repo.GetList(ctx, kitrepository.SysOrgDto{ParentId: current})
		if err != nil {
			return nil, err
		}
		for _, org := range list {
			if seen[org.Id] {
				continue
			}
			seen[org.Id] = true
			queue = append(queue, org.Id)
		}
	}
	return result, nil
}

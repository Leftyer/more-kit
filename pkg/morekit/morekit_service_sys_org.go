/* morekit_service_sys_org.go 组织邻接树服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* ========================== service_sys_org.go : org adjacency tree ========================== by:Leftyer
   dt:2026-10-14 */

/* SysOrgService : org domain service by:Leftyer dt:2026-10-14 */
type SysOrgService struct{}

/* ManSysOrgService : constructor by:Leftyer dt:2026-10-14 */
func ManSysOrgService() *SysOrgService {
	return &SysOrgService{}
}

/* GetSysOrgSingle by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) GetSysOrgSingle(ctx context.Context, query kitrepository.SysOrgQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysOrgRepo(kitrepository.DBManager), query, "组织")
}

/* GetSysOrgList : sortorder asc (legacy colname) by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) GetSysOrgList(ctx context.Context, query kitrepository.SysOrgQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(
		ctx, kitrepository.SysOrgRepo(kitrepository.DBManager), query, "组织", "sortorder", orderAsc,
	)
}

/* GetSysOrgCount by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) GetSysOrgCount(ctx context.Context, query kitrepository.SysOrgQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysOrgRepo(kitrepository.DBManager), query, "组织")
}

/* GetSysOrgPage by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) GetSysOrgPage(ctx context.Context, query kitrepository.SysOrgQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysOrgRepo(kitrepository.DBManager), query, "组织")
}

/* AddSysOrg : OrgCode uniqueness + parent exist + auto SortOrder by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) AddSysOrg(ctx context.Context, dto kitrepository.SysOrgDto) kitutility.APIResult {
	if dto.OrgCode == "" {
		return fail("组织编码不能为空")
	}
	if dto.OrgName == "" {
		return fail("组织名称不能为空")
	}
	if dto.SortOrder < 0 {
		return fail("排序号不能小于0")
	}

	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)

	list, err := repo.GetList(ctx, kitrepository.SysOrgDto{OrgCode: dto.OrgCode})
	if err != nil {
		return fail("校验list失败：" + err.Error())
	}
	if len(list) > 0 {
		return fail("组织编码已存在，不能重复添加")
	}

	if dto.ParentId != "" {
		if _, err := repo.GetSingle(ctx, kitrepository.SysOrgDto{Id: dto.ParentId}); err != nil {
			if errors.Is(err, kitrepository.ErrRecordNotFound) {
				return fail("父级组织不存在")
			}
			return fail("查询父级组织失败：" + err.Error())
		}
	}

	if dto.SortOrder == 0 {
		list, err := repo.GetList(ctx, kitrepository.SysOrgDto{ParentId: dto.ParentId})
		if err != nil {
			return fail("校验list失败：" + err.Error())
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
		return fail("新增组织失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysOrg, kitrepository.SysOrgDto](org),
	}
}

/* EditSysOrg : cycle guard with visited set + OrgCode re-dup by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) EditSysOrg(ctx context.Context, dto kitrepository.SysOrgDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("组织ID不能为空")
	}
	if dto.OrgCode == "" {
		return fail("组织编码不能为空")
	}
	if dto.OrgName == "" {
		return fail("组织名称不能为空")
	}
	if dto.SortOrder < 0 {
		return fail("排序号不能小于0")
	}

	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)

	oldOrg, err := repo.GetSingle(ctx, kitrepository.SysOrgDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该组织")
		}
		return fail("查询组织失败：" + err.Error())
	}

	if dto.ParentId != "" && dto.ParentId == dto.Id {
		return fail("父级组织不能选择自己")
	}

	if dto.ParentId != "" {
		current, err := repo.GetSingle(ctx, kitrepository.SysOrgDto{Id: dto.ParentId})
		if err != nil {
			if errors.Is(err, kitrepository.ErrRecordNotFound) {
				return fail("父级组织不存在")
			}
			return fail("查询父级组织失败：" + err.Error())
		}
		visited := make(map[string]struct{})
		for current != nil && current.ParentId != "" {
			if current.ParentId == dto.Id {
				return fail("不能将父级设置为自己的子组织，避免循环引用")
			}
			if _, ok := visited[current.Id]; ok {
				break
			}
			visited[current.Id] = struct{}{}
			if next, err := repo.GetSingle(ctx, kitrepository.SysOrgDto{Id: current.ParentId}); err == nil {
				current = next
			} else {
				break
			}
		}
	}

	if dto.OrgCode != oldOrg.OrgCode {
		existing, err := repo.GetList(
			ctx, kitrepository.SysOrgDto{OrgCode: dto.OrgCode},
		)
		if err != nil {
			return fail("校验existing失败：" + err.Error())
		}
		if len(existing) > 0 {
			return fail("组织编码已存在，不能重复")
		}
	}

	updateOrg := kitmapper.MapperSingle[kitrepository.SysOrgDto, *kitrepository.SysOrg](dto)
	if err := repo.Edit(ctx, updateOrg); err != nil {
		return fail("编辑组织失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysOrg, kitrepository.SysOrgDto](updateOrg),
	}
}

/* RemoveSysOrg : reject if children exist by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) RemoveSysOrg(ctx context.Context, id string) kitutility.APIResult {
	if id == "" {
		return fail("组织ID不能为空")
	}
	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)

	if children, err := repo.GetList(ctx, kitrepository.SysOrgDto{ParentId: id}); err != nil {
		return fail("检查子组织失败：" + err.Error())
	} else if len(children) > 0 {
		return fail("该组织下存在子组织，无法删除")
	}

	if err := repo.Remove(ctx, id); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该组织")
		}
		return fail("删除组织失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgDeleteOK}
}

/* BatchRemoveSysOrg : per-id child probe loop by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) BatchRemoveSysOrg(ctx context.Context, ids []string) kitutility.APIResult {
	if len(ids) == 0 {
		return fail("组织ID列表不能为空")
	}
	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)
	for _, id := range ids {
		if children, err := repo.GetList(ctx, kitrepository.SysOrgDto{ParentId: id}); err != nil {
			return fail("检查子组织失败：" + err.Error())
		} else if len(children) > 0 {
			return fail("组织 " + id + " 下存在子组织，无法删除")
		}
	}
	if err := repo.BatchRemove(ctx, ids); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到符合条件的组织")
		}
		if errors.Is(err, kitrepository.ErrEmptyList) {
			return fail("ID列表为空")
		}
		return fail("批量删除组织失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgBatchDeleteOK}
}

/* GetDescendantOrgIds : BFS tree walker, root inclusive; seen 防脏数据成环时死循环 by:Leftyer dt:2026-12-03 */
func GetDescendantOrgIds(ctx context.Context, rootOrgId string) ([]string, error) {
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

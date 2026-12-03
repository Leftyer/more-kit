/* morekit_service_sys_category.go 分类邻接树服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* ========================== service_sys_category.go : adjacency-list + RBAC gate ==========================
   by:Leftyer dt:2026-10-14 */

/* SysCategoryService : category/adjacency-tree service by:Leftyer dt:2026-10-14 */
type SysCategoryService struct{}

/* ManSysCategoryService : constructor by:Leftyer dt:2026-10-14 */
func ManSysCategoryService() *SysCategoryService { return &SysCategoryService{} }

/* GetSysCategorySingle : generic single by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) GetSysCategorySingle(
	ctx context.Context, query kitrepository.SysCategoryQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysCategoryRepo(kitrepository.DBManager), query, "分类")
}

/*
 * GetSysCategoryList: GLOBAL RBAC GATE.
 * Roles come from the server-side login snapshot only: query.Roles is caller-controlled and a forged
 * admin role id would otherwise pass isRoot.
 * Non-root: IdIn = getMenuIdsByRoleIds(ctx, roles); empty grant set denies (returns empty list),
 * never falls through to "no filter" (BuildWhere skips IN when idIn is empty).
 * Root (admin/root) bypasses menu filter entirely.
 * Sort literal 'categorytype,sortorder' (legacy colname, do not rename).
 * by:Leftyer dt:2026-12-03
 */
func (s *SysCategoryService) GetSysCategoryList(
	ctx context.Context, query kitrepository.SysCategoryQuery,
) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysCategoryQuery, kitrepository.SysCategoryDto](query)
	dto.SortField = `categorytype,sortorder`
	dto.SortType = orderAsc
	roles := currentRoleIDs(ctx)
	if !isRoot(ctx, roles) {
		if dto.IdIn = getMenuIdsByRoleIds(ctx, roles); len(dto.IdIn) == 0 {
			return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: []*kitrepository.SysCategoryDto{}}
		}
	}
	list, err := kitrepository.SysCategoryRepo(kitrepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail("获取分类列表失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgQueryOK,
		Data: kitmapper.MapperBatch[*kitrepository.SysCategory, kitrepository.SysCategoryDto](list),
	}
}

/* GetSysCategoryCount by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) GetSysCategoryCount(
	ctx context.Context, query kitrepository.SysCategoryQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysCategoryRepo(kitrepository.DBManager), query, "分类")
}

/* GetSysCategoryPage by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) GetSysCategoryPage(
	ctx context.Context, query kitrepository.SysCategoryQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysCategoryRepo(kitrepository.DBManager), query, "分类")
}

/* AddSysCategory: parent-existence check + (Tag,CategoryType) uniqueness by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) AddSysCategory(
	ctx context.Context, dto kitrepository.SysCategoryDto,
) kitutility.APIResult {
	if dto.Title == "" {
		return fail("分类名称不能为空")
	}
	if dto.Icon == "" {
		return fail("分类图标不能为空")
	}
	if dto.Tag == "" {
		return fail("分类标识Tag不能为空")
	}
	if dto.SortOrder < 0 {
		return fail("排序号不能小于0")
	}
	repo := kitrepository.SysCategoryRepo(kitrepository.DBManager)

	if dto.ParentId != "" {
		if _, err := repo.GetSingle(ctx, kitrepository.SysCategoryDto{Id: dto.ParentId}); err != nil {
			if errors.Is(err, kitrepository.ErrRecordNotFound) {
				return fail("父级分类不存在")
			}
			return fail("查询父级分类失败：" + err.Error())
		}
	}

	tagQuery := kitrepository.SysCategoryDto{Tag: dto.Tag}
	if dto.CategoryType > 0 {
		tagQuery.CategoryType = dto.CategoryType
	}
	if list, err := repo.GetList(ctx, tagQuery); err != nil {
		return fail("校验标识失败：" + err.Error())
	} else if len(list) > 0 {
		return fail("标识Tag已存在，请更换后重试")
	}

	cate := kitmapper.MapperSingle[kitrepository.SysCategoryDto, *kitrepository.SysCategory](dto)
	if err := repo.Add(ctx, cate); err != nil {
		return fail("新增分类失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysCategory, kitrepository.SysCategoryDto](cate),
	}
}

/* EditSysCategory: cycle-reference guard + tag-uniqueness re-check excluding self by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) EditSysCategory(
	ctx context.Context, dto kitrepository.SysCategoryDto,
) kitutility.APIResult {
	if dto.Id == "" {
		return fail("分类ID不能为空")
	}
	if dto.Title == "" {
		return fail("分类名称不能为空")
	}
	if dto.Icon == "" {
		return fail("分类图标不能为空")
	}
	if dto.Tag == "" {
		return fail("分类标识Tag不能为空")
	}
	if dto.SortOrder < 0 {
		return fail("排序号不能小于0")
	}
	repo := kitrepository.SysCategoryRepo(kitrepository.DBManager)

	oldCate, err := repo.GetSingle(ctx, kitrepository.SysCategoryDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该分类")
		}
		return fail("查询分类失败：" + err.Error())
	}

	/* cycle-reference walk: reject child becoming ancestor of itself */
	if dto.ParentId != "" {
		if dto.ParentId == dto.Id {
			return fail("父级分类不能选择自己")
		}
		current := dto.ParentId
		for current != "" {
			parent, err := repo.GetSingle(ctx, kitrepository.SysCategoryDto{Id: current})
			if err != nil || parent == nil {
				break
			}
			if parent.ParentId == dto.Id {
				return fail("不能将父级设置为自己的子分类，避免循环引用")
			}
			current = parent.ParentId
		}
	}

	/* tag uniqueness only if key dims actually changed */
	if dto.Tag != oldCate.Tag || dto.CategoryType != oldCate.CategoryType {
		tagQuery := kitrepository.SysCategoryDto{Tag: dto.Tag}
		if dto.CategoryType > 0 {
			tagQuery.CategoryType = dto.CategoryType
		}
		if list, err := repo.GetList(ctx, tagQuery); err != nil {
			return fail("校验标识失败：" + err.Error())
		} else {
			for _, e := range list {
				if e.Id != dto.Id {
					return fail("标识Tag已存在，请更换后重试")
				}
			}
		}
	}

	cate := kitmapper.MapperSingle[kitrepository.SysCategoryDto, *kitrepository.SysCategory](dto)
	if err := repo.Edit(ctx, cate); err != nil {
		return fail("编辑分类失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysCategory, kitrepository.SysCategoryDto](cate),
	}
}

/* RemoveSysCategory: reject if any child nodes exist (ParentId probe) by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) RemoveSysCategory(ctx context.Context, id string) kitutility.APIResult {
	if id == "" {
		return fail("分类ID不能为空")
	}
	repo := kitrepository.SysCategoryRepo(kitrepository.DBManager)
	if list, err := repo.GetList(ctx, kitrepository.SysCategoryDto{ParentId: id}); err != nil {
		return fail("检查子分类失败：" + err.Error())
	} else if len(list) > 0 {
		return fail("该分类下存在子分类，无法删除")
	}
	if err := repo.Remove(ctx, id); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该分类")
		}
		return fail("删除分类失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgDeleteOK}
}

/* BatchRemoveSysCategory: child-probe loop per id before batch soft-delete by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) BatchRemoveSysCategory(ctx context.Context, ids []string) kitutility.APIResult {
	if len(ids) == 0 {
		return fail("分类ID列表不能为空")
	}
	repo := kitrepository.SysCategoryRepo(kitrepository.DBManager)
	for _, id := range ids {
		if list, err := repo.GetList(ctx, kitrepository.SysCategoryDto{ParentId: id}); err != nil {
			return fail("检查子分类失败：" + err.Error())
		} else if len(list) > 0 {
			return fail("分类 " + id + " 下存在子分类，无法删除")
		}
	}
	if err := repo.BatchRemove(ctx, ids); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到符合条件的分类")
		}
		if errors.Is(err, kitrepository.ErrEmptyList) {
			return fail("ID列表为空")
		}
		return fail("批量删除分类失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgBatchDeleteOK}
}

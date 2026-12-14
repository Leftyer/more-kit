/** morekit_service_sys_category.go 分类邻接树服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** SysCategoryService 分类邻接树服务 by:Leftyer dt:2024-08-06 */
type SysCategoryService struct{}

/** maxCategoryDepth 父链上溯步数上限，超限视为脏数据成环（与宿主菜单层级经验值一致） by:Leftyer dt:2024-08-06 */
const maxCategoryDepth = 64

/** clearRolePermisByMenus 删除分类节点后清掉指向它的角色授权，避免矩阵里留下点不开的孤儿菜单 by:Leftyer dt:2024-08-06 */
func clearRolePermisByMenus(ctx context.Context, menuIds []string) error {
	if len(menuIds) == 0 {
		return nil
	}
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.SysRolePermisDto{MenuIdIn: menuIds})
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(list))
	for _, rp := range list {
		ids = append(ids, rp.Id)
	}
	if len(ids) == 0 {
		return nil
	}
	return repo.BatchRemove(ctx, ids)
}

/** ManSysCategoryService 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysCategoryService() *SysCategoryService { return &SysCategoryService{} }

/** GetSysCategorySingle 通用单条查询 by:Leftyer dt:2024-08-06 */
func (s *SysCategoryService) GetSysCategorySingle(ctx context.Context, query kitrepository.SysCategoryQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysCategoryRepo(kitrepository.DBManager), query, `分类`)
}

/** GetSysCategoryList 全局权限闸门： 角色只从服务端登录快照取：query.Roles 由调用方控制，伪造管理员角色 id 就能骗过 isRoot 非根角色：IdIn 取该角色的菜单授权；授权为空直接返回空列表，绝不退化成不过滤 （BuildWhere 在 idIn 为空时会跳过 IN 条件） 根角色（admin/root）不受菜单过滤 排序字面量 'categorytype,sortorder'（历史列名，不要改名） by:Leftyer dt:2024-08-06 */
func (s *SysCategoryService) GetSysCategoryList(ctx context.Context, query kitrepository.SysCategoryQuery) kitutility.APIResult {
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
		return fail(`获取分类列表失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: kitmapper.MapperBatch[*kitrepository.SysCategory, kitrepository.SysCategoryDto](list)}
}

/** GetSysCategoryCount 只查总数 by:Leftyer dt:2024-08-06 */
func (s *SysCategoryService) GetSysCategoryCount(ctx context.Context, query kitrepository.SysCategoryQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysCategoryRepo(kitrepository.DBManager), query, `分类`)
}

/** GetSysCategoryPage 分页查询 by:Leftyer dt:2024-08-06 */
func (s *SysCategoryService) GetSysCategoryPage(ctx context.Context, query kitrepository.SysCategoryQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysCategoryRepo(kitrepository.DBManager), query, `分类`)
}

/** AddSysCategory 新增分类：校验父级存在 + 标识与类型组合唯一 by:Leftyer dt:2024-08-06 */
func (s *SysCategoryService) AddSysCategory(ctx context.Context, dto kitrepository.SysCategoryDto) kitutility.APIResult {
	defer InvalidatePermisDict()
	if err := requirePermis(ctx, `MenuInfoView`, actCodeAdd); err != nil {
		return fail(err.Error())
	}
	/** 全空格能过 =="" 判断，落库后菜单名是空白且标识也无法再匹配 by:Leftyer dt:2024-08-06 */
	dto.Title, dto.Icon, dto.Tag = strings.TrimSpace(dto.Title), strings.TrimSpace(dto.Icon), strings.TrimSpace(dto.Tag)
	if dto.Title == `` {
		return fail(`分类名称不能为空`)
	}
	if dto.Icon == `` {
		return fail(`分类图标不能为空`)
	}
	if dto.Tag == `` {
		return fail(`分类标识Tag不能为空`)
	}
	if dto.SortOrder < 0 {
		return fail(`排序号不能小于0`)
	}
	repo := kitrepository.SysCategoryRepo(kitrepository.DBManager)

	if dto.ParentId != `` {
		if _, err := repo.GetSingle(ctx, kitrepository.SysCategoryDto{Id: dto.ParentId}); err != nil {
			if errors.Is(err, kitrepository.ErrRecordNotFound) {
				return fail(`父级分类不存在`)
			}
			return fail(`查询父级分类失败：` + err.Error())
		}
	}

	tagQuery := kitrepository.SysCategoryDto{Tag: dto.Tag}
	if dto.CategoryType > 0 {
		tagQuery.CategoryType = dto.CategoryType
	}
	if list, err := repo.GetList(ctx, tagQuery); err != nil {
		return fail(`校验标识失败：` + err.Error())
	} else if len(list) > 0 {
		return fail(`标识Tag已存在，请更换后重试`)
	}

	cate := kitmapper.MapperSingle[kitrepository.SysCategoryDto, *kitrepository.SysCategory](dto)
	if err := repo.Add(ctx, cate); err != nil {
		return fail(`新增分类失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.SysCategory, kitrepository.SysCategoryDto](cate)}
}

/** EditSysCategory 编辑分类：防循环引用，改标识时排除自身重查唯一 by:Leftyer dt:2024-08-06 */
func (s *SysCategoryService) EditSysCategory(ctx context.Context, dto kitrepository.SysCategoryDto) kitutility.APIResult {
	defer InvalidatePermisDict()
	if err := requirePermis(ctx, `MenuInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.Id == `` {
		return fail(`分类ID不能为空`)
	}
	dto.Title, dto.Icon, dto.Tag = strings.TrimSpace(dto.Title), strings.TrimSpace(dto.Icon), strings.TrimSpace(dto.Tag)
	if dto.Title == `` {
		return fail(`分类名称不能为空`)
	}
	if dto.Icon == `` {
		return fail(`分类图标不能为空`)
	}
	if dto.Tag == `` {
		return fail(`分类标识Tag不能为空`)
	}
	if dto.SortOrder < 0 {
		return fail(`排序号不能小于0`)
	}
	repo := kitrepository.SysCategoryRepo(kitrepository.DBManager)

	oldCate, err := repo.GetSingle(ctx, kitrepository.SysCategoryDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该分类`)
		}
		return fail(`查询分类失败：` + err.Error())
	}

	if dto.CategoryType <= 0 {
		dto.CategoryType = oldCate.CategoryType
	}
	if dto.CategoryStatus <= 0 {
		dto.CategoryStatus = oldCate.CategoryStatus
	}

	if dto.ParentId != `` {
		if dto.ParentId == dto.Id {
			return fail(`父级分类不能选择自己`)
		}
		current, steps := dto.ParentId, 0
		for current != `` && steps < maxCategoryDepth {
			parent, err := repo.GetSingle(ctx, kitrepository.SysCategoryDto{Id: current})
			if err != nil {
				if errors.Is(err, kitrepository.ErrRecordNotFound) {
					return fail(`父级分类不存在`)
				}
				return fail(`查询父级分类失败：` + err.Error())
			}
			if parent.ParentId == dto.Id {
				return fail(`不能将父级设置为自己的子分类，避免循环引用`)
			}
			current, steps = parent.ParentId, steps+1
		}
		if current != `` {
			return fail(`父级分类层级异常，可能存在循环引用，请先修正数据`)
		}
	}

	if dto.Tag != oldCate.Tag || dto.CategoryType != oldCate.CategoryType {
		tagQuery := kitrepository.SysCategoryDto{Tag: dto.Tag}
		if dto.CategoryType > 0 {
			tagQuery.CategoryType = dto.CategoryType
		}
		if list, err := repo.GetList(ctx, tagQuery); err != nil {
			return fail(`校验标识失败：` + err.Error())
		} else {
			for _, e := range list {
				if e.Id != dto.Id {
					return fail(`标识Tag已存在，请更换后重试`)
				}
			}
		}
	}

	cate := kitmapper.MapperSingle[kitrepository.SysCategoryDto, *kitrepository.SysCategory](dto)
	if err := repo.Edit(ctx, cate); err != nil {
		return fail(`编辑分类失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.SysCategory, kitrepository.SysCategoryDto](cate)}
}

/** RemoveSysCategory 删除分类：先按 ParentId 探查子节点，删完清掉指向它的角色授权 by:Leftyer dt:2024-08-06 */
func (s *SysCategoryService) RemoveSysCategory(ctx context.Context, id string) kitutility.APIResult {
	defer InvalidatePermisDict()
	if err := requirePermis(ctx, `MenuInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	if id == `` {
		return fail(`分类ID不能为空`)
	}
	repo := kitrepository.SysCategoryRepo(kitrepository.DBManager)
	if list, err := repo.GetList(ctx, kitrepository.SysCategoryDto{ParentId: id}); err != nil {
		return fail(`检查子分类失败：` + err.Error())
	} else if len(list) > 0 {
		return fail(`该分类下存在子分类，无法删除`)
	}
	if err := repo.Remove(ctx, id); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该分类`)
		}
		return fail(`删除分类失败：` + err.Error())
	}
	if err := clearRolePermisByMenus(ctx, []string{id}); err != nil {
		return fail(`分类已删除，但清理角色授权失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgDeleteOK}
}

/** BatchRemoveSysCategory 批量删除：一次 IN 查子节点，删完整批清掉角色授权 by:Leftyer dt:2024-08-06 */
func (s *SysCategoryService) BatchRemoveSysCategory(ctx context.Context, ids []string) kitutility.APIResult {
	defer InvalidatePermisDict()
	if err := requirePermis(ctx, `MenuInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	if len(ids) == 0 {
		return fail(`分类ID列表不能为空`)
	}
	repo := kitrepository.SysCategoryRepo(kitrepository.DBManager)
	if list, err := repo.GetList(ctx, kitrepository.SysCategoryDto{ParentIdIn: ids}); err != nil {
		return fail(`检查子分类失败：` + err.Error())
	} else if len(list) > 0 {
		return fail(`分类 ` + list[0].ParentId + ` 下存在子分类，无法删除`)
	}
	if err := repo.BatchRemove(ctx, ids); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到符合条件的分类`)
		}
		if errors.Is(err, kitrepository.ErrEmptyList) {
			return fail(`ID列表为空`)
		}
		return fail(`批量删除分类失败：` + err.Error())
	}
	if err := clearRolePermisByMenus(ctx, ids); err != nil {
		return fail(`分类已删除，但清理角色授权失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgBatchDeleteOK}
}

/* morekit_service_sys_dict.go 系统字典 KV 服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* ========================== service_sys_dict.go : flat-KV (LIVE: LASTESTVERSION, PRODUCTNAME)
   ========================== by:Leftyer dt:2026-10-14 */

/* SysDictService : system dictionary KV service by:Leftyer dt:2026-10-14 */
type SysDictService struct{}

/* ManSysDictService : constructor by:Leftyer dt:2026-10-14 */
func ManSysDictService() *SysDictService { return &SysDictService{} }

/* GetSysDictSingle by:Leftyer dt:2026-10-14 */
func (s *SysDictService) GetSysDictSingle(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, "字典")
}

/* GetSysDictList : sortorder asc by:Leftyer dt:2026-10-14 */
func (s *SysDictService) GetSysDictList(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(
		ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, "字典", "sortorder", orderAsc,
	)
}

/* GetSysDictCount by:Leftyer dt:2026-10-14 */
func (s *SysDictService) GetSysDictCount(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, "字典")
}

/* GetSysDictPage by:Leftyer dt:2026-10-14 */
func (s *SysDictService) GetSysDictPage(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, "字典")
}

/*
 * AddSysDict:
 * uniqueness scope = (Dickey, DicType). Auto SortOrder = max+1.
 * NOTE: do NOT rename LASTESTVERSION spelling anywhere in code (bootstrap contract).
 * by:Leftyer dt:2026-10-14
 */
func (s *SysDictService) AddSysDict(ctx context.Context, dto kitrepository.SysDictDto) kitutility.APIResult {
	if dto.Dickey == "" {
		return fail("字典键Dickey不能为空")
	}
	if dto.DicVal == "" {
		return fail("字典值DicVal不能为空")
	}
	repo := kitrepository.SysDictRepo(kitrepository.DBManager)

	list, err := repo.GetList(
		ctx, kitrepository.SysDictDto{Dickey: dto.Dickey, DicType: dto.DicType},
	)
	if err != nil {
		return fail("校验list失败：" + err.Error())
	}
	if len(list) > 0 {
		return fail("同类型下字典键已存在，不能重复添加")
	}

	dto.SortOrder = 1
	if list, err := repo.GetList(ctx, kitrepository.SysDictDto{DicType: dto.DicType}); err == nil {
		for _, item := range list {
			dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
		}
	}

	dict := kitmapper.MapperSingle[kitrepository.SysDictDto, *kitrepository.SysDict](dto)
	if err := repo.Add(ctx, dict); err != nil {
		return fail("新增字典失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysDict, kitrepository.SysDictDto](dict),
	}
}

/* EditSysDict: zero-fill DicType/SortOrder from oldDict; re-dup only on dim change by:Leftyer dt:2026-10-14 */
func (s *SysDictService) EditSysDict(ctx context.Context, dto kitrepository.SysDictDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("字典ID不能为空")
	}
	if dto.Dickey == "" {
		return fail("字典键Dickey不能为空")
	}
	if dto.DicVal == "" {
		return fail("字典值DicVal不能为空")
	}
	repo := kitrepository.SysDictRepo(kitrepository.DBManager)

	oldDict, err := repo.GetSingle(ctx, kitrepository.SysDictDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该字典")
		}
		return fail("查询字典失败：" + err.Error())
	}

	if dto.DicType == 0 {
		dto.DicType = oldDict.DicType
	}
	if dto.SortOrder == 0 {
		dto.SortOrder = oldDict.SortOrder
	}

	if dto.Dickey != oldDict.Dickey || dto.DicType != oldDict.DicType {
		list, err := repo.GetList(
			ctx, kitrepository.SysDictDto{Dickey: dto.Dickey, DicType: dto.DicType},
		)
		if err != nil {
			return fail("校验list失败：" + err.Error())
		}
		if len(list) > 0 {
			return fail("同类型下字典键已存在，不能重复")
		}
	}

	dict := kitmapper.MapperSingle[kitrepository.SysDictDto, *kitrepository.SysDict](dto)
	if err := repo.Edit(ctx, dict); err != nil {
		return fail("编辑字典失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysDict, kitrepository.SysDictDto](dict),
	}
}

/* RemoveSysDict by:Leftyer dt:2026-10-14 */
func (s *SysDictService) RemoveSysDict(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), id, "字典")
}

/* BatchRemoveSysDict by:Leftyer dt:2026-10-14 */
func (s *SysDictService) BatchRemoveSysDict(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), ids, "字典")
}

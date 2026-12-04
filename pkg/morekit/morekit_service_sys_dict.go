/* morekit_service_sys_dict.go 系统字典 KV 服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* ========================== 系统字典 KV（在用键：LASTESTVERSION、PRODUCTNAME） ========================== by:Leftyer dt:2026-10-14 */

/* SysDictService 系统字典 KV 服务 by:Leftyer dt:2026-10-14 */
type SysDictService struct{}

/* ManSysDictService 构造函数 by:Leftyer dt:2026-10-14 */
func ManSysDictService() *SysDictService { return &SysDictService{} }

/* GetSysDictSingle 单条查询 by:Leftyer dt:2026-10-14 */
func (s *SysDictService) GetSysDictSingle(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, "字典")
}

/* GetSysDictList 按 sortorder 升序查询 by:Leftyer dt:2026-10-14 */
func (s *SysDictService) GetSysDictList(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(
		ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, "字典", "sortorder", orderAsc,
	)
}

/* GetSysDictCount 只查总数 by:Leftyer dt:2026-10-14 */
func (s *SysDictService) GetSysDictCount(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, "字典")
}

/* GetSysDictPage 分页查询 by:Leftyer dt:2026-10-14 */
func (s *SysDictService) GetSysDictPage(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, "字典")
}

/*
dictReservedKeys 启动流程依赖的字典键：版本检查读 LASTESTVERSION，系统信息读 PRODUCTNAME

	（LASTESTVERSION 少一个 T，线上库就是这条，改拼写等于让启动期读不到配置） by:Leftyer dt:2026-12-04
*/
var dictReservedKeys = map[string]bool{"LASTESTVERSION": true, "PRODUCTNAME": true}

/* isReservedDictKey 判定是否启动期保留键 */
func isReservedDictKey(dickey string) bool { return dictReservedKeys[dickey] }

/*
 * AddSysDict 新增字典项：
 * 唯一性范围是（字典键, 字典类型），排序号自动取同类型最大值加 1
 * 注意：代码里任何地方都不要改 LASTESTVERSION 的拼写，启动流程依赖它
 * by:Leftyer dt:2026-10-14
 */
func (s *SysDictService) AddSysDict(ctx context.Context, dto kitrepository.SysDictDto) kitutility.APIResult {
	/* 键带首尾空格会和启动期读取的字面量对不上，值全空格则等于把配置清空 */
	dto.Dickey = strings.TrimSpace(dto.Dickey)
	if dto.Dickey == "" {
		return fail("字典键Dickey不能为空")
	}
	if strings.TrimSpace(dto.DicVal) == "" {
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
	/* 排序号取同类型最大值 +1；查库出错不能静默按 1 处理，否则新项会插到列表最前 */
	siblings, err := repo.GetList(ctx, kitrepository.SysDictDto{DicType: dto.DicType})
	if err != nil {
		return fail("获取字典排序失败：" + err.Error())
	}
	for _, item := range siblings {
		dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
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

/* EditSysDict 编辑字典：类型与排序号零值回填旧值，键或类型变了才重查重 by:Leftyer dt:2026-10-14 */
func (s *SysDictService) EditSysDict(ctx context.Context, dto kitrepository.SysDictDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("字典ID不能为空")
	}
	dto.Dickey = strings.TrimSpace(dto.Dickey)
	if dto.Dickey == "" {
		return fail("字典键Dickey不能为空")
	}
	if strings.TrimSpace(dto.DicVal) == "" {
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

	/* 保留键一旦改名就绕开了启动期硬编码的字面量，之后还能被随手删掉 */
	if isReservedDictKey(oldDict.Dickey) && dto.Dickey != oldDict.Dickey {
		return fail("系统保留字典键不允许修改")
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

/* RemoveSysDict 软删除；启动期保留键禁止删除，否则版本检查与系统信息直接失效 by:Leftyer dt:2026-12-04 */
func (s *SysDictService) RemoveSysDict(ctx context.Context, id string) kitutility.APIResult {
	if id == "" {
		return fail("字典ID不能为空")
	}
	dict, err := kitrepository.SysDictRepo(kitrepository.DBManager).GetSingle(
		ctx, kitrepository.SysDictDto{Id: id},
	)
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该字典")
		}
		return fail("查询字典失败：" + err.Error())
	}
	if isReservedDictKey(dict.Dickey) {
		return fail("系统保留字典键「" + dict.Dickey + "」禁止删除")
	}
	return kitrepository.CrudRemove(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), id, "字典")
}

/* BatchRemoveSysDict 批量软删除：先剔掉启动期保留键，剩空列表直接拒 by:Leftyer dt:2026-12-04 */
func (s *SysDictService) BatchRemoveSysDict(ctx context.Context, ids []string) kitutility.APIResult {
	if len(ids) == 0 {
		return fail("字典ID列表不能为空")
	}
	repo := kitrepository.SysDictRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.SysDictDto{IdIn: ids})
	if err != nil {
		return fail("查询字典失败：" + err.Error())
	}
	keep := make([]string, 0, len(ids))
	for _, dict := range list {
		if isReservedDictKey(dict.Dickey) {
			continue
		}
		keep = append(keep, dict.Id)
	}
	if len(keep) == 0 {
		return fail("所选字典项均为系统保留键，禁止删除")
	}
	res := kitrepository.CrudBatchRemove(ctx, repo, keep, "字典")
	if res.Code == 1 && len(keep) != len(ids) {
		res.Message = "批量删除成功，系统保留字典键已跳过"
	}
	return res
}

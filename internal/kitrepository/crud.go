/* crud.go 通用CRUD引擎与登录上下文（自 pkg/morekit manager/service 层下沉，贴近
   IBaseRepository 复用） by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* CurrentUserInfo 当前登录操作人快照；通过原子指针读写，避免并发审计串号 by:Leftyer dt:2024-08-06 */
var currentUserInfo atomic.Pointer[SysUserQuery]

/* SetCurrentUserInfo: 原子替换登录上下文快照 by:Leftyer dt:2024-08-06 */
func SetCurrentUserInfo(u *SysUserQuery) { currentUserInfo.Store(u) }

/* GetCurrentUserInfo: 读取操作人快照（用于 SysLog 审计与 EnrichInfo） by:Leftyer dt:2024-08-06 */
func GetCurrentUserInfo() *SysUserQuery { return currentUserInfo.Load() }

/* CurrentOperatorID: 审计用操作人 ID；未登录时返回空串，调用方不必再判空指针 by:Leftyer dt:2024-08-06 */
func CurrentOperatorID() string {
	if u := currentUserInfo.Load(); u != nil {
		return u.Id
	}
	return ``
}

/* ========================== 泛型 CRUD 引擎 ========================== by:Leftyer dt:2024-08-06 */

/*
 * CrudGetSingle 单条查询：T 为实体、D 为 DTO、Q 为查询条件
 * post 钩子是 EnrichInfo/补齐字段的注入点，由 SysUserOrgRole 等调用方使用
 * by:Leftyer dt:2024-08-06
 */
func CrudGetSingle[T any, D any, Q any](
	ctx context.Context, repo IBaseRepository[T, D], query Q, name string, post ...func([]*D),
) kitutility.APIResult {
	dto := kitmapper.MapperSingle[Q, D](query)
	model, err := repo.GetSingle(ctx, dto)
	if err != nil {
		if errors.Is(err, ErrRecordNotFound) {
			return kitutility.Fail(`未查询到该` + name)
		}
		return kitutility.Fail(`查询` + name + `失败：` + err.Error())
	}
	result := kitmapper.MapperSingle[*T, *D](model)
	for _, fn := range post {
		fn([]*D{result})
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: result}
}

/*
 * CrudGetList 列表查询：sortField 为空时用仓储默认排序
 * 仅当 DTO 具备 SortField/SortType 两个字符串字段时，setSort 才反射写入
 * by:Leftyer dt:2024-08-06
 */
func CrudGetList[T any, D any, Q any](
	ctx context.Context, repo IBaseRepository[T, D], query Q, name, sortField, sortType string, post ...func([]*D),
) kitutility.APIResult {
	dto := kitmapper.MapperSingle[Q, D](query)
	if sortField != `` {
		setSort(&dto, sortField, sortType)
	}
	list, err := repo.GetList(ctx, dto)
	if err != nil {
		return kitutility.Fail(`获取` + name + `列表失败：` + err.Error())
	}
	result := kitmapper.MapperBatch[*T, *D](list)
	for _, fn := range post {
		fn(result)
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: result}
}

/* CrudGetCount 只查总数，不走补齐与 post 钩子 by:Leftyer dt:2024-08-06 */
func CrudGetCount[T any, D any, Q any](
	ctx context.Context, repo IBaseRepository[T, D], query Q, name string,
) kitutility.APIResult {
	dto := kitmapper.MapperSingle[Q, D](query)
	total, err := repo.GetCount(ctx, dto)
	if err != nil {
		return kitutility.Fail(`统计` + name + `数量失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: total}
}

/*
 * CrudGetPage 分页查询，返回 kitutility.PageResult[D]
 * post 钩子在转换之后、封装 APIResult 之前触发
 * by:Leftyer dt:2024-08-06
 */
func CrudGetPage[T any, D any, Q any](
	ctx context.Context, repo IBaseRepository[T, D], query Q, name string, post ...func([]*D),
) kitutility.APIResult {
	dto := kitmapper.MapperSingle[Q, D](query)
	pageRes, err := repo.GetPage(ctx, dto)
	if err != nil {
		return kitutility.Fail(`分页查询` + name + `失败：` + err.Error())
	}
	result := kitutility.PageResult[D]{List: kitmapper.MapperBatch[*T, *D](pageRes.List), Total: pageRes.Total}
	for _, fn := range post {
		fn(result.List)
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: result}
}

/* CrudRemove 软删除单条，记录不存在时返回友好提示 by:Leftyer dt:2024-08-06 */
func CrudRemove[T any, D any](ctx context.Context, repo IBaseRepository[T, D], id, name string) kitutility.APIResult {
	if id == `` {
		return kitutility.Fail(name + `ID不能为空`)
	}
	if err := repo.Remove(ctx, id); err != nil {
		if errors.Is(err, ErrRecordNotFound) {
			return kitutility.Fail(`未查询到该` + name)
		}
		return kitutility.Fail(`删除` + name + `失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: `删除成功`}
}

/* CrudBatchRemove 批量软删除，分别处理记录不存在与空列表两个哨兵错误 by:Leftyer dt:2024-08-06 */
func CrudBatchRemove[T any, D any](
	ctx context.Context, repo IBaseRepository[T, D], ids []string, name string,
) kitutility.APIResult {
	if len(ids) == 0 {
		return kitutility.Fail(name + `ID列表不能为空`)
	}
	if err := repo.BatchRemove(ctx, ids); err != nil {
		if errors.Is(err, ErrRecordNotFound) {
			return kitutility.Fail(`未查询到符合条件的` + name)
		}
		if errors.Is(err, ErrEmptyList) {
			return kitutility.Fail(`ID列表为空`)
		}
		return kitutility.Fail(`批量删除` + name + `失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: `批量删除成功`}
}

/*
 * setSort 反射写入 DTO 的排序字段，字段缺失或不可写时静默跳过
 * 依赖历史字段名 SortField/SortType，不要改名
 * by:Leftyer dt:2024-08-06
 */
func setSort(dto any, field, typ string) {
	rv := reflect.ValueOf(dto).Elem()
	if f := rv.FieldByName(`SortField`); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
		f.SetString(field)
	}
	if f := rv.FieldByName(`SortType`); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
		f.SetString(typ)
	}
}

/*
 * dedupNonEmpty 过滤空串并按首次出现顺序去重，供各 EnrichInfo 批量补齐前收集 id
 * 整页审计/审批列表常是同几个人，不去重会让占位符个数顶穿 sqlite 单语句参数上限
 * by:Leftyer dt:2024-08-06
 */
func dedupNonEmpty(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == `` {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

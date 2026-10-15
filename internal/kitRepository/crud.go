/* crud.go 通用CRUD引擎与登录上下文（自 pkg/morekit manager/service 层下沉，贴近 IBaseRepository 复用）
 * by:Leftyer
 * dt:2026-10-15
 */
package kitrepository

import (
	"context"
	"reflect"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* CurrentUserInfo 当前登录操作人快照。WARNING: 全局可变，多租户协程不安全 by:Leftyer dt:2026-10-14 */
var CurrentUserInfo *SysUserQuery

/* SetCurrentUserInfo: mutate global login context. WARNING: not goroutine-safe across tenants. by:Leftyer dt:2026-10-14 */
func SetCurrentUserInfo(u *SysUserQuery) { CurrentUserInfo = u }

/* GetCurrentUserInfo: read current operator snapshot (fed into SysLog audit trail + EnrichInfo) by:Leftyer dt:2026-10-14 */
func GetCurrentUserInfo() *SysUserQuery { return CurrentUserInfo }

/* ========================== Generic CRUD Engine ========================== by:Leftyer dt:2026-10-14 */

/*
 * CrudGetSingle: T=Entity, D=DTO, Q=Query.
 * post hooks are the EnrichInfo/hydrate injection point consumed by SysUserOrgRole etc.
 * by:Leftyer dt:2026-10-14
 */
func CrudGetSingle[T any, D any, Q any](ctx context.Context, repo IBaseRepository[T, D], query Q, name string, post ...func([]*D)) kitutility.APIResult {
	dto := kitmapper.MapperSingle[Q, D](query)
	model, err := repo.GetSingle(ctx, dto)
	if err != nil {
		if err == ErrRecordNotFound {
			return kitutility.Fail("未查询到该" + name)
		}
		return kitutility.Fail("查询" + name + "失败：" + err.Error())
	}
	result := kitmapper.MapperSingle[*T, *D](model)
	for _, fn := range post {
		fn([]*D{result})
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: result}
}

/*
 * CrudGetList: empty sortField => repo default ordering.
 * setSort reflect-writes only if DTO has SortField/SortType string fields.
 * by:Leftyer dt:2026-10-14
 */
func CrudGetList[T any, D any, Q any](ctx context.Context, repo IBaseRepository[T, D], query Q, name, sortField, sortType string, post ...func([]*D)) kitutility.APIResult {
	dto := kitmapper.MapperSingle[Q, D](query)
	if sortField != "" {
		setSort(&dto, sortField, sortType)
	}
	list, err := repo.GetList(ctx, dto)
	if err != nil {
		return kitutility.Fail("获取" + name + "列表失败：" + err.Error())
	}
	result := kitmapper.MapperBatch[*T, *D](list)
	for _, fn := range post {
		fn(result)
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: result}
}

/* CrudGetCount: total-only, no hydrate/post-hook path by:Leftyer dt:2026-10-14 */
func CrudGetCount[T any, D any, Q any](ctx context.Context, repo IBaseRepository[T, D], query Q, name string) kitutility.APIResult {
	dto := kitmapper.MapperSingle[Q, D](query)
	total, err := repo.GetCount(ctx, dto)
	if err != nil {
		return kitutility.Fail("统计" + name + "数量失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: total}
}

/*
 * CrudGetPage: wraps kitutility.PageResult[D]. post-hook fires AFTER mapper, BEFORE APIResult.
 * by:Leftyer dt:2026-10-14
 */
func CrudGetPage[T any, D any, Q any](ctx context.Context, repo IBaseRepository[T, D], query Q, name string, post ...func([]*D)) kitutility.APIResult {
	dto := kitmapper.MapperSingle[Q, D](query)
	pageRes, err := repo.GetPage(ctx, dto)
	if err != nil {
		return kitutility.Fail("分页查询" + name + "失败：" + err.Error())
	}
	result := kitutility.PageResult[D]{List: kitmapper.MapperBatch[*T, *D](pageRes.List), Total: pageRes.Total}
	for _, fn := range post {
		fn(result.List)
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: result}
}

/* CrudRemove: soft-delete single. ErrRecordNotFound -> friendly empty msg by:Leftyer dt:2026-10-14 */
func CrudRemove[T any, D any](ctx context.Context, repo IBaseRepository[T, D], id, name string) kitutility.APIResult {
	if id == "" {
		return kitutility.Fail(name + "ID不能为空")
	}
	if err := repo.Remove(ctx, id); err != nil {
		if err == ErrRecordNotFound {
			return kitutility.Fail("未查询到该" + name)
		}
		return kitutility.Fail("删除" + name + "失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "删除成功"}
}

/* CrudBatchRemove: handles both ErrRecordNotFound and ErrEmptyList sentinel branches by:Leftyer dt:2026-10-14 */
func CrudBatchRemove[T any, D any](ctx context.Context, repo IBaseRepository[T, D], ids []string, name string) kitutility.APIResult {
	if len(ids) == 0 {
		return kitutility.Fail(name + "ID列表不能为空")
	}
	if err := repo.BatchRemove(ctx, ids); err != nil {
		if err == ErrRecordNotFound {
			return kitutility.Fail("未查询到符合条件的" + name)
		}
		if err == ErrEmptyList {
			return kitutility.Fail("ID列表为空")
		}
		return kitutility.Fail("批量删除" + name + "失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "批量删除成功"}
}

/*
 * setSort: reflect-write onto DTO. Ignores missing/inaccessible fields silently.
 * NOTE: relies on legacy column names (SortField/SortType); do not rename.
 * by:Leftyer dt:2026-10-14
 */
func setSort(dto any, field, typ string) {
	rv := reflect.ValueOf(dto).Elem()
	if f := rv.FieldByName("SortField"); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
		f.SetString(field)
	}
	if f := rv.FieldByName("SortType"); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
		f.SetString(typ)
	}
}

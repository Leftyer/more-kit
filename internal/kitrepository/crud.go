/** crud.go 通用CRUD引擎与登录上下文（自 pkg/morekit manager/service 层下沉，贴近 IBaseRepository 复用） by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"

	"github.com/Leftyer/more-kit/internal/kitmapper"
	"github.com/Leftyer/more-kit/internal/kitutility"
)

/** 当前登录操作人快照；桌面端单进程单用户，API 端请用 ctx 级当前用户 by:Leftyer dt:2024-08-06 */
var currentUserInfo atomic.Pointer[SysUserQuery]

/** 请求级当前用户的上下文键，空结构体避免与其它包键冲突 by:Leftyer dt:2024-08-06 */
type ctxUserKey struct{}

/** 原子替换全局登录快照（桌面端登录/登出唯一写入点）；写入时把影子 Id 回填到基类 Id，保证仓储查询条件与身份判定读到同一个主键 by:Leftyer dt:2024-08-06 */
func SetCurrentUserInfo(u *SysUserQuery) {
	if u != nil && u.Id != `` && u.BaseEntity.Id == `` {
		u.BaseEntity.Id = u.Id
	}
	currentUserInfo.Store(u)
}

/** 读取全局登录快照；仅桌面端等价于当前用户，API 端请改用 CurrentUser(ctx) by:Leftyer dt:2024-08-06 */
func GetCurrentUserInfo() *SysUserQuery { return currentUserInfo.Load() }

/** 写入请求级当前用户，供 API 并发场景隔离身份 by:Leftyer dt:2024-08-06 */
func WithCurrentUser(ctx context.Context, u *SysUserQuery) context.Context {
	if ctx == nil || u == nil {
		return ctx
	}
	return context.WithValue(ctx, ctxUserKey{}, u)
}

/** 读取当前用户：ctx 优先，全局兜底；系统上下文只认 ctx，禁止继承进程级登录快照（匿名准入不得借到他人身份） by:Leftyer dt:2024-08-06 */
func CurrentUser(ctx context.Context) *SysUserQuery {
	if ctx != nil {
		if u, ok := ctx.Value(ctxUserKey{}).(*SysUserQuery); ok && u != nil {
			return u
		}
		if IsSystemContext(ctx) {
			return nil
		}
	}
	return currentUserInfo.Load()
}

/** 系统调用标记的上下文键，供建库、种子与单测等无登录态场景显式声明 by:Leftyer dt:2024-08-06 */
type ctxSystemKey struct{}

/** 标记 ctx 为系统调用：授权检查在此标记下放行无登录态，其余情况一律拒绝 by:Leftyer dt:2024-08-06 */
func SystemContext(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, ctxSystemKey{}, true)
}

/** 判定 ctx 是否为系统调用，nil 与未标记一律为 false by:Leftyer dt:2024-08-06 */
func IsSystemContext(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, _ := ctx.Value(ctxSystemKey{}).(bool)
	return v
}

/** 审计用操作人 ID；传 ctx 时优先取请求级用户，不传则取全局快照 by:Leftyer dt:2024-08-06 */
func CurrentOperatorID(ctx ...context.Context) string {
	if len(ctx) > 0 {
		if u := CurrentUser(ctx[0]); u != nil {
			return u.UserId()
		}
	}
	if u := currentUserInfo.Load(); u != nil {
		return u.UserId()
	}
	return ``
}

/** ========================== 泛型 CRUD 引擎 ========================== by:Leftyer dt:2026-12-23 */

/** 单条查询：T 为实体、D 为 DTO、Q 为查询条件 post 钩子是 EnrichInfo/补齐字段的注入点，由 SysUserOrgRole 等调用方使用 by:Leftyer dt:2024-08-06 */
func CrudGetSingle[T any, D any, Q any](ctx context.Context, repo IBaseRepository[T, D], query Q, name string, post ...func([]*D)) kitutility.APIResult {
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
	return kitutility.APIResult{Code: 1, Message: MsgQueryOK, Data: result}
}

/** 列表查询：sortField 为空时用仓储默认排序 仅当 DTO 具备 SortField/SortType 两个字符串字段时，setSort 才反射写入 by:Leftyer dt:2024-08-06 */
func CrudGetList[T any, D any, Q any](ctx context.Context, repo IBaseRepository[T, D], query Q, name, sortField, sortType string, post ...func([]*D)) kitutility.APIResult {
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
	return kitutility.APIResult{Code: 1, Message: MsgQueryOK, Data: result}
}

/** 只查总数，不走补齐与 post 钩子 by:Leftyer dt:2024-08-06 */
func CrudGetCount[T any, D any, Q any](ctx context.Context, repo IBaseRepository[T, D], query Q, name string) kitutility.APIResult {
	dto := kitmapper.MapperSingle[Q, D](query)
	total, err := repo.GetCount(ctx, dto)
	if err != nil {
		return kitutility.Fail(`统计` + name + `数量失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: MsgQueryOK, Data: total}
}

/** 分页查询，返回 kitutility.PageResult[D] post 钩子在转换之后、封装 APIResult 之前触发 by:Leftyer dt:2024-08-06 */
func CrudGetPage[T any, D any, Q any](ctx context.Context, repo IBaseRepository[T, D], query Q, name string, post ...func([]*D)) kitutility.APIResult {
	dto := kitmapper.MapperSingle[Q, D](query)
	pageRes, err := repo.GetPage(ctx, dto)
	if err != nil {
		return kitutility.Fail(`分页查询` + name + `失败：` + err.Error())
	}
	result := kitutility.PageResult[D]{List: kitmapper.MapperBatch[*T, *D](pageRes.List), Total: pageRes.Total}
	for _, fn := range post {
		fn(result.List)
	}
	return kitutility.APIResult{Code: 1, Message: MsgQueryOK, Data: result}
}

/** 软删除单条，记录不存在时返回友好提示 by:Leftyer dt:2024-08-06 */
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

/** 批量软删除，分别处理记录不存在与空列表两个哨兵错误 by:Leftyer dt:2024-08-06 */
func CrudBatchRemove[T any, D any](ctx context.Context, repo IBaseRepository[T, D], ids []string, name string) kitutility.APIResult {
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

/** 反射写入 DTO 的排序字段，字段缺失或不可写时静默跳过 依赖历史字段名 SortField/SortType，不要改名 by:Leftyer dt:2024-08-06 */
func setSort(dto any, field, typ string) {
	rv := reflect.ValueOf(dto).Elem()
	if f := rv.FieldByName(`SortField`); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
		f.SetString(field)
	}
	if f := rv.FieldByName(`SortType`); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
		f.SetString(typ)
	}
}

/** 列表操作人补齐的唯一实现（6 个 XxxEnrichInfo 均转发至此）：操作人先去重再批量查用户，整页 500 条同几个人时不会把占位符个数顶穿 sqlite 单语句参数上限；查询失败只记日志、不阻断列表返回 by:Leftyer dt:2026-12-23 */
func enrichOperator[T any](ctx context.Context, list []*T, operator func(*T) string, assign func(*T, SysUserDto), tag string) {
	if len(list) == 0 {
		return
	}
	raw := make([]string, 0, len(list))
	for _, v := range list {
		raw = append(raw, operator(v))
	}
	ids := kitutility.UniqueNonEmpty(raw, ``)
	if len(ids) == 0 {
		return
	}
	users, err := SysUserRepo(DBManager).GetList(ctx, SysUserDto{IdIn: ids})
	if err != nil {
		Logger(`[repository_%s][enrichOperator][ERROR] 批量查询用户失败: %v`, tag, err)
		return
	}
	m := make(map[string]SysUserDto, len(users))
	for _, u := range users {
		m[u.Id] = kitmapper.MapperSingle[*SysUser, SysUserDto](u)
	}
	for _, v := range list {
		if u, ok := m[operator(v)]; ok {
			assign(v, u)
		}
	}
}

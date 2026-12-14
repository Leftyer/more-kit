/** morekit_service_sys_user.go 账号域服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"uuid"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitencryption"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** SysUserService 账号域服务 by:Leftyer dt:2024-08-06 */
type SysUserService struct{}

/** ManSysUserService 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysUserService() *SysUserService {
	return &SysUserService{}
}

/** rootAccountType 超管账号类型，与 buildSysUserWhere 的 IgnoreRoot 过滤口径保持一致 by:Leftyer dt:2024-08-06 */
const rootAccountType = 1

/** isRootUser 判定保留账号 by:Leftyer dt:2024-08-06 */
func isRootUser(accountType int, id string) bool {
	return accountType == rootAccountType || kitrepository.IgnoreRootsUser(id)
}

/** fillProtectedUsers 指针切片回填保留标记（分页出参），前端据此收起删除入口 by:Leftyer dt:2024-08-06 */
func fillProtectedUsers(list []*kitrepository.SysUserDto) []*kitrepository.SysUserDto {
	for _, u := range list {
		if u != nil {
			u.Protected = isRootUser(u.AccountType, u.Id)
		}
	}
	return list
}

/** fillProtectedValues 值切片回填保留标记（列表出参），保持出参类型与改造前一致 by:Leftyer dt:2024-08-06 */
func fillProtectedValues(list []kitrepository.SysUserDto) []kitrepository.SysUserDto {
	for i := range list {
		list[i].Protected = isRootUser(list[i].AccountType, list[i].Id)
	}
	return list
}

/** toUserDto 单条出参：回填保留标记，出参类型与改造前一致 by:Leftyer dt:2024-08-06 */
func toUserDto(user *kitrepository.SysUser) kitrepository.SysUserDto {
	dto := kitmapper.MapperSingle[*kitrepository.SysUser, *kitrepository.SysUserDto](user)
	dto.Protected = isRootUser(dto.AccountType, dto.Id)
	return *dto
}

/** maskPhone 手机号脱敏：保留前三位与后四位，长度不足七位原样返回 by:Leftyer dt:2024-08-06 */
func maskPhone(phone string) string {
	if len(phone) <= 7 {
		return phone
	}
	return phone[:3] + `****` + phone[len(phone)-4:]
}

/** selfOnlyUser 无人员菜单查看权限时的降级视图：只回本人一条，手机号打码 by:Leftyer dt:2024-08-06 */
func selfOnlyUser(ctx context.Context) (kitrepository.SysUserDto, error) {
	u := kitrepository.CurrentUser(ctx)
	if u == nil || u.UserId() == `` {
		return kitrepository.SysUserDto{}, errors.New(`未登录或会话已失效，请重新登录`)
	}
	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: u.UserId()})
	if err != nil {
		return kitrepository.SysUserDto{}, err
	}
	kitrepository.CleanSysUserPwd(user)
	dto := toUserDto(user)
	dto.Phone = maskPhone(dto.Phone)
	return dto, nil
}

/** allowFullUserRead 人员域读权限：具备 UserInfoView|VIEW 才允许读全量，其余一律降级为本人视图 by:Leftyer dt:2024-08-06 */
func allowFullUserRead(ctx context.Context) bool { return hasPermis(ctx, `UserInfoView`, actCodeView) }

/** denyOtherUser 降级态禁止按他人主键或账号名取单条：直接拒绝而非静默替换成本人，避免前端张冠李戴 by:Leftyer dt:2024-08-06 */
func denyOtherUser(ctx context.Context, query kitrepository.SysUserQuery) error {
	u := kitrepository.CurrentUser(ctx)
	if u == nil || u.UserId() == `` {
		return errors.New(`未登录或会话已失效，请重新登录`)
	}
	if id := query.UserId(); id != `` && id != u.UserId() || query.AccountNo != `` && query.AccountNo != u.AccountNo {
		return errors.New(`无权限查看他人账号信息`)
	}
	return nil
}

/** GetSysUserSingle 单条查询：按需忽略根账号过滤，返回前清除口令字段；无读权限只回本人，且拒绝点名查他人 by:Leftyer dt:2024-08-06 */
func (s *SysUserService) GetSysUserSingle(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	if !allowFullUserRead(ctx) {
		if err := denyOtherUser(ctx, query); err != nil {
			return fail(err.Error())
		}
		dto, err := selfOnlyUser(ctx)
		if err != nil {
			return fail(err.Error())
		}
		return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: dto}
	}
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	dto.IgnoreRoot = true
	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该用户`)
		}
		return fail(`查询用户失败：` + err.Error())
	}
	kitrepository.CleanSysUserPwd(user)
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: toUserDto(user)}
}

/** GetSysUserList 列表查询；无读权限只回本人 by:Leftyer dt:2024-08-06 */
func (s *SysUserService) GetSysUserList(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	if !allowFullUserRead(ctx) {
		dto, err := selfOnlyUser(ctx)
		if err != nil {
			return fail(err.Error())
		}
		return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: []kitrepository.SysUserDto{dto}}
	}
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	dto.IgnoreRoot = true
	list, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail(`获取用户列表失败：` + err.Error())
	}
	for _, user := range list {
		kitrepository.CleanSysUserPwd(user)
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: fillProtectedValues(kitmapper.MapperBatch[*kitrepository.SysUser, kitrepository.SysUserDto](list))}
}

/** GetSysUserCount 只查总数；无读权限降级为 1（仅本人） by:Leftyer dt:2024-08-06 */
func (s *SysUserService) GetSysUserCount(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	if !allowFullUserRead(ctx) {
		if _, err := selfOnlyUser(ctx); err != nil {
			return fail(err.Error())
		}
		return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: 1}
	}
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	dto.IgnoreRoot = true
	total, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetCount(ctx, dto)
	if err != nil {
		return fail(`统计用户数量失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: total}
}

/** GetSysUserPage 分页查询；无读权限降级为单页单条（仅本人，手机号打码） by:Leftyer dt:2024-08-06 */
func (s *SysUserService) GetSysUserPage(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	if !allowFullUserRead(ctx) {
		dto, err := selfOnlyUser(ctx)
		if err != nil {
			return fail(err.Error())
		}
		return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: kitutility.PageResult[kitrepository.SysUserDto]{List: []*kitrepository.SysUserDto{&dto}, Total: 1}}
	}
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	dto.IgnoreRoot = true
	pageRes, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetPage(ctx, dto)
	if err != nil {
		return fail(`分页查询用户失败：` + err.Error())
	}
	for _, user := range pageRes.List {
		kitrepository.CleanSysUserPwd(user)
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: kitutility.PageResult[kitrepository.SysUserDto]{List: fillProtectedUsers(kitmapper.MapperBatch[*kitrepository.SysUser, *kitrepository.SysUserDto](pageRes.List)), Total: pageRes.Total}}
}

/** AddSysUser 新增账号：落库前先做 Bcrypt 哈希；系统上下文调用留痕，供审计追溯免登录写入 by:Leftyer dt:2024-08-06 */
func (s *SysUserService) AddSysUser(ctx context.Context, dto kitrepository.SysUserDto) kitutility.APIResult {
	if kitrepository.IsSystemContext(ctx) {
		Logger(`[sysctx] AddSysUser 以系统上下文执行，跳过登录态授权校验`)
	}
	if err := requirePermis(ctx, `UserInfoView`, actCodeAdd); err != nil {
		return fail(err.Error())
	}
	dto.AccountNo, dto.Phone = strings.TrimSpace(dto.AccountNo), strings.TrimSpace(dto.Phone)
	if dto.AccountNo == `` {
		return fail(`账号不能为空`)
	}
	if dto.Phone == `` {
		return fail(`手机号不能为空`)
	}
	if dto.AccountPwd == `` {
		return fail(`密码不能为空`)
	}

	user := kitmapper.MapperSingle[kitrepository.SysUserDto, *kitrepository.SysUser](dto)
	hashPwd, err := kitencryption.BcryptHash(user.AccountPwd)
	if err != nil {
		return fail(`密码加密失败：` + err.Error())
	}
	user.AccountPwd = hashPwd

	repo := kitrepository.SysUserRepo(kitrepository.DBManager)
	if list, err := repo.GetList(ctx, kitrepository.SysUserDto{AccountNo: user.AccountNo}); err != nil {
		return fail(`校验账号失败：` + err.Error())
	} else if len(list) > 0 {
		return fail(`账号已存在，请更换后重试`)
	}
	if err := repo.Add(ctx, user); err != nil {
		return fail(`新增用户失败：` + err.Error())
	}
	kitrepository.CleanSysUserPwd(user)
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserDto](user)}
}

/** EditSysUser 编辑账号：按字段合并，口令留空则保留原哈希 isActive 有 0/1 业务语义（0=禁用），不能按非零判断，仍以请求值为准；其余字段只在非空/非零时覆盖 by:Leftyer dt:2024-08-06 */
func (s *SysUserService) EditSysUser(ctx context.Context, dto kitrepository.SysUserDto) kitutility.APIResult {
	if err := requirePermis(ctx, `UserInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.Id == `` {
		return fail(`用户ID不能为空`)
	}
	dto.AccountNo = strings.TrimSpace(dto.AccountNo)
	if dto.AccountNo == `` {
		return fail(`账号不能为空`)
	}

	repo := kitrepository.SysUserRepo(kitrepository.DBManager)
	sameName, err := repo.GetList(ctx, kitrepository.SysUserDto{AccountNo: dto.AccountNo})
	if err != nil {
		return fail(`校验账号失败：` + err.Error())
	}
	for _, u := range sameName {
		if u.Id != dto.Id {
			return fail(`账号已存在，请更换后重试`)
		}
	}
	updateUser, err := repo.GetSingle(ctx, kitrepository.SysUserDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该用户`)
		}
		return fail(`查询用户失败：` + err.Error())
	}

	if isRootUser(updateUser.AccountType, updateUser.Id) && dto.AccountType != 0 && dto.AccountType != updateUser.AccountType {
		return fail(`系统保留账号的账号类型不允许修改`)
	}

	updateUser.AccountNo = dto.AccountNo
	if dto.Phone != `` {
		updateUser.Phone = strings.TrimSpace(dto.Phone)
	}
	if dto.Avatar != `` {
		updateUser.Avatar = dto.Avatar
	}
	if dto.WkNo != `` {
		updateUser.WkNo = dto.WkNo
	}
	if dto.Remark != `` {
		updateUser.Remark = dto.Remark
	}
	if dto.AccountType != 0 {
		updateUser.AccountType = dto.AccountType
	}
	updateUser.IsActive = dto.IsActive

	if dto.AccountPwd != `` {
		hashPwd, err := kitencryption.BcryptHash(dto.AccountPwd)
		if err != nil {
			return fail(`密码加密失败：` + err.Error())
		}
		updateUser.AccountPwd = hashPwd
	}

	if err := repo.Edit(ctx, updateUser); err != nil {
		return fail(`编辑用户失败：` + err.Error())
	}
	kitrepository.CleanSysUserPwd(updateUser)
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserDto](updateUser)}
}

/** RemoveSysUser 删除账号：先按表内 accounttype 拦保留账号，再软删除 by:Leftyer dt:2024-08-06 */
func (s *SysUserService) RemoveSysUser(ctx context.Context, id string) kitutility.APIResult {
	if err := requirePermis(ctx, `UserInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	if id == `` {
		return fail(`用户ID不能为空`)
	}
	repo := kitrepository.SysUserRepo(kitrepository.DBManager)
	user, err := repo.GetSingle(ctx, kitrepository.SysUserDto{Id: id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该用户`)
		}
		return fail(`查询用户失败：` + err.Error())
	}
	if isRootUser(user.AccountType, id) {
		return fail(`该用户为系统保留用户，禁止删除`)
	}
	if err := repo.Remove(ctx, id); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该用户`)
		}
		return fail(`删除用户失败：` + err.Error())
	}
	if err := clearUserBindsByUsers(ctx, []string{id}); err != nil {
		return fail(`用户已删除，但清理组织角色绑定失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgDeleteOK}
}

/** BatchRemoveSysUser 批量删除：先按 accounttype 剔除保留账号，剩空列表直接拒绝 by:Leftyer dt:2024-08-06 */
func (s *SysUserService) BatchRemoveSysUser(ctx context.Context, ids []string) kitutility.APIResult {
	if err := requirePermis(ctx, `UserInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	if len(ids) == 0 {
		return fail(`用户ID列表不能为空`)
	}
	repo := kitrepository.SysUserRepo(kitrepository.DBManager)
	users, err := repo.GetList(ctx, kitrepository.SysUserDto{IdIn: ids})
	if err != nil {
		return fail(`查询用户失败：` + err.Error())
	}
	rootSet := make(map[string]struct{}, len(users))
	for _, u := range users {
		if isRootUser(u.AccountType, u.Id) {
			rootSet[u.Id] = struct{}{}
		}
	}
	found := make(map[string]struct{}, len(users))
	for _, u := range users {
		found[u.Id] = struct{}{}
	}
	filtered := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, isRoot := rootSet[id]; !isRoot {
			filtered = append(filtered, id)
		}
	}
	if len(filtered) == 0 {
		return fail(`所选用户均为系统保留用户，禁止删除`)
	}
	missing := 0
	for _, id := range filtered {
		if _, ok := found[id]; !ok {
			missing++
		}
	}
	if missing > 0 {
		return fail(`有 ` + strconv.Itoa(missing) + ` 个用户不存在或已删除，请刷新列表后重试`)
	}
	if err := repo.BatchRemove(ctx, filtered); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到符合条件的用户`)
		}
		if errors.Is(err, kitrepository.ErrEmptyList) {
			return fail(`ID列表为空`)
		}
		return fail(`批量删除用户失败：` + err.Error())
	}
	if err := clearUserBindsByUsers(ctx, filtered); err != nil {
		return fail(`用户已删除，但清理组织角色绑定失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgBatchDeleteOK}
}

/** clearUserBindsByUsers 按 userid IN 一次清掉 sys_user_org_role，避免删用户后绑定仍指向它 by:Leftyer dt:2024-08-06 */
func clearUserBindsByUsers(ctx context.Context, userIds []string) error {
	if len(userIds) == 0 {
		return nil
	}
	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.SysUserOrgRoleDto{UserIdIn: userIds})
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

/** morekit_service_sys_user_org_role.go 用户-组织-角色绑定服务门面 by:Leftyer dt:2024-08-06 */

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

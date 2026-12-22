/** morekit_service_sys_user.go 账号域服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/Leftyer/more-kit/internal/kitauthz"
	"github.com/Leftyer/more-kit/internal/kitencryption"
	"github.com/Leftyer/more-kit/internal/kitmapper"
	"github.com/Leftyer/more-kit/internal/kitrepository"
	"github.com/Leftyer/more-kit/internal/kitutility"
)

/** 账号域服务 by:Leftyer dt:2024-08-06 */
type SysUserService struct{}

/** 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysUserService() *SysUserService {
	return &SysUserService{}
}

/** 超管账号类型真源在 internal/kitauthz.RootAccountType，门面保留常量名供既有调用 by:Leftyer dt:2026-12-22 */
const rootAccountType = kitauthz.RootAccountType

/** 判定保留账号，转发 kitauthz.IsRootUser by:Leftyer dt:2026-12-22 */
func isRootUser(accountType int, id string) bool { return kitauthz.IsRootUser(accountType, id) }

/** 指针切片回填保留标记（分页出参），前端据此收起删除入口 by:Leftyer dt:2024-08-06 */
func fillProtectedUsers(list []*kitrepository.SysUserDto) []*kitrepository.SysUserDto {
	for _, u := range list {
		if u != nil {
			u.Protected = isRootUser(u.AccountType, u.Id)
		}
	}
	return list
}

/** 值切片回填保留标记（列表出参），保持出参类型与改造前一致 by:Leftyer dt:2024-08-06 */
func fillProtectedValues(list []kitrepository.SysUserDto) []kitrepository.SysUserDto {
	for i := range list {
		list[i].Protected = isRootUser(list[i].AccountType, list[i].Id)
	}
	return list
}

/** 单条出参：回填保留标记，出参类型与改造前一致 by:Leftyer dt:2024-08-06 */
func toUserDto(user *kitrepository.SysUser) kitrepository.SysUserDto {
	dto := kitmapper.MapperSingle[*kitrepository.SysUser, *kitrepository.SysUserDto](user)
	dto.Protected = isRootUser(dto.AccountType, dto.Id)
	return *dto
}

/** 手机号脱敏：保留前三位与后四位，长度不足七位原样返回 by:Leftyer dt:2024-08-06 */
func maskPhone(phone string) string {
	if len(phone) <= 7 {
		return phone
	}
	return phone[:3] + `****` + phone[len(phone)-4:]
}

/** 无人员菜单查看权限时的降级视图：只回本人一条，手机号打码 by:Leftyer dt:2024-08-06 */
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

/** 人员全量读的独立动作位：与菜单 VIEW 解耦，回填菜单不再等同可读全量 by:Leftyer dt:2026-12-20 */
const actCodeReadAll = `READALL`

/** 口令强度下限：8 字节、同时含字母与数字；只做底线约束，策略仍由宿主在此基础上加严 by:Leftyer dt:2026-12-20 */
func validateAccountPwd(pwd string) error {
	if pwd == `` {
		return errors.New(`密码不能为空`)
	}
	if len([]rune(pwd)) < 8 {
		return errors.New(`密码长度不能少于 8 位`)
	}
	var hasLetter, hasDigit bool
	for _, r := range pwd {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
			hasLetter = true
		case r >= '0' && r <= '9':
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return errors.New(`密码必须同时包含字母和数字`)
	}
	return nil
}

/** 人员域读权限：需 UserInfoView|READALL 才允许读全量，菜单 VIEW 不再等同于可读全量 by:Leftyer dt:2026-12-20 */
func allowFullUserRead(ctx context.Context) bool {
	return hasPermis(ctx, `UserInfoView`, actCodeReadAll)
}

/** 降级态禁止按他人主键或账号名取单条：直接拒绝而非静默替换成本人，避免前端张冠李戴 by:Leftyer dt:2024-08-06 */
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

/** 单条查询：按需忽略根账号过滤，返回前清除口令字段；无读权限只回本人，且拒绝点名查他人 by:Leftyer dt:2024-08-06 */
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

/** 列表查询；无读权限只回本人 by:Leftyer dt:2024-08-06 */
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

/** 只查总数；无读权限降级为 1（仅本人） by:Leftyer dt:2024-08-06 */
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

/** 分页查询；无读权限降级为单页单条（仅本人，手机号打码） by:Leftyer dt:2024-08-06 */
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

/** 新增账号：落库前先做 Bcrypt 哈希；系统上下文调用留痕，供审计追溯免登录写入 by:Leftyer dt:2024-08-06 */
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
	if err := validateAccountPwd(dto.AccountPwd); err != nil {
		return fail(err.Error())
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

/** 编辑账号：按字段合并，口令留空则保留原哈希 isActive 有 0/1 业务语义（0=禁用），不能按非零判断，仍以请求值为准；其余字段只在非空/非零时覆盖 by:Leftyer dt:2024-08-06 */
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
		if err := validateAccountPwd(dto.AccountPwd); err != nil {
			return fail(err.Error())
		}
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

/** 删除账号：先按表内 accounttype 拦保留账号，再软删除 by:Leftyer dt:2024-08-06 */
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

/** 批量删除：先按 accounttype 剔除保留账号，剩空列表直接拒绝 by:Leftyer dt:2024-08-06 */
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

/** 按 userid IN 一次清掉 sys_user_org_role，避免删用户后绑定仍指向它 by:Leftyer dt:2024-08-06 */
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

/* morekit_service_sys_user.go 账号域服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitencryption"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* ========================== service_sys_user.go : account domain ========================== by:Leftyer
   dt:2026-10-14 */

/* SysUserService by:Leftyer dt:2026-10-14 */
type SysUserService struct{}

/* ManSysUserService : constructor by:Leftyer dt:2026-10-14 */
func ManSysUserService() *SysUserService {
	return &SysUserService{}
}

/* GetSysUserSingle : IgnoreRoot + CleanSysUserPwd by:Leftyer dt:2026-10-14 */
func (s *SysUserService) GetSysUserSingle(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	dto.IgnoreRoot = true
	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该用户")
		}
		return fail("查询用户失败：" + err.Error())
	}
	kitrepository.CleanSysUserPwd(user)
	return kitutility.APIResult{
		Code: 1, Message: msgQueryOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserDto](user),
	}
}

/* GetSysUserList by:Leftyer dt:2026-10-14 */
func (s *SysUserService) GetSysUserList(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	dto.IgnoreRoot = true
	list, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail("获取用户列表失败：" + err.Error())
	}
	for _, user := range list {
		kitrepository.CleanSysUserPwd(user)
	}
	return kitutility.APIResult{
		Code: 1, Message: msgQueryOK,
		Data: kitmapper.MapperBatch[*kitrepository.SysUser, kitrepository.SysUserDto](list),
	}
}

/* GetSysUserCount by:Leftyer dt:2026-10-14 */
func (s *SysUserService) GetSysUserCount(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	dto.IgnoreRoot = true
	total, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetCount(ctx, dto)
	if err != nil {
		return fail("统计用户数量失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: total}
}

/* GetSysUserPage by:Leftyer dt:2026-10-14 */
func (s *SysUserService) GetSysUserPage(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	dto.IgnoreRoot = true
	pageRes, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetPage(ctx, dto)
	if err != nil {
		return fail("分页查询用户失败：" + err.Error())
	}
	for _, user := range pageRes.List {
		kitrepository.CleanSysUserPwd(user)
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: kitutility.PageResult[kitrepository.SysUserDto]{
		List:  kitmapper.MapperBatch[*kitrepository.SysUser, *kitrepository.SysUserDto](pageRes.List),
		Total: pageRes.Total,
	}}
}

/* AddSysUser : bcrypt before persist by:Leftyer dt:2026-10-14 */
func (s *SysUserService) AddSysUser(ctx context.Context, dto kitrepository.SysUserDto) kitutility.APIResult {
	if dto.AccountNo == "" {
		return fail("账号不能为空")
	}
	if dto.Phone == "" {
		return fail("手机号不能为空")
	}
	if dto.AccountPwd == "" {
		return fail("密码不能为空")
	}

	user := kitmapper.MapperSingle[kitrepository.SysUserDto, *kitrepository.SysUser](dto)
	hashPwd, err := kitencryption.BcryptHash(user.AccountPwd)
	if err != nil {
		return fail("密码加密失败：" + err.Error())
	}
	user.AccountPwd = hashPwd

	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Add(ctx, user); err != nil {
		return fail("新增用户失败：" + err.Error())
	}
	kitrepository.CleanSysUserPwd(user)
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserDto](user),
	}
}

/* EditSysUser : empty pwd keeps old hash by:Leftyer dt:2026-10-14 */
func (s *SysUserService) EditSysUser(ctx context.Context, dto kitrepository.SysUserDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("用户ID不能为空")
	}
	if dto.AccountNo == "" {
		return fail("账号不能为空")
	}

	oldUser, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该用户")
		}
		return fail("查询用户失败：" + err.Error())
	}

	updateUser := kitmapper.MapperSingle[kitrepository.SysUserDto, *kitrepository.SysUser](dto)
	if dto.AccountPwd != "" {
		hashPwd, err := kitencryption.BcryptHash(dto.AccountPwd)
		if err != nil {
			return fail("密码加密失败：" + err.Error())
		}
		updateUser.AccountPwd = hashPwd
	} else {
		updateUser.AccountPwd = oldUser.AccountPwd
	}

	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Edit(ctx, updateUser); err != nil {
		return fail("编辑用户失败：" + err.Error())
	}
	kitrepository.CleanSysUserPwd(updateUser)
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserDto](updateUser),
	}
}

/* RemoveSysUser : reserved-user guard by:Leftyer dt:2026-10-14 */
func (s *SysUserService) RemoveSysUser(ctx context.Context, id string) kitutility.APIResult {
	if id == "" {
		return fail("用户ID不能为空")
	}
	if kitrepository.IgnoreRootsUser(id) {
		return fail("该用户为系统保留用户，禁止删除")
	}
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Remove(ctx, id); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该用户")
		}
		return fail("删除用户失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgDeleteOK}
}

/* BatchRemoveSysUser by:Leftyer dt:2026-10-14 */
func (s *SysUserService) BatchRemoveSysUser(ctx context.Context, ids []string) kitutility.APIResult {
	if len(ids) == 0 {
		return fail("用户ID列表不能为空")
	}
	filtered := ids[:0]
	for _, id := range ids {
		if !kitrepository.IgnoreRootsUser(id) {
			filtered = append(filtered, id)
		}
	}
	if len(filtered) == 0 {
		return fail("所选用户均为系统保留用户，禁止删除")
	}
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).BatchRemove(ctx, filtered); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到符合条件的用户")
		}
		if errors.Is(err, kitrepository.ErrEmptyList) {
			return fail("ID列表为空")
		}
		return fail("批量删除用户失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgBatchDeleteOK}
}

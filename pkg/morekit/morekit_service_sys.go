/* morekit_service_sys.go IAM 操作员生命周期服务门面（登录/改密/头像/组织信息）
   by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"gitee.com/Leftyer/more-kit/internal/kitencryption"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* service_sys.go : IAM operator lifecycle (login/pwd/avatar/hydrate). Runtime auth root. by:Leftyer dt:2026-10-14 */

/* SysService : IAM domain service wrapper by:Leftyer dt:2026-10-14 */
type SysService struct{}

/* ManSysService : constructor (called by ManSysLogService chain + Log hot-path) by:Leftyer dt:2026-10-14 */
func ManSysService() *SysService { return &SysService{} }

/*
 * LoginAsync:
 * 1) account resolution over sqlite DBManager (AccountNo/Phone/WkNo triad)
 * 2) BcryptVerify, IsActive sentinel, CleanSysUserPwd (pwd-sanitization)
 * 3) hydrate Roles/Orgs via getUserRelevantInfo + getOrgListByUserId
 * 4) MUTATE kitrepository.CurrentUserInfo (this IS the login-context writer)
 * 5) audit trail via LogInfo
 * NOTE: LastLoginTime is in-memory only; DB column is dead (see v1.1 backlog)
 * by:Leftyer dt:2026-10-14
 */
func (s *SysService) LoginAsync(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	if query.AccountNo == "" && query.Phone == "" && query.WkNo == "" {
		return fail("账号不能为空")
	}
	if query.AccountPwd == "" {
		return fail("密码不能为空")
	}

	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("账号或密码错误")
		}
		return fail("登录失败：" + err.Error())
	}
	if !kitencryption.BcryptVerify(query.AccountPwd, user.AccountPwd) {
		return fail("账号或密码错误")
	}
	if user.IsActive != 1 {
		return fail("账号已被禁用")
	}

	kitrepository.CleanSysUserPwd(user)
	result := kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserQuery](user)
	now := time.Now().Format("2006-01-02 15:04:05")
	result.LastLoginTime = now
	result.Roles, result.Orgs, result.RoleNames, result.OrgNames = getUserRelevantInfo(ctx, user.Id)
	result.OrgList = getOrgListByUserId(ctx, result.Id)
	kitrepository.SetCurrentUserInfo(&result)

	LogInfo(ctx, fmt.Sprintf("⌈%s⌋登录成功-%s", result.AccountNo, result.LastLoginTime), 1, "登录日志")
	return kitutility.APIResult{Code: 1, Message: "登录成功", Data: result}
}

/* UpPwd : oldPwd verify -> BcryptHash -> Edit. Audit logged. by:Leftyer dt:2026-10-14 */
func (s *SysService) UpPwd(ctx context.Context, userId, oldPwd, newPwd string) kitutility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	if oldPwd == "" {
		return fail("原密码不能为空")
	}
	if newPwd == "" {
		return fail("新密码不能为空")
	}

	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: userId})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("用户不存在")
		}
		return fail("查询用户失败：" + err.Error())
	}
	if !kitencryption.BcryptVerify(oldPwd, user.AccountPwd) {
		return fail("原密码错误")
	}
	hash, err := kitencryption.BcryptHash(newPwd)
	if err != nil {
		return fail("密码加密失败：" + err.Error())
	}
	user.AccountPwd = hash
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Edit(ctx, user); err != nil {
		return fail("修改密码失败：" + err.Error())
	}

	LogInfo(ctx, fmt.Sprintf("⌈%s⌋修改密码成功", user.AccountNo), 2, "操作日志")
	return kitutility.APIResult{Code: 1, Message: "密码修改成功"}
}

/* UpAvatar : writes to CachePath/Avatar, updates user.Avatar DB field. by:Leftyer dt:2026-10-14 */
func (s *SysService) UpAvatar(ctx context.Context, userId string, fileData []byte, ext string) kitutility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	if len(fileData) == 0 {
		return fail("文件内容不能为空")
	}

	dir := filepath.Join(CachePath, "Avatar")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fail("创建目录失败：" + err.Error())
	}
	ext = strings.ToLower(ext)
	if ext != "" && ext[0] != '.' {
		ext = "." + ext
	}
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
	default:
		return fail("不支持的头像格式")
	}
	filename := userId + ext
	path := filepath.Join(dir, filename)

	if err := os.WriteFile(path, fileData, 0o644); err != nil {
		return fail("保存头像失败：" + err.Error())
	}

	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: userId})
	if err != nil {
		return fail("查询用户失败：" + err.Error())
	}
	user.Avatar = "/Avatar/" + filename
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Edit(ctx, user); err != nil {
		return fail("更新头像失败：" + err.Error())
	}

	LogInfo(ctx, fmt.Sprintf("⌈%s⌋修改头像成功", user.AccountNo), 2, "操作日志")
	return kitutility.APIResult{Code: 1, Message: "头像修改成功", Data: user.Avatar}
}

/* avatarMimes 头像扩展名到 MIME 的固定映射，避免每次请求重建 map by:Leftyer dt:2026-12-03 */
var avatarMimes = map[string]string{
	".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".gif": "image/gif", ".webp": "image/webp",
}

/* GetAvatar : accept both '/Avatar/x.png' and 'x.png'; strip dir to block traversal. by:Leftyer dt:2026-10-14 */
func (s *SysService) GetAvatar(ctx context.Context, filename string) kitutility.APIResult {
	if filename == "" || strings.Contains(filename, "..") {
		return fail("非法文件名")
	}
	name := filepath.Base(strings.TrimPrefix(filename, "/Avatar/"))
	if name == "" || name == "." {
		return fail("非法文件名")
	}
	data, err := os.ReadFile(filepath.Join(CachePath, "Avatar", name))
	if err != nil {
		Logger("[GetAvatar] 读取头像失败: %v", err)
		return fail("读取头像失败")
	}
	ext := strings.ToLower(filepath.Ext(name))
	mime := avatarMimes[ext]
	if mime == "" {
		mime = "application/octet-stream"
	}
	return kitutility.APIResult{
		Code: 1, Data: fmt.Sprintf("data:%s;base64,%s", mime, base64.StdEncoding.EncodeToString(data)),
	}
}

/* GetUserOrgList : public wrapper around private getOrgListByUserId by:Leftyer dt:2026-10-14 */
func (s *SysService) GetUserOrgList(ctx context.Context, userId string) kitutility.APIResult {
	result := getOrgListByUserId(ctx, userId)
	if len(result) == 0 {
		return fail("暂无数据")
	}
	return kitutility.APIResult{Code: 1, Message: "用户组织获取成功", Data: result}
}

/*
 * getOrgListByUserId (unexported):
 * UORRepo -> MapperBatch -> SysUserOrgRoleEnrichInfo (2nd real EnrichInfo impl)
 * de-dupe via orgMap[id]. Feeds SyncCurrentUserInfo.OrgList.
 * by:Leftyer dt:2026-10-14
 */
func getOrgListByUserId(ctx context.Context, userId string) []kitrepository.SysOrgDto {
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysUserOrgRoleDto{UserId: userId},
	)
	if err != nil || len(list) == 0 {
		return nil
	}
	dtoList := kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, *kitrepository.SysUserOrgRoleDto](list)
	kitrepository.SysUserOrgRoleEnrichInfo(ctx, dtoList)

	orgMap := make(map[string]kitrepository.SysOrgDto)
	for _, v := range dtoList {
		if v.OrgInfo.Id != "" {
			orgMap[v.OrgInfo.Id] = v.OrgInfo
		}
	}
	orgList := make([]kitrepository.SysOrgDto, 0, len(orgMap))
	for _, org := range orgMap {
		orgList = append(orgList, org)
	}
	return orgList
}

/*
 * getUserRelevantInfo (unexported):
 * THE enrichOperatorInfo draft, finally materialized. 4-string-slice return.
 * Drives LoginAsync + SyncCurrentUserInfo hydration.
 * by:Leftyer dt:2026-10-14
 */
func getUserRelevantInfo(ctx context.Context, userId string) (roles, orgs, roleNames, orgNames []string) {
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysUserOrgRoleDto{UserId: userId},
	)
	if err != nil || len(list) == 0 {
		return
	}
	dtoList := kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, *kitrepository.SysUserOrgRoleDto](list)
	kitrepository.SysUserOrgRoleEnrichInfo(ctx, dtoList)

	rm := make(map[string]struct{})
	om := make(map[string]struct{})
	rnm := make(map[string]struct{})
	onm := make(map[string]struct{})
	for _, v := range dtoList {
		if v.RoleId != "" {
			rm[v.RoleId] = struct{}{}
		}
		if v.OrgId != "" {
			om[v.OrgId] = struct{}{}
		}
		if v.RoleInfo.RoleName != "" {
			rnm[v.RoleInfo.RoleName] = struct{}{}
		}
		if v.OrgInfo.OrgName != "" {
			onm[v.OrgInfo.OrgName] = struct{}{}
		}
	}
	roles, orgs = slices.Sorted(maps.Keys(rm)), slices.Sorted(maps.Keys(om))
	roleNames, orgNames = slices.Sorted(maps.Keys(rnm)), slices.Sorted(maps.Keys(onm))
	return
}

/*
 * currentRoleIDs (unexported):
 * Role ids of the logged-in operator read from the server-side snapshot; nil when not logged in.
 * RBAC must never trust caller-supplied role ids.
 * by:Leftyer dt:2026-12-03
 */
func currentRoleIDs(ctx context.Context) []string {
	u := GetCurrentUserInfo()
	if u == nil || u.Id == "" {
		return nil
	}
	roles, _, _, err := getUserRelevantInfo(ctx, u.Id)
	if err != nil {
		Logger("[currentRoleIDs] 查询当前用户角色失败: %v", err)
	}
	return roles
}

/*
 * getMenuIdsByRoleIds (unexported):
 * RBAC matrix reader: sys_role_permis grants only, no category fallback
 * (blanket "all type 2/3" made every grant list non-empty and nulled the gate).
 * Seen-set de-dupe. All sqlite.
 * by:Leftyer dt:2026-10-14
 */
func getMenuIdsByRoleIds(ctx context.Context, roleIds []string) []string {
	if len(roleIds) == 0 {
		return []string{}
	}
	perms, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysRolePermisDto{RoleIdIn: roleIds},
	)
	if err != nil {
		Logger("[getMenuIdsByRoleIds] 查权限失败: %v", err)
		return []string{}
	}
	seen := make(map[string]bool, len(perms))
	result := make([]string, 0, len(perms))
	for _, p := range perms {
		if p.MenuId != "" && !seen[p.MenuId] {
			seen[p.MenuId] = true
			result = append(result, p.MenuId)
		}
	}
	return result
}

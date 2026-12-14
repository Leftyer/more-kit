/** morekit_service_sys.go IAM 操作员生命周期服务门面（登录/改密/头像/组织信息） by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"gitee.com/Leftyer/more-kit/internal/kitencryption"
	"gitee.com/Leftyer/more-kit/internal/kitfile"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** SysService IAM 域服务封装 by:Leftyer dt:2024-08-06 */
type SysService struct{}

/** ManSysService 构造函数（ManSysLogService 链路与 Log 热路径都会调） by:Leftyer dt:2024-08-06 */
func ManSysService() *SysService { return &SysService{} }

/** loginFailLimit 连续失败达到该次数即锁定，loginLockWindow 锁定时长 by:Leftyer dt:2024-08-06 */
const (
	loginFailLimit  = 5
	loginLockWindow = 5 * time.Minute
)

/** loginFailRecord 单账号的失败次数与锁定截止时间 by:Leftyer dt:2024-08-06 */
type loginFailRecord struct {
	count int
	until time.Time
}

/** loginGuardState 登录失败计数，进程内有效（单机桌面单实例足够，重启即解锁） by:Leftyer dt:2024-08-06 */
type loginGuardState struct {
	sync.Mutex
	fails map[string]loginFailRecord
}

var loginGuard = &loginGuardState{fails: map[string]loginFailRecord{}}

/** loginKey 失败计数维度：账号 > 手机号 > 工号 by:Leftyer dt:2024-08-06 */
func loginKey(q kitrepository.SysUserQuery) string {
	if q.AccountNo != `` {
		return q.AccountNo
	}
	if q.Phone != `` {
		return q.Phone
	}
	return q.WkNo
}

/** loginLockLeft 命中锁定窗口时返回剩余时长 by:Leftyer dt:2024-08-06 */
func loginLockLeft(key string) (time.Duration, bool) {
	loginGuard.Lock()
	defer loginGuard.Unlock()
	rec, ok := loginGuard.fails[key]
	if !ok || rec.until.IsZero() || time.Now().After(rec.until) {
		return 0, false
	}
	return time.Until(rec.until), true
}

/** loginFailHit 记一次失败，累计到上限后开启锁定窗口并返回剩余时长 by:Leftyer dt:2024-08-06 */
func loginFailHit(key string) time.Duration {
	loginGuard.Lock()
	defer loginGuard.Unlock()
	/** 防止脏账号名把计数器撑爆：超容量直接整表重置，解锁成本等同重启 by:Leftyer dt:2024-08-06 */
	if len(loginGuard.fails) >= loginFailLimit*256 {
		loginGuard.fails = map[string]loginFailRecord{}
	}
	rec := loginGuard.fails[key]
	rec.count++
	if rec.count >= loginFailLimit {
		rec.count, rec.until = 0, time.Now().Add(loginLockWindow)
	}
	loginGuard.fails[key] = rec
	return time.Until(rec.until)
}

/** loginClear 登录成功后清掉该账号的失败痕迹 by:Leftyer dt:2024-08-06 */
func loginClear(key string) {
	loginGuard.Lock()
	delete(loginGuard.fails, key)
	loginGuard.Unlock()
}

/** loginLockMessage 锁定提示统一文案 by:Leftyer dt:2024-08-06 */
func loginLockMessage(left time.Duration) string {
	return fmt.Sprintf(`登录失败次数过多，请 %d 分钟后再试`, int(math.Ceil(left.Minutes())))
}

/** LoginAsync 登录： 1) 走 sqlite 按账号/手机号/工号三选一解析用户 2) 校验 Bcrypt 口令与 IsActive 状态，成功后清除口令字段 3) 经 getUserRelevantInfo 与 getOrgListByUserId 回填角色/组织 4) 覆写 kitrepository.CurrentUserInfo（登录上下文的唯一写入点） 5) 经 LogInfo 记审计日志 注意：LastLoginTime 只存在内存里，库里那一列已废弃（见 v1.1 待办） by:Leftyer dt:2024-08-06 */
func (s *SysService) LoginAsync(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	query.AccountNo = strings.TrimSpace(query.AccountNo)
	query.Phone = strings.TrimSpace(query.Phone)
	query.WkNo = strings.TrimSpace(query.WkNo)
	if query.AccountNo == `` && query.Phone == `` && query.WkNo == `` {
		return fail(`账号不能为空`)
	}
	if query.AccountPwd == `` {
		return fail(`密码不能为空`)
	}

	key := loginKey(query)
	/** 登录校验期间不沿用上一会话的身份快照，否则失败审计会把操作人记成上一个人 by:Leftyer dt:2024-08-06 */
	kitrepository.SetCurrentUserInfo(nil)
	if left, locked := loginLockLeft(key); locked {
		return fail(loginLockMessage(left))
	}
	/** 失败一律返回同一句账号或密码错误，不给撞库者区分账号是否存在的信号；按输入值与用户 id 双维度计数，避免换手机号/工号形态绕过 by:Leftyer dt:2024-08-06 */
	deny := func(reason string, keys ...string) kitutility.APIResult {
		var left time.Duration
		for _, k := range keys {
			if l := loginFailHit(k); l > left {
				left = l
			}
		}
		Log(ctx, fmt.Sprintf(`⌈%s⌋登录失败-%s`, key, reason), 3, 1, `登录日志`)
		if left > 0 {
			return fail(loginLockMessage(left))
		}
		return fail(`账号或密码错误`)
	}

	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return deny(`账号不存在`, key)
		}
		return fail(`登录失败：` + err.Error())
	}
	if left, locked := loginLockLeft(user.Id); locked {
		return fail(loginLockMessage(left))
	}
	if !kitencryption.BcryptVerify(query.AccountPwd, user.AccountPwd) {
		return deny(`密码错误`, key, user.Id)
	}
	if user.IsActive != 1 {
		return fail(`账号已被禁用`)
	}
	loginClear(key)
	loginClear(user.Id)

	kitrepository.CleanSysUserPwd(user)
	result := kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserQuery](user)
	now := time.Now().Format(`2006-01-02 15:04:05`)
	result.LastLoginTime = now
	roles, orgs, roleNames, orgNames, err := getUserRelevantInfo(ctx, user.Id)
	if err != nil {
		return fail(`读取用户角色信息失败：` + err.Error())
	}
	result.Roles, result.Orgs, result.RoleNames, result.OrgNames = roles, orgs, roleNames, orgNames
	result.OrgList = getOrgListByUserId(ctx, result.UserId())
	kitrepository.SetCurrentUserInfo(&result)

	LogInfo(ctx, fmt.Sprintf(`⌈%s⌋登录成功-%s`, result.AccountNo, result.LastLoginTime), 1, `登录日志`)
	return kitutility.APIResult{Code: 1, Message: `登录成功`, Data: result}
}

var avatarIdPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

/** AvatarMaxBytes 头像体积上限 2MB，后端校验与前端提示共用的唯一真源 by:Leftyer dt:2024-08-06 */
const AvatarMaxBytes int64 = 2 << 20

/** UpPwd 改密：校验原密码 → Bcrypt 哈希 → 落库，并记审计日志 by:Leftyer dt:2024-08-06 */
func (s *SysService) UpPwd(ctx context.Context, userId, oldPwd, newPwd string) kitutility.APIResult {
	if userId == `` {
		return fail(`用户ID不能为空`)
	}
	if oldPwd == `` {
		return fail(`原密码不能为空`)
	}
	if newPwd == `` {
		return fail(`新密码不能为空`)
	}
	if strings.TrimSpace(newPwd) == `` {
		return fail(`新密码不能全为空白字符`)
	}

	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: userId})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`用户不存在`)
		}
		return fail(`查询用户失败：` + err.Error())
	}
	if !kitencryption.BcryptVerify(oldPwd, user.AccountPwd) {
		return fail(`原密码错误`)
	}
	if oldPwd == newPwd {
		return fail(`新密码不能与原密码相同`)
	}
	hash, err := kitencryption.BcryptHash(newPwd)
	if err != nil {
		return fail(`密码加密失败：` + err.Error())
	}
	user.AccountPwd = hash
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Edit(ctx, user); err != nil {
		return fail(`修改密码失败：` + err.Error())
	}

	LogInfo(ctx, fmt.Sprintf(`⌈%s⌋修改密码成功`, user.AccountNo), 2, `操作日志`)
	/** 改密不清全局快照：快照只承载身份与权限项、不参与密码校验，清掉会让桌面端后续写操作全部被拒；作废旧会话由 JWT 版本号负责 by:Leftyer dt:2024-08-06 */
	return kitutility.APIResult{Code: 1, Message: `密码修改成功`}
}

/** UpAvatar 头像写入 CachePath/Avatar，同时更新 user.Avatar 字段 by:Leftyer dt:2024-08-06 */
func (s *SysService) UpAvatar(ctx context.Context, userId string, fileData []byte, ext string) kitutility.APIResult {
	if userId == `` {
		return fail(`用户ID不能为空`)
	}
	if len(fileData) == 0 {
		return fail(`文件内容不能为空`)
	}
	if int64(len(fileData)) > AvatarMaxBytes {
		return fail(fmt.Sprintf(`头像文件不能超过 %d MB`, AvatarMaxBytes>>20))
	}
	if !avatarIdPattern.MatchString(userId) {
		return fail(`用户ID格式非法`)
	}

	ext = strings.ToLower(ext)
	if ext != `` && ext[0] != '.' {
		ext = `.` + ext
	}
	switch ext {
	case `.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`:
	default:
		return fail(`不支持的头像格式`)
	}

	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: userId})
	if err != nil {
		return fail(`查询用户失败：` + err.Error())
	}

	dir := filepath.Join(CachePath, `Avatar`)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fail(`创建目录失败：` + err.Error())
	}
	filename := userId + ext
	path := filepath.Join(dir, filename)

	if err := kitfile.WriteAtomic(path, fileData, 0o644); err != nil {
		return fail(`保存头像失败：` + err.Error())
	}

	user.Avatar = `/Avatar/` + filename
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Edit(ctx, user); err != nil {
		return fail(`更新头像失败：` + err.Error())
	}

	LogInfo(ctx, fmt.Sprintf(`⌈%s⌋修改头像成功`, user.AccountNo), 2, `操作日志`)
	return kitutility.APIResult{Code: 1, Message: `头像修改成功`, Data: user.Avatar}
}

/** avatarMimes 头像扩展名到 MIME 的固定映射，避免每次请求重建 map by:Leftyer dt:2024-08-06 */
var avatarMimes = map[string]string{
	`.jpg`: `image/jpeg`, `.jpeg`: `image/jpeg`, `.png`: `image/png`, `.gif`: `image/gif`, `.webp`: `image/webp`,
}

/** GetAvatar 同时接受 '/Avatar/x.png' 与 'x.png'；只取文件名防目录穿越，读前校验用户存在 by:Leftyer dt:2024-08-06 */
func (s *SysService) GetAvatar(ctx context.Context, filename string) kitutility.APIResult {
	if filename == `` || strings.Contains(filename, `..`) {
		return fail(`非法文件名`)
	}
	name := filepath.Base(strings.TrimPrefix(filename, `/Avatar/`))
	if name == `` || name == `.` {
		return fail(`非法文件名`)
	}
	/** 文件名即 userId.ext，用户不存在直接拒绝，杜绝按文件名探测任意 UUID by:Leftyer dt:2024-08-06 */
	if _, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: strings.TrimSuffix(name, filepath.Ext(name))}); err != nil {
		return fail(`头像不存在`)
	}
	data, err := os.ReadFile(filepath.Join(CachePath, `Avatar`, name))
	if err != nil {
		Logger(`[GetAvatar] 读取头像失败: %v`, err)
		return fail(`读取头像失败`)
	}
	ext := strings.ToLower(filepath.Ext(name))
	mime := avatarMimes[ext]
	if mime == `` {
		mime = `application/octet-stream`
	}
	return kitutility.APIResult{Code: 1, Data: fmt.Sprintf(`data:%s;base64,%s`, mime, base64.StdEncoding.EncodeToString(data))}
}

/** GetUserOrgList 包一层 getOrgListByUserId 的对外方法 by:Leftyer dt:2024-08-06 */
func (s *SysService) GetUserOrgList(ctx context.Context, userId string) kitutility.APIResult {
	result := getOrgListByUserId(ctx, userId)
	if len(result) == 0 {
		return fail(`暂无数据`)
	}
	return kitutility.APIResult{Code: 1, Message: `用户组织获取成功`, Data: result}
}

/** getOrgListByUserId 查用户所属组织 by:Leftyer dt:2024-08-06 */
func getOrgListByUserId(ctx context.Context, userId string) []kitrepository.SysOrgDto {
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil {
		Logger(`[getOrgListByUserId] 查用户组织失败: %v`, err)
		return nil
	}
	if len(list) == 0 {
		return nil
	}
	dtoList := kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, *kitrepository.SysUserOrgRoleDto](list)
	kitrepository.SysUserOrgRoleEnrichInfo(ctx, dtoList)

	orgMap := make(map[string]kitrepository.SysOrgDto)
	for _, v := range dtoList {
		if v.OrgInfo.Id != `` {
			orgMap[v.OrgInfo.Id] = v.OrgInfo
		}
	}
	orgList := make([]kitrepository.SysOrgDto, 0, len(orgMap))
	for _, org := range orgMap {
		orgList = append(orgList, org)
	}
	slices.SortFunc(orgList, func(a, b kitrepository.SysOrgDto) int { return strings.Compare(a.Id, b.Id) })
	return orgList
}

/** getUserRelevantInfo 取操作人的角色/组织 id 与名称四组字符串 by:Leftyer dt:2024-08-06 */
func getUserRelevantInfo(ctx context.Context, userId string) (roles, orgs, roleNames, orgNames []string, err error) {
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: userId})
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
		if v.RoleId != `` {
			rm[v.RoleId] = struct{}{}
		}
		if v.OrgId != `` {
			om[v.OrgId] = struct{}{}
		}
		if v.RoleInfo.RoleName != `` {
			rnm[v.RoleInfo.RoleName] = struct{}{}
		}
		if v.OrgInfo.OrgName != `` {
			onm[v.OrgInfo.OrgName] = struct{}{}
		}
	}
	roles, orgs = slices.Sorted(maps.Keys(rm)), slices.Sorted(maps.Keys(om))
	roleNames, orgNames = slices.Sorted(maps.Keys(rnm)), slices.Sorted(maps.Keys(onm))
	return
}

/** currentRoleIDs 从服务端登录快照读当前操作人的角色 id，未登录返回 nil RBAC 一律不信任调用方传来的角色 id by:Leftyer dt:2024-08-06 */
func currentRoleIDs(ctx context.Context) []string {
	u := CurrentUser(ctx)
	if u == nil || u.UserId() == `` {
		return nil
	}
	roles, _, _, _, err := getUserRelevantInfo(ctx, u.UserId())
	if err != nil {
		Logger(`[currentRoleIDs] 查询当前用户角色失败: %v`, err)
	}
	return roles
}

/** getMenuIdsByRoleIds 按角色 id 读菜单 id sqlite by:Leftyer dt:2024-08-06 */
func getMenuIdsByRoleIds(ctx context.Context, roleIds []string) []string {
	if len(roleIds) == 0 {
		return []string{}
	}
	perms, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRolePermisDto{RoleIdIn: roleIds})
	if err != nil {
		Logger(`[getMenuIdsByRoleIds] 查权限失败: %v`, err)
		return []string{}
	}
	seen := make(map[string]bool, len(perms))
	result := make([]string, 0, len(perms))
	for _, p := range perms {
		if p.MenuId != `` && !seen[p.MenuId] {
			seen[p.MenuId] = true
			result = append(result, p.MenuId)
		}
	}
	return result
}

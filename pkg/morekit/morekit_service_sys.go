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

/** morekit_service_sys_action.go 权限位（操作点）服务门面 by:Leftyer dt:2024-08-06 */

/** SysActionService 权限位服务封装 by:Leftyer dt:2024-08-06 */
type SysActionService struct{}

/** ManSysActionService 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysActionService() *SysActionService { return &SysActionService{} }

/** GetSysActionSingle 转调通用单条查询 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) GetSysActionSingle(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, `操作`)
}

/** GetSysActionList 默认按 sortorder 升序（历史列名，无下划线） by:Leftyer dt:2024-08-06 */
func (s *SysActionService) GetSysActionList(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, `操作`, `sortorder`, orderAsc)
}

/** GetSysActionCount 只查总数 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) GetSysActionCount(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, `操作`)
}

/** GetSysActionPage 分页查询操作列表 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) GetSysActionPage(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, `操作`)
}

/** GetSysActionGrouped 按（资源类型, 分组类型）复合键聚合 SortField 直接写 'grouptype,sortorder'（历史列名，不要改名） 这是操作域里唯一不用通用查询形态的列表 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) GetSysActionGrouped(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysActionQuery, kitrepository.SysActionDto](query)
	dto.SortField = `grouptype,sortorder`
	dto.SortType = orderAsc
	list, err := kitrepository.SysActionRepo(kitrepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail(`获取操作列表失败：` + err.Error())
	}
	all := kitmapper.MapperBatch[*kitrepository.SysAction, kitrepository.SysActionDto](list)
	type groupItem struct {
		ResourceType int                          `json:"resourceType"`
		GroupType    int                          `json:"groupType"`
		Items        []kitrepository.SysActionDto `json:"items"`
	}
	groupMap := make(map[string]*groupItem)
	groups := make([]*groupItem, 0)
	for _, a := range all {
		key := fmt.Sprintf(`%d_%d`, a.ResourceType, a.GroupType)
		g, ok := groupMap[key]
		if !ok {
			g = &groupItem{ResourceType: a.ResourceType, GroupType: a.GroupType}
			groupMap[key] = g
			groups = append(groups, g)
		}
		g.Items = append(g.Items, a)
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: groups}
}

/** maxActionBit 权限位上限：位掩码按 2 倍递推，越过此值继续左移会与既有位重叠或回绕成负数 by:Leftyer dt:2024-08-06 */
const maxActionBit = 1 << 30

/** AddSysAction 新增操作： 唯一性范围是（操作编码, 资源类型, 分组类型） 权限位按同组最大值乘 2 递推，排序号顺延；位运算留在服务层，不进仓储 用内置 max 计算排序号 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) AddSysAction(ctx context.Context, dto kitrepository.SysActionDto) kitutility.APIResult {
	defer InvalidatePermisDict()
	if err := requirePermis(ctx, `ActionInfoView`, actCodeAdd); err != nil {
		return fail(err.Error())
	}
	dto.ActCode, dto.ActName = strings.TrimSpace(dto.ActCode), strings.TrimSpace(dto.ActName)
	if dto.ActCode == `` {
		return fail(`操作编码不能为空`)
	}
	if dto.ActName == `` {
		return fail(`操作名称不能为空`)
	}
	repo := kitrepository.SysActionRepo(kitrepository.DBManager)

	list, err := repo.GetList(ctx, kitrepository.SysActionDto{ActCode: dto.ActCode, ResourceType: dto.ResourceType, GroupType: dto.GroupType})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	if len(list) > 0 {
		return fail(`同资源类型及同分组下，操作编码已存在，不能重复添加`)
	}

	group, err := repo.GetList(ctx, kitrepository.SysActionDto{GroupType: dto.GroupType, ResourceType: dto.ResourceType})
	if err != nil {
		return fail(`计算操作权限位失败：` + err.Error())
	}
	dto.BitFlag, dto.SortOrder = 1, 1
	for _, item := range group {
		if item.BitFlag >= maxActionBit {
			return fail(fmt.Sprintf(`同资源同分组下的操作已达权限位上限（%d），请换分组后再新增`, maxActionBit))
		}
		dto.BitFlag = max(dto.BitFlag, item.BitFlag*2)
		dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
	}

	act := kitmapper.MapperSingle[kitrepository.SysActionDto, *kitrepository.SysAction](dto)
	if err := repo.Add(ctx, act); err != nil {
		return fail(`新增操作失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.SysAction, kitrepository.SysActionDto](act)}
}

/** EditSysAction 编辑操作：零值字段回填旧记录，仅当唯一键维度变化时才重新查重 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) EditSysAction(ctx context.Context, dto kitrepository.SysActionDto) kitutility.APIResult {
	defer InvalidatePermisDict()
	if err := requirePermis(ctx, `ActionInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.Id == `` {
		return fail(`操作ID不能为空`)
	}
	dto.ActCode, dto.ActName = strings.TrimSpace(dto.ActCode), strings.TrimSpace(dto.ActName)
	if dto.ActCode == `` {
		return fail(`操作编码不能为空`)
	}
	if dto.ActName == `` {
		return fail(`操作名称不能为空`)
	}
	if dto.BitFlag < 0 || dto.BitFlag > maxActionBit {
		return fail(fmt.Sprintf(`权限位必须在 1 ~ %d 之间`, maxActionBit))
	}
	repo := kitrepository.SysActionRepo(kitrepository.DBManager)

	oldAct, err := repo.GetSingle(ctx, kitrepository.SysActionDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该操作`)
		}
		return fail(`查询操作失败：` + err.Error())
	}

	if dto.ResourceType == 0 {
		dto.ResourceType = oldAct.ResourceType
	}
	if dto.GroupType == 0 {
		dto.GroupType = oldAct.GroupType
	}
	if dto.BitFlag == 0 {
		dto.BitFlag = oldAct.BitFlag
	}
	if dto.SortOrder == 0 {
		dto.SortOrder = oldAct.SortOrder
	}

	if dto.ActCode != oldAct.ActCode || dto.ResourceType != oldAct.ResourceType || dto.GroupType != oldAct.GroupType {
		list, err := repo.GetList(ctx, kitrepository.SysActionDto{ActCode: dto.ActCode, ResourceType: dto.ResourceType, GroupType: dto.GroupType})
		if err != nil {
			return fail(`校验list失败：` + err.Error())
		}
		if len(list) > 0 {
			return fail(`同资源类型及同分组下，操作编码已存在，不能重复`)
		}
	}

	if dto.BitFlag != oldAct.BitFlag {
		sameGroup, err := repo.GetList(ctx, kitrepository.SysActionDto{ResourceType: dto.ResourceType, GroupType: dto.GroupType})
		if err != nil {
			return fail(`校验权限位失败：` + err.Error())
		}
		for _, other := range sameGroup {
			if other.Id != dto.Id && other.BitFlag == dto.BitFlag {
				return fail(fmt.Sprintf(`权限位 %d 已被同分组的操作「%s」占用，请换一个`, dto.BitFlag, other.ActName))
			}
		}
	}

	act := kitmapper.MapperSingle[kitrepository.SysActionDto, *kitrepository.SysAction](dto)
	if err := repo.Edit(ctx, act); err != nil {
		return fail(`编辑操作失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.SysAction, kitrepository.SysActionDto](act)}
}

/** RemoveSysAction 软删除，删完清掉引用该操作的授权位 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) RemoveSysAction(ctx context.Context, id string) kitutility.APIResult {
	defer InvalidatePermisDict()
	if err := requirePermis(ctx, `ActionInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	res := kitrepository.CrudRemove(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), id, `操作`)
	if res.Code != 1 {
		return res
	}
	if err := clearRolePermisByActions(ctx, []string{id}); err != nil {
		return fail(`操作已删除，但清理角色授权失败：` + err.Error())
	}
	return res
}

/** BatchRemoveSysAction 批量软删除，删完整批清掉引用这些操作的授权位 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) BatchRemoveSysAction(ctx context.Context, ids []string) kitutility.APIResult {
	defer InvalidatePermisDict()
	if err := requirePermis(ctx, `ActionInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	res := kitrepository.CrudBatchRemove(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), ids, `操作`)
	if res.Code != 1 {
		return res
	}
	if err := clearRolePermisByActions(ctx, ids); err != nil {
		return fail(`操作已删除，但清理角色授权失败：` + err.Error())
	}
	return res
}

/** clearRolePermisByActions 按 actionid IN 一次清掉授权行，避免删操作后矩阵里留着点不动的位 by:Leftyer dt:2024-08-06 */
func clearRolePermisByActions(ctx context.Context, actionIds []string) error {
	if len(actionIds) == 0 {
		return nil
	}
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.SysRolePermisDto{ActionIdIn: actionIds})
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(list))
	for _, rp := range list {
		ids = append(ids, rp.Id)
	}
	if len(ids) == 0 {
		return nil
	}
	return repo.BatchRemove(ctx, ids)
}

/** morekit_service_sys_dict.go 系统字典 KV 服务门面 by:Leftyer dt:2024-08-06 */

/** SysDictService 系统字典 KV 服务 by:Leftyer dt:2024-08-06 */
type SysDictService struct{}

/** ManSysDictService 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysDictService() *SysDictService { return &SysDictService{} }

/** GetSysDictSingle 单条查询 by:Leftyer dt:2024-08-06 */
func (s *SysDictService) GetSysDictSingle(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, `字典`)
}

/** GetSysDictList 按 sortorder 升序查询 by:Leftyer dt:2024-08-06 */
func (s *SysDictService) GetSysDictList(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, `字典`, `sortorder`, orderAsc)
}

/** GetSysDictCount 只查总数 by:Leftyer dt:2024-08-06 */
func (s *SysDictService) GetSysDictCount(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, `字典`)
}

/** GetSysDictPage 分页查询 by:Leftyer dt:2024-08-06 */
func (s *SysDictService) GetSysDictPage(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, `字典`)
}

/** dictReservedKeys 启动流程依赖的字典键 by:Leftyer dt:2024-08-06 */
var dictReservedKeys = map[string]bool{`LASTESTVERSION`: true, `PRODUCTNAME`: true}

/** isReservedDictKey 判定是否启动期保留键 by:Leftyer dt:2024-08-06 */
func isReservedDictKey(dickey string) bool { return dictReservedKeys[dickey] }

/** withFlagReload 开关类字典写入后即时重载，失败只追加提示不回滚已保存的字典 by:Leftyer dt:2024-08-06 */
func withFlagReload(ctx context.Context, res kitutility.APIResult, dickey string) kitutility.APIResult {
	if err := reloadApprovalFlag(ctx, dickey); err != nil {
		res.Message += `；开关即时生效失败，重启后重试：` + err.Error()
	}
	return res
}

/** AddSysDict 新增字典项 by:Leftyer dt:2024-08-06 */
func (s *SysDictService) AddSysDict(ctx context.Context, dto kitrepository.SysDictDto) kitutility.APIResult {
	if err := requirePermis(ctx, `DictInfoView`, actCodeAdd); err != nil {
		return fail(err.Error())
	}
	dto.Dickey = strings.TrimSpace(dto.Dickey)
	if dto.Dickey == `` {
		return fail(`字典键Dickey不能为空`)
	}
	if strings.TrimSpace(dto.DicVal) == `` {
		return fail(`字典值DicVal不能为空`)
	}
	repo := kitrepository.SysDictRepo(kitrepository.DBManager)

	list, err := repo.GetList(ctx, kitrepository.SysDictDto{Dickey: dto.Dickey, DicType: dto.DicType})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	if len(list) > 0 {
		return fail(`同类型下字典键已存在，不能重复添加`)
	}

	dto.SortOrder = 1
	siblings, err := repo.GetList(ctx, kitrepository.SysDictDto{DicType: dto.DicType})
	if err != nil {
		return fail(`获取字典排序失败：` + err.Error())
	}
	for _, item := range siblings {
		dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
	}

	dict := kitmapper.MapperSingle[kitrepository.SysDictDto, *kitrepository.SysDict](dto)
	if err := repo.Add(ctx, dict); err != nil {
		return fail(`新增字典失败：` + err.Error())
	}
	return withFlagReload(ctx, kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.SysDict, kitrepository.SysDictDto](dict)}, dto.Dickey)
}

/** EditSysDict 编辑字典：类型与排序号零值回填旧值，键或类型变了才重查重 by:Leftyer dt:2024-08-06 */
func (s *SysDictService) EditSysDict(ctx context.Context, dto kitrepository.SysDictDto) kitutility.APIResult {
	if err := requirePermis(ctx, `DictInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.Id == `` {
		return fail(`字典ID不能为空`)
	}
	dto.Dickey = strings.TrimSpace(dto.Dickey)
	if dto.Dickey == `` {
		return fail(`字典键Dickey不能为空`)
	}
	if strings.TrimSpace(dto.DicVal) == `` {
		return fail(`字典值DicVal不能为空`)
	}
	repo := kitrepository.SysDictRepo(kitrepository.DBManager)

	oldDict, err := repo.GetSingle(ctx, kitrepository.SysDictDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该字典`)
		}
		return fail(`查询字典失败：` + err.Error())
	}

	if dto.DicType == 0 {
		dto.DicType = oldDict.DicType
	}
	if dto.SortOrder == 0 {
		dto.SortOrder = oldDict.SortOrder
	}

	if isReservedDictKey(oldDict.Dickey) && dto.Dickey != oldDict.Dickey {
		return fail(`系统保留字典键不允许修改`)
	}

	if dto.Dickey != oldDict.Dickey || dto.DicType != oldDict.DicType {
		list, err := repo.GetList(ctx, kitrepository.SysDictDto{Dickey: dto.Dickey, DicType: dto.DicType})
		if err != nil {
			return fail(`校验list失败：` + err.Error())
		}
		if len(list) > 0 {
			return fail(`同类型下字典键已存在，不能重复`)
		}
	}

	dict := kitmapper.MapperSingle[kitrepository.SysDictDto, *kitrepository.SysDict](dto)
	if err := repo.Edit(ctx, dict); err != nil {
		return fail(`编辑字典失败：` + err.Error())
	}
	return withFlagReload(ctx, kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.SysDict, kitrepository.SysDictDto](dict)}, dto.Dickey)
}

/** RemoveSysDict 软删除；启动期保留键禁止删除，否则版本检查与系统信息直接失效 by:Leftyer dt:2024-08-06 */
func (s *SysDictService) RemoveSysDict(ctx context.Context, id string) kitutility.APIResult {
	if err := requirePermis(ctx, `DictInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	if id == `` {
		return fail(`字典ID不能为空`)
	}
	dict, err := kitrepository.SysDictRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysDictDto{Id: id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该字典`)
		}
		return fail(`查询字典失败：` + err.Error())
	}
	if isReservedDictKey(dict.Dickey) {
		return fail(`系统保留字典键「` + dict.Dickey + `」禁止删除`)
	}
	res := kitrepository.CrudRemove(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), id, `字典`)
	if res.Code == 1 {
		reloadApprovalFlag(ctx, dict.Dickey)
	}
	return res
}

/** BatchRemoveSysDict 批量软删除：先剔掉启动期保留键，剩空列表直接拒 by:Leftyer dt:2024-08-06 */
func (s *SysDictService) BatchRemoveSysDict(ctx context.Context, ids []string) kitutility.APIResult {
	if err := requirePermis(ctx, `DictInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	if len(ids) == 0 {
		return fail(`字典ID列表不能为空`)
	}
	repo := kitrepository.SysDictRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.SysDictDto{IdIn: ids})
	if err != nil {
		return fail(`查询字典失败：` + err.Error())
	}
	keep := make([]string, 0, len(ids))
	for _, dict := range list {
		if isReservedDictKey(dict.Dickey) {
			continue
		}
		keep = append(keep, dict.Id)
	}
	if len(keep) == 0 {
		return fail(`所选字典项均为系统保留键，禁止删除`)
	}
	res := kitrepository.CrudBatchRemove(ctx, repo, keep, `字典`)
	if res.Code == 1 {
		reloadApprovalFlag(ctx, approvalFlagKey)
	}
	if res.Code == 1 && len(keep) != len(ids) {
		res.Message = `批量删除成功，系统保留字典键已跳过`
	}
	return res
}

/** morekit_service_sys_log.go 操作审计日志服务门面 by:Leftyer dt:2024-08-06 */

/** LogRetainDays 审计日志保留窗口（天）：窗口内的日志拒绝删除，避免掩灭近期证据；整库重置走系统上下文不受此限 by:Leftyer dt:2024-08-06 */
const LogRetainDays = 90

/** logRemoveGuard 删除审计日志的闸门：仅保留账号或系统调用可删，且只放行超出保留窗口的记录；返回可删 id 与需回给调用方的附加说明 by:Leftyer dt:2024-08-06 */
func logRemoveGuard(ctx context.Context, ids []string) ([]string, string) {
	if len(ids) == 0 {
		return nil, `日志ID不能为空`
	}
	system := kitrepository.IsSystemContext(ctx)
	u := kitrepository.CurrentUser(ctx)
	if !system && (u == nil || u.UserId() == ``) {
		return nil, `未登录或会话已失效，请重新登录`
	}
	if !system && !isRootUser(u.AccountType, u.UserId()) {
		return nil, `仅超级管理员可删除审计日志`
	}
	rows, err := kitrepository.SysLogRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysLogDto{IdIn: ids})
	if err != nil {
		return nil, `查询日志失败：` + err.Error()
	}
	if len(rows) == 0 {
		return nil, `未查询到可删除的日志`
	}
	cutoff := time.Now().AddDate(0, 0, -LogRetainDays).Format(`2006-01-02 15:04:05`)
	allowed, kept := make([]string, 0, len(rows)), 0
	for _, r := range rows {
		if r.CTime > cutoff {
			kept++
			continue
		}
		allowed = append(allowed, r.Id)
	}
	if len(allowed) == 0 {
		return nil, fmt.Sprintf(`最近 %d 天的审计日志受保留策略保护，不允许删除`, LogRetainDays)
	}
	note := ``
	if kept > 0 {
		note = fmt.Sprintf(`，另有 %d 条处于 %d 天保留期内未删除`, kept, LogRetainDays)
	}
	return allowed, note
}

/** SysLogService 审计日志服务封装 by:Leftyer dt:2024-08-06 */
type SysLogService struct{}

/** ManSysLogService 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysLogService() *SysLogService {
	return &SysLogService{}
}

/** GetSysLogSingle 单条查询，查完由 SysLogEnrichInfo 补操作人信息；需 LogInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysLogService) GetSysLogSingle(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `LogInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog,
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/** GetSysLogList 全量列表，附操作人信息；需 LogInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysLogService) GetSysLogList(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `LogInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetList(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog, ``, ``,
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/** GetSysLogCount 只查总数；需 LogInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysLogService) GetSysLogCount(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `LogInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetCount(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog)
}

/** GetSysLogPage 分页列表，附操作人信息；需 LogInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysLogService) GetSysLogPage(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `LogInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetPage(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog,
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/** AddSysLog 绑定层唯一写入入口：只接受系统上下文，桌面端经 Wails 绑定伪造审计记录一律拒绝，服务端内部写走 addSysLog by:Leftyer dt:2024-08-06 */
func (s *SysLogService) AddSysLog(ctx context.Context, dto kitrepository.SysLogDto) kitutility.APIResult {
	if !kitrepository.IsSystemContext(ctx) {
		return fail(`审计日志只允许服务端内部写入`)
	}
	return s.addSysLog(ctx, dto)
}

/** addSysLog 内部写入：操作人由 kitrepository.CurrentOperatorID(ctx) 取真实业务上下文，标题按库表长度截断，非导出方法不进绑定 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) addSysLog(ctx context.Context, dto kitrepository.SysLogDto) kitutility.APIResult {
	if dto.LogTitle == `` {
		return fail(`日志标题不能为空`)
	}
	dto.LogTitle = clipLogTitle(dto.LogTitle)
	dto.Operator = kitrepository.CurrentOperatorID(ctx)
	log := kitmapper.MapperSingle[kitrepository.SysLogDto, *kitrepository.SysLog](dto)
	if err := kitrepository.SysLogRepo(kitrepository.DBManager).Add(ctx, log); err != nil {
		return fail(`新增日志失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.SysLog, kitrepository.SysLogDto](log)}
}

/** EditSysLog 审计内容补录：只允许超级管理员或系统上下文，普通账号即便持有菜单编辑权限也不得改写历史审计文本 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) EditSysLog(ctx context.Context, dto kitrepository.SysLogDto) kitutility.APIResult {
	if err := requireRootOrSystem(ctx, `仅超级管理员可修改审计日志`); err != nil {
		return fail(err.Error())
	}
	if dto.Id == `` {
		return fail(`日志ID不能为空`)
	}
	repo := kitrepository.SysLogRepo(kitrepository.DBManager)
	log, err := repo.GetSingle(ctx, kitrepository.SysLogDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该日志`)
		}
		return fail(`查询日志失败：` + err.Error())
	}
	if dto.LogTitle != `` {
		log.LogTitle = clipLogTitle(dto.LogTitle)
	}
	if dto.LogDescription != `` {
		log.LogDescription = dto.LogDescription
	}
	if dto.Operator != `` {
		log.Operator = dto.Operator
	}
	if dto.LogLevel != 0 {
		log.LogLevel = dto.LogLevel
	}
	if dto.LogType != 0 {
		log.LogType = dto.LogType
	}
	if dto.Remark != `` {
		log.Remark = dto.Remark
	}
	if err := repo.Edit(ctx, log); err != nil {
		return fail(`编辑日志失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.SysLog, kitrepository.SysLogDto](log)}
}

/** RemoveSysLog 软删除：仅保留账号、且仅限超出保留窗口的记录 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) RemoveSysLog(ctx context.Context, id string) kitutility.APIResult {
	if err := requirePermis(ctx, `LogInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	allowed, note := logRemoveGuard(ctx, []string{id})
	if allowed == nil {
		return fail(note)
	}
	res := kitrepository.CrudRemove(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), id, entitySysLog)
	if res.Code == 1 {
		res.Message = msgDeleteOK + note
	}
	return res
}

/** BatchRemoveSysLog 批量软删除：同上闸门，窗口内记录跳过并回明确条数 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) BatchRemoveSysLog(ctx context.Context, ids []string) kitutility.APIResult {
	if err := requirePermis(ctx, `LogInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	allowed, note := logRemoveGuard(ctx, ids)
	if allowed == nil {
		return fail(note)
	}
	res := kitrepository.CrudBatchRemove(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), allowed, entitySysLog)
	if res.Code == 1 {
		res.Message = fmt.Sprintf(`已删除 %d 条日志`, len(allowed)) + note
	}
	return res
}

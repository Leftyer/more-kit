# 安全说明与风险登记

适用范围：more-kit 授权模型、more-api 路由暴露面、more-web / more-empty / more-daily 三宿主前端。本文件登记的是已评估、暂不修复或已收窄的已知风险，修复后需同步删除对应条目，避免文档与代码脱节。

## 一、身份与授权链路

1. 登录成功后服务端写入用户快照，写方法入口统一调用 `requirePermis(ctx, menuTag, actionCode)`。
2. 快照缺失时一律拒绝（`未登录或会话已失效`），只有显式标记的系统上下文 `IsSystemContext(ctx)` 放行，用于初始化、升级回填等内部任务。
3. RBAC 只依赖服务端快照：`currentRoleIDs(ctx)` 由快照用户 id 反查角色，不接受调用方传入的角色 id。历史上 `SysCategoryQuery.Roles` 曾被调用方控制，可伪造管理员角色 id 骗过 `isRoot`；该字段现仅为兼容生成类型而保留，服务端 `GetSysCategoryList` 只走 `currentRoleIDs(ctx)`，SQL 层从未读取，注入无效。
4. root 角色不做 bypass，靠权限记录全量授予，避免"按角色名判定"成为第二套授权源。
5. 门禁 `more-kit/tools/check-sync.ps1` 维护 49 个受保护写方法的显式清单，并用 `TestAuthzRejectWithoutIdentity` 逐方法验证无身份时被拒绝；清单与源码不一致即门禁失败，新增受保护方法必须同步清单。

## 二、已登记风险

### R1 用户主键取法已统一（v0.7.16 修复）

- 成因：`SysUserQuery` 同时嵌入 `QueryAuditShadow.Id`（浅层影子字段，`db:"-"`）与 `SysUser.BaseEntity.Id`，登录快照经 Mapper 只填前者，`u.Id` 取到的是影子字段，两套取法在代码里并存。
- 处置：新增 `SysUserQuery.UserId()` 作为唯一取法（影子 Id 优先，为空回退基类 Id）；`SetCurrentUserInfo` 写入时把影子 Id 回填基类 Id，保证仓储查询条件与身份判定读到同一个值；`requirePermis`、`currentRoleIDs`、`RequireRootOrSystem`、`CurrentOperatorID`、`SyncCurrentUserInfo` 全部改走 `UserId()`。
- 收尾要求：新增代码一律用 `UserId()`，禁止直读 `u.Id`。

### R2 审计日志写入与删除面（v0.7.16 收窄，v0.7.17 补齐增改）

- 已移除：`/AddSysLog`、`/UpdateSysLog` 两条 HTTP 路由。审计日志只由服务端内部 `ManSysLogService().addSysLog(...)` 写入，前端无调用方。
- 增改收口（v0.7.17）：导出的 `AddSysLog` 只在系统上下文下放行，桌面端经 Wails 绑定调用一律返回"审计日志只允许服务端内部写入"；服务端自身记账走非导出的 `addSysLog`，保留业务上下文里的真实操作人。`EditSysLog` 改由 `requireRootOrSystem` 判定，仅超级管理员或系统上下文可改写历史审计文本，持有 `LogInfoView` 编辑权限的普通账号不再能改。
- 删除闸门：`RemoveSysLog`、`BatchRemoveSysLog` 经 `logRemoveGuard` 双重限制——仅保留账号（`isRootUser`）或系统上下文可删；只放行超过 `LogRetainDays`（90 天）的记录，窗口内记录跳过并在返回消息中给出条数。
- 保留：两条删除路由本身，由 more-web 设置页"清空日志"使用，另受 `requirePermis` 约束；more-empty / more-daily 经 Wails bindings 直连服务方法，不经 HTTP 路由，删除同样过 `logRemoveGuard`。
- 残余：`LogRetainDays` 为常量而非配置项，调整需重新发版；`shell/services.go` 仍注册整个日志服务，方法可见性与权限判定分层由服务层承担，不再依赖绑定层裁剪。

### R3 前端类型桥接

- 禁止用 `as Parameters<typeof fn>[0]` 掩盖契约不一致，门禁对三宿主 `src` 全域断言。
- 允许保留的 `as unknown as` 仅限类型桥接（web 0 处、empty 1 处、daily 2 处），新增需在提交说明中给出理由。

### R4 生成代码

- `more-ui/src/kitTypes.generated.ts` 与 `more-web/frontend/src/types/kitrepository.ts` 由 `more-empty/tools/gen-kit-types.ps1` 生成，禁止手改。
- 门禁校验四项：两端正文同源、首行各自身份正确、接口数保持 28、禁止手改标记存在。

## 三、门禁与报告

- 全量门禁 `more-kit/tools/check-sync.ps1`，逐项断言代码与本文档登记的事实，任一失败即阻断发布；项数随断言增删变化，以脚本实际输出为准，不在此写死。
- 安全问题请通过仓库 issue 联系维护者，不要在公开 issue 中贴出可利用细节。

## 四、已评估、不采用的架构建议

1. `createViewProps` 工厂：三宿主 `SettingView.tsx` 的 7 个 wrapper props 各不相同，抽象后必然退化成 `Record<string, unknown>`，与类型收紧方向相反。
2. `UserInfoPlugin` 下沉进 more-ui：more-ui 组件已把 `onAvatarChange` 显式留为宿主接入点，下沉会让组件反向依赖宿主登录 store，且三宿主 `store/auth.ts` 因传输层（Wails / HTTP）分叉，不采纳。
3. `ExportApiSet` 三个 prop 合并为对象：调用方仅一处，合并只增加解构层级，不采纳。
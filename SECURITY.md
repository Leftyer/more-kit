# 安全说明与风险登记

适用范围：more-kit 授权模型、more-api 路由暴露面、more-web / more-empty / more-daily 三宿主前端。本文件登记的是已评估、暂不修复或已收窄的已知风险，修复后需同步删除对应条目，避免文档与代码脱节。

## 一、身份与授权链路

1. 登录成功后服务端写入用户快照，写方法入口统一调用 `requirePermis(ctx, menuTag, actionCode)`。
2. 快照缺失时一律拒绝（`未登录或会话已失效`），只有显式标记的系统上下文 `IsSystemContext(ctx)` 放行，用于初始化、升级回填等内部任务。
3. RBAC 只依赖服务端快照：`currentRoleIDs(ctx)` 由快照用户 id 反查角色，不接受调用方传入的角色 id。历史上 `SysCategoryQuery.Roles` 曾被调用方控制，可伪造管理员角色 id 骗过 `isRoot`，该字段已从查询类型移除，SQL 层从未读取。
4. root 角色不做 bypass，靠权限记录全量授予，避免"按角色名判定"成为第二套授权源。
5. 门禁 `more-kit/tools/check-sync.ps1` 维护 49 个受保护写方法的显式清单，并用 `TestAuthzRejectWithoutIdentity` 逐方法验证无身份时被拒绝；清单与源码不一致即门禁失败，新增受保护方法必须同步清单。

## 二、已登记风险

### R1 用户主键存在两套取法

- 现状：`requirePermis`、`currentRoleIDs`、`isRoot`、`CurrentOperatorID` 均读取快照影子字段 `u.Id`；业务侧另有 `SysUserDto.UserId()`。
- 影响：若快照 `u.Id` 与业务主键不再等价，权限判定与审计归属会错配，且不会报错。
- 处置：待统一为单一取法，以 `UserId()` 为唯一入口；改动涉及登录快照写入与上述读取点，需与升级回填一起发布。

### R2 审计日志写入面

- 已移除：`/AddSysLog`、`/UpdateSysLog` 两条 HTTP 路由。审计日志只由服务端内部 `ManSysLogService().AddSysLog(...)` 写入，前端无调用方，外部不应能增改审计数据。
- 保留：`/DeleteSysLog`、`/BatchRemoveSysLog`，由 more-web 设置页"清空日志"使用，仍受 `requirePermis` 约束。
- 残余：删除日志会破坏审计完整性，建议后续改为"保留窗口 + 仅 root 可删"，当前未做。more-empty / more-daily 通过 Wails bindings 直连服务方法，不经 HTTP 路由，同样只受 `requirePermis` 约束。

### R3 前端类型桥接

- 禁止用 `as Parameters<typeof fn>[0]` 掩盖契约不一致，门禁对三宿主 `src` 全域断言。
- 允许保留的 `as unknown as` 仅限类型桥接（web 0 处、empty 1 处、daily 2 处），新增需在提交说明中给出理由。

### R4 生成代码

- `more-ui/src/kitTypes.generated.ts` 与 `more-web/frontend/src/types/kitrepository.ts` 由 `more-empty/tools/gen-kit-types.ps1` 生成，禁止手改。
- 门禁校验四项：两端正文同源、首行各自身份正确、接口数保持 28、禁止手改标记存在。

## 三、门禁与报告

- 全量门禁 `more-kit/tools/check-sync.ps1`，当前 148 项，任一失败即阻断发布。
- 安全问题请通过仓库 issue 联系维护者，不要在公开 issue 中贴出可利用细节。
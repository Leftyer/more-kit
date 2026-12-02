/*##################################### 系统表 Begin ##################################################*/

/* sys_dict 数据字典表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-19 */
CREATE TABLE IF NOT EXISTS sys_dict (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,                      -- 创建时间
    utime           TEXT           NOT NULL,                      -- 更新时间
    isdeleted       INTEGER        NOT NULL DEFAULT 0,            -- 软删除标记 0=false 1=true
    remark          TEXT,                                         -- 备注
    dickey          TEXT           NOT NULL,                      -- 字典键
    dicval          TEXT           NOT NULL,                      -- 字典值
    dictype         INTEGER        NOT NULL DEFAULT 0,            -- 字典类型 0=none 1=系统字典 2=业务字典
    sortorder       INTEGER        NOT NULL DEFAULT 0             -- 排序序号
);
CREATE INDEX IF NOT EXISTS idx_sys_dict_list ON sys_dict(isdeleted, ctime DESC);

/* sys_user 用户表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-04 */
CREATE TABLE IF NOT EXISTS sys_user (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,                      -- 创建时间
    utime           TEXT           NOT NULL,                      -- 更新时间
    isdeleted       INTEGER        NOT NULL DEFAULT 0,            -- 软删除标记 0=false 1=true
    remark          TEXT,                                         -- 备注
    accountno       TEXT           NOT NULL UNIQUE,               -- 账号
    phone           TEXT           NOT NULL UNIQUE,               -- 手机号
    accountpwd      TEXT           NOT NULL,                      -- 密码哈希
    avatar          TEXT,                                         -- 头像URL
    isactive        INTEGER        NOT NULL,                      -- 0=禁用 1=启用
    accounttype     INTEGER        NOT NULL,                      -- 账号类型(1=超级管理员 2=管理员 3=员工)
    wkno            TEXT                                          -- 工号
);
CREATE INDEX IF NOT EXISTS idx_sys_user_list ON sys_user(isdeleted, ctime DESC);

/* sys_log 日志表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-19 */
CREATE TABLE IF NOT EXISTS sys_log (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,                      -- 创建时间
    utime           TEXT           NOT NULL,                      -- 更新时间
    isdeleted       INTEGER        NOT NULL DEFAULT 0,            -- 软删除标记 0=false 1=true
    remark          TEXT,                                         -- 备注
    logtitle        TEXT           NOT NULL,                      -- 日志标题
    logdescription  TEXT,                                         -- 日志描述
    operator        TEXT           NOT NULL,                      -- 操作人ID
    loglevel        INTEGER        NOT NULL DEFAULT 0,            -- 0=DEBUG 1=INFO 2=WARN 3=ERROR
    logtype         INTEGER        NOT NULL DEFAULT 0             -- 业务自定义分类
);
CREATE INDEX IF NOT EXISTS idx_sys_log_ctime ON sys_log(ctime DESC);
CREATE INDEX IF NOT EXISTS idx_sys_log_operator ON sys_log(operator);
CREATE INDEX IF NOT EXISTS idx_sys_log_loglevel ON sys_log(loglevel);
CREATE INDEX IF NOT EXISTS idx_sys_log_type_level ON sys_log(logtype, loglevel);
CREATE INDEX IF NOT EXISTS idx_sys_log_undeleted ON sys_log(id);

/* sys_role 角色表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-19 */
CREATE TABLE IF NOT EXISTS sys_role (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,
    utime           TEXT           NOT NULL,
    isdeleted       INTEGER        NOT NULL DEFAULT 0,
    remark          TEXT,
    rolecode        TEXT           NOT NULL,
    rolename        TEXT           NOT NULL,
    sortorder       INTEGER        NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_sys_role_sortorder ON sys_role(sortorder ASC);
CREATE INDEX IF NOT EXISTS idx_sys_role_rolename ON sys_role(rolename);
CREATE INDEX IF NOT EXISTS idx_sys_role_undeleted ON sys_role(id);

/* sys_org 组织表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-19 */
CREATE TABLE IF NOT EXISTS sys_org (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,
    utime           TEXT           NOT NULL,
    isdeleted       INTEGER        NOT NULL DEFAULT 0,
    remark          TEXT,
    orgcode         TEXT           NOT NULL,
    orgname         TEXT           NOT NULL,
    orglevel        INTEGER        NOT NULL DEFAULT 0,
    parentid        TEXT           NOT NULL DEFAULT '',
    sortorder       INTEGER        NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_sys_org_parentid ON sys_org(parentid);
CREATE INDEX IF NOT EXISTS idx_sys_org_orglevel ON sys_org(orglevel);
CREATE INDEX IF NOT EXISTS idx_sys_org_sortorder ON sys_org(sortorder ASC);
CREATE INDEX IF NOT EXISTS idx_sys_org_orgname ON sys_org(orgname);
CREATE INDEX IF NOT EXISTS idx_sys_org_undeleted ON sys_org(id);

/* sys_action 动作表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-19 */
CREATE TABLE IF NOT EXISTS sys_action (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,
    utime           TEXT           NOT NULL,
    isdeleted       INTEGER        NOT NULL DEFAULT 0,
    remark          TEXT,
    actcode         TEXT           NOT NULL,
    actname         TEXT           NOT NULL,
    resourcetype    INTEGER        NOT NULL DEFAULT 0,
    bitflag         INTEGER        NOT NULL DEFAULT 0,
    grouptype       INTEGER        NOT NULL DEFAULT 0,
    sortorder       INTEGER        NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_sys_action_actcode ON sys_action(actcode);
CREATE INDEX IF NOT EXISTS idx_sys_action_actname ON sys_action(actname);
CREATE INDEX IF NOT EXISTS idx_sys_action_undeleted ON sys_action(id);

/* sys_role_permis 角色权限表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-19 */
CREATE TABLE IF NOT EXISTS sys_role_permis (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,
    utime           TEXT           NOT NULL,
    isdeleted       INTEGER        NOT NULL DEFAULT 0,
    remark          TEXT,
    roleid          TEXT           NOT NULL,
    menuid          TEXT,
    resourcetype    INTEGER        NOT NULL DEFAULT 0,
    actionid        TEXT,
    datascope       INTEGER        NOT NULL DEFAULT 0,
    extensions      TEXT
);
CREATE INDEX IF NOT EXISTS idx_sys_role_permis_roleid ON sys_role_permis(roleid);
CREATE INDEX IF NOT EXISTS idx_sys_role_permis_menuid ON sys_role_permis(menuid);
CREATE INDEX IF NOT EXISTS idx_sys_role_permis_undeleted ON sys_role_permis(id);

/* sys_user_org_role 用户组织角色关联表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-19 */
CREATE TABLE IF NOT EXISTS sys_user_org_role (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,
    utime           TEXT           NOT NULL,
    isdeleted       INTEGER        NOT NULL DEFAULT 0,
    remark          TEXT,
    userid          TEXT           NOT NULL,
    orgid           TEXT           NOT NULL,
    roleid          TEXT           NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_sys_user_org_role_userid ON sys_user_org_role(userid);
CREATE INDEX IF NOT EXISTS idx_sys_user_org_role_orgid ON sys_user_org_role(orgid);
CREATE INDEX IF NOT EXISTS idx_sys_user_org_role_roleid ON sys_user_org_role(roleid);
CREATE INDEX IF NOT EXISTS idx_sys_user_org_role_undeleted ON sys_user_org_role(id);

/* sys_category 分类表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-19 */
CREATE TABLE IF NOT EXISTS sys_category (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,
    utime           TEXT           NOT NULL,
    isdeleted       INTEGER        NOT NULL DEFAULT 0,
    remark          TEXT,
    title           TEXT           NOT NULL,
    icon            TEXT           NOT NULL,
    tag             TEXT           NOT NULL,
    categorytype    INTEGER        NOT NULL,
    categorystatus  INTEGER        NOT NULL,
    sortorder       INTEGER,
    parentid        TEXT
);
CREATE INDEX IF NOT EXISTS idx_sys_category_title ON sys_category(title);
CREATE INDEX IF NOT EXISTS idx_sys_category_type ON sys_category(categorytype);
CREATE INDEX IF NOT EXISTS idx_sys_category_undeleted ON sys_category(id);

/*##################################### 系统表 End ##################################################*/


/*##################################### 审批 Begin ##################################################*/

/* biz_approval_flow 审批_审批链表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-19 */
CREATE TABLE IF NOT EXISTS biz_approval_flow (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,                      -- 创建时间
    utime           TEXT           NOT NULL,                      -- 更新时间
    isdeleted       INTEGER        NOT NULL DEFAULT 0,            -- 软删除标记 0=false 1=true
    remark          TEXT,                                         -- 备注
    flow_name       TEXT           NOT NULL DEFAULT '',           -- 审批链名称
    org_id          TEXT           NOT NULL DEFAULT '',           -- 组织ID
    biz_type        INTEGER        NOT NULL DEFAULT 0,            -- 业务类型
    flow_type       INTEGER        NOT NULL DEFAULT 0,            -- 审批链类型
    operator        TEXT           NOT NULL                       -- 操作人ID
);
CREATE INDEX IF NOT EXISTS idx_biz_approval_flow_org_id ON biz_approval_flow(org_id);
CREATE INDEX IF NOT EXISTS idx_biz_approval_flow_biz_type ON biz_approval_flow(biz_type);
CREATE INDEX IF NOT EXISTS idx_biz_approval_flow_flow_type ON biz_approval_flow(flow_type);
CREATE INDEX IF NOT EXISTS idx_biz_approval_flow_operator ON biz_approval_flow(operator);
CREATE INDEX IF NOT EXISTS idx_biz_approval_flow_undeleted ON biz_approval_flow(id);

/* biz_approval_flow_node 审批_审批链节点表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-19 */
CREATE TABLE IF NOT EXISTS biz_approval_flow_node (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,                      -- 创建时间
    utime           TEXT           NOT NULL,                      -- 更新时间
    isdeleted       INTEGER        NOT NULL DEFAULT 0,            -- 软删除标记 0=false 1=true
    remark          TEXT,                                         -- 备注
    flow_id         TEXT           NOT NULL DEFAULT '',           -- 审批链ID
    node_name       TEXT           NOT NULL DEFAULT '',           -- 节点名称
    node_id         TEXT           NOT NULL DEFAULT '',           -- 节点标识
    node_type       INTEGER        NOT NULL DEFAULT 0,            -- 节点类型
    sort_order      INTEGER        NOT NULL DEFAULT 0,            -- 排序序号
    approver_type   INTEGER        NOT NULL DEFAULT 0,            -- 审批方式 1组织 2人员 3混合
    org_ids         TEXT           NOT NULL DEFAULT '',           -- 组织ID列表（逗号分隔，按顺序）
    user_ids        TEXT           NOT NULL DEFAULT '',           -- 人员ID列表（逗号分隔，按顺序）
    operator        TEXT           NOT NULL                       -- 操作人ID
);
CREATE INDEX IF NOT EXISTS idx_biz_approval_flow_node_flow_id ON biz_approval_flow_node(flow_id);
CREATE INDEX IF NOT EXISTS idx_biz_approval_flow_node_node_id ON biz_approval_flow_node(node_id);
CREATE INDEX IF NOT EXISTS idx_biz_approval_flow_node_node_type ON biz_approval_flow_node(node_type);
CREATE INDEX IF NOT EXISTS idx_biz_approval_flow_node_sort_order ON biz_approval_flow_node(sort_order ASC);
CREATE INDEX IF NOT EXISTS idx_biz_approval_flow_node_undeleted ON biz_approval_flow_node(id);

/* biz_approval_record 审批_审批记录表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-19 */
CREATE TABLE IF NOT EXISTS biz_approval_record (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,                      -- 创建时间
    utime           TEXT           NOT NULL,                      -- 更新时间
    isdeleted       INTEGER        NOT NULL DEFAULT 0,            -- 软删除标记 0=false 1=true
    remark          TEXT,                                         -- 备注
    biz_id          TEXT           NOT NULL DEFAULT '',           -- 业务ID
    org_id          TEXT           NOT NULL DEFAULT '',           -- 组织ID
    role_id         TEXT           NOT NULL DEFAULT '',           -- 角色ID
    node_id         TEXT           NOT NULL DEFAULT '',           -- 节点ID
    approver        TEXT           NOT NULL DEFAULT '',           -- 审批人ID
    approval_status INTEGER        NOT NULL DEFAULT 0,            -- 审批状态
    approval_action INTEGER        NOT NULL DEFAULT 0,            -- 审批操作
    approval_comment TEXT          NOT NULL DEFAULT '',           -- 审批意见
    delegate_to_id  TEXT           NOT NULL DEFAULT '',           -- 转交人ID
    operator        TEXT           NOT NULL                       -- 操作人ID
);
CREATE INDEX IF NOT EXISTS idx_biz_approval_record_biz_id ON biz_approval_record(biz_id);
CREATE INDEX IF NOT EXISTS idx_biz_approval_record_org_id ON biz_approval_record(org_id);
CREATE INDEX IF NOT EXISTS idx_biz_approval_record_approver ON biz_approval_record(approver);
CREATE INDEX IF NOT EXISTS idx_biz_approval_record_node_id ON biz_approval_record(node_id);
CREATE INDEX IF NOT EXISTS idx_biz_approval_record_approval_status ON biz_approval_record(approval_status);
CREATE INDEX IF NOT EXISTS idx_biz_approval_record_undeleted ON biz_approval_record(id);

/* biz_approval 审批_审批信息表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-19 */
CREATE TABLE IF NOT EXISTS biz_approval (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,                      -- 创建时间
    utime           TEXT           NOT NULL,                      -- 更新时间
    isdeleted       INTEGER        NOT NULL DEFAULT 0,            -- 软删除标记 0=false 1=true
    remark          TEXT,                                         -- 备注
    biz_id          TEXT           NOT NULL DEFAULT '',           -- 业务ID
    org_id          TEXT           NOT NULL DEFAULT '',           -- 组织ID
    role_id         TEXT           NOT NULL DEFAULT '',           -- 角色ID
    flow_id         TEXT           NOT NULL DEFAULT '',           -- 审批链ID
    current_node_id TEXT           NOT NULL DEFAULT '',           -- 当前节点ID
    approval_type   INTEGER        NOT NULL DEFAULT 0,            -- 审批类型
    approval_status INTEGER        NOT NULL DEFAULT 0,            -- 审批状态
    biz_status      INTEGER        NOT NULL DEFAULT 0,            -- 业务状态
    biz_result_status INTEGER      NOT NULL DEFAULT 0,            -- 业务结果状态
    operator        TEXT           NOT NULL                       -- 操作人ID
);
CREATE INDEX IF NOT EXISTS idx_biz_approval_biz_id ON biz_approval(biz_id);
CREATE INDEX IF NOT EXISTS idx_biz_approval_org_id ON biz_approval(org_id);
CREATE INDEX IF NOT EXISTS idx_biz_approval_flow_id ON biz_approval(flow_id);
CREATE INDEX IF NOT EXISTS idx_biz_approval_current_node_id ON biz_approval(current_node_id);
CREATE INDEX IF NOT EXISTS idx_biz_approval_approval_status ON biz_approval(approval_status);
CREATE INDEX IF NOT EXISTS idx_biz_approval_biz_status ON biz_approval(biz_status);
CREATE INDEX IF NOT EXISTS idx_biz_approval_undeleted ON biz_approval(id);

/* biz_approval_task 审批_审批任务表 兼容PostgreSQL & SQLite by:Leftyer dt: 2026-08-19 */
CREATE TABLE IF NOT EXISTS biz_approval_task (
    id              TEXT           PRIMARY KEY,
    ctime           TEXT           NOT NULL,                      -- 创建时间
    utime           TEXT           NOT NULL,                      -- 更新时间
    isdeleted       INTEGER        NOT NULL DEFAULT 0,            -- 软删除标记 0=false 1=true
    remark          TEXT,                                         -- 备注
    approval_id     TEXT           NOT NULL DEFAULT '',           -- 审批信息ID
    biz_id          TEXT           NOT NULL DEFAULT '',           -- 业务ID
    org_id          TEXT           NOT NULL DEFAULT '',           -- 组织ID
    role_id         TEXT           NOT NULL DEFAULT '',           -- 角色ID
    node_id         TEXT           NOT NULL DEFAULT '',           -- 节点ID
    approver        TEXT           NOT NULL DEFAULT '',           -- 审批人ID
    approval_status INTEGER        NOT NULL DEFAULT 0,            -- 审批状态
    task_status     INTEGER        NOT NULL DEFAULT 0,            -- 任务状态
    task_done_time  TEXT           NOT NULL DEFAULT '',           -- 任务完成时间
    operator        TEXT           NOT NULL                       -- 操作人ID
);
CREATE INDEX IF NOT EXISTS idx_biz_approval_task_approval_id ON biz_approval_task(approval_id);
CREATE INDEX IF NOT EXISTS idx_biz_approval_task_biz_id ON biz_approval_task(biz_id);
CREATE INDEX IF NOT EXISTS idx_biz_approval_task_approver ON biz_approval_task(approver);
CREATE INDEX IF NOT EXISTS idx_biz_approval_task_node_id ON biz_approval_task(node_id);
CREATE INDEX IF NOT EXISTS idx_biz_approval_task_task_status ON biz_approval_task(task_status);
CREATE INDEX IF NOT EXISTS idx_biz_approval_task_approval_status ON biz_approval_task(approval_status);
CREATE INDEX IF NOT EXISTS idx_biz_approval_task_undeleted ON biz_approval_task(id);

/*##################################### 审批 End ##################################################*/



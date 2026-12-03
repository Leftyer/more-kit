/* sys_log.go 审计日志仓储（运行时补操作人，一次写入多次读取） by:Leftyer dt:2026-10-14 */

package kitrepository

import (
	"context"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* SysLog 表实体：落库的审计日志行，操作人存原始用户 id 字符串 by:Leftyer dt:2026-10-14 */
type SysLog struct {
	kitutility.BaseEntity
	LogTitle       string `db:"logtitle" json:"logTitle"`
	LogDescription string `db:"logdescription" json:"logDescription"`
	Operator       string `db:"operator" json:"operator"`
	LogLevel       int    `db:"loglevel" json:"logLevel"`
	LogType        int    `db:"logtype" json:"logType"`
}

/* SysLogDto 查询模型：过滤条件与操作人信息，查询后补齐、永不落库 by:Leftyer dt:2026-10-14 */
type SysLogDto struct {
	SysLog
	CtimeStart   string     `db:"-" json:"ctimeStart,omitempty"`
	CtimeEnd     string     `db:"-" json:"ctimeEnd,omitempty"`
	LogTitleLike string     `db:"-" json:"logTitleLike,omitempty"`
	OperatorLike string     `db:"-" json:"operatorLike,omitempty"`
	Keyword      string     `db:"-" json:"keyword,omitempty"`
	OperatorIn   []string   `db:"-" json:"operatorIn,omitempty"`
	OperatorInfo SysUserDto `db:"-" json:"operatorInfo"`
}

/*
 * SysLogQuery 查询包装：过滤字段用 omitempty 影子声明，绑定层生成为可选参数
 * OperatorInfo 影子成指针（json 的 omitempty 对结构体值无效），仅用于补齐，不参与 WHERE
 * by:Leftyer dt:2026-11-19
 */
type SysLogQuery struct {
	SysLogDto
	kitutility.QueryAuditShadow
	LogTitle       string      `db:"-" json:"logTitle,omitempty"`
	LogDescription string      `db:"-" json:"logDescription,omitempty"`
	Operator       string      `db:"-" json:"operator,omitempty"`
	LogLevel       int         `db:"-" json:"logLevel,omitempty"`
	LogType        int         `db:"-" json:"logType,omitempty"`
	OperatorInfo   *SysUserDto `db:"-" json:"operatorInfo,omitempty"`
}

/* ISysLogRepo 审计日志仓储接口 by:Leftyer dt:2026-10-14 */
type ISysLogRepo interface {
	IBaseRepository[SysLog, SysLogDto]
}

/* sysLogRepo 审计日志仓储实现 by:Leftyer dt:2026-10-14 */
type sysLogRepo struct {
	*BaseRepository[SysLog, SysLogDto]
}

/* SysLogRepo 构造审计日志仓储 by:Leftyer dt:2026-10-14 */
func SysLogRepo(db kitdb.DBer) ISysLogRepo {
	base := BaseRepo[SysLog](db, "sys_log", buildSysLogWhere)
	return &sysLogRepo{BaseRepository: base}
}

/* buildSysLogWhere 拼 WHERE 条件与占位参数（$1,$2...） by:Leftyer dt:2026-10-14 */
func buildSysLogWhere(dto SysLogDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	/* 关键字横跨日志标题与操作员账号（子查询沿用内联 SQL） by:Leftyer dt:2026-10-14 */
	if dto.Keyword != "" {
		kw := "%" + dto.Keyword + "%"
		w.Raw(` AND (t.logtitle LIKE `).Raw(w.Arg(kw))
		w.Raw(` OR t.operator IN (SELECT id FROM sys_user WHERE accountno LIKE `).Raw(w.Arg(kw)).Raw(`))`)
	}
	w.Like("logtitle", dto.LogTitleLike).Like("operator", dto.OperatorLike).In("operator", dto.OperatorIn)
	w.Str("operator", dto.Operator).Int("loglevel", dto.LogLevel).Int("logtype", dto.LogType)
	/* 仅两端齐备时才加区间，保持既有语义 by:Leftyer dt:2026-10-14 */
	if dto.CtimeStart != "" && dto.CtimeEnd != "" {
		w.Between("ctime", dto.CtimeStart, dto.CtimeEnd)
	}
	return w.args, nil
}

/*
 * SysLogEnrichInfo 列表查出后补齐操作人信息
 * 操作人先去重再批量查：整页 500 条同几个人时不会把参数个数顶穿 sqlite 的单语句上限
 * by:Leftyer dt:2026-12-03
 */
func SysLogEnrichInfo(ctx context.Context, list []*SysLogDto) {
	if len(list) == 0 {
		return
	}
	ids := make([]string, 0, len(list))
	seen := make(map[string]struct{}, len(list))
	for _, v := range list {
		if v.Operator == "" {
			continue
		}
		if _, ok := seen[v.Operator]; ok {
			continue
		}
		seen[v.Operator] = struct{}{}
		ids = append(ids, v.Operator)
	}
	if len(ids) == 0 {
		return
	}
	users, err := SysUserRepo(DBManager).GetList(ctx, SysUserDto{IdIn: ids})
	if err != nil {
		Logger("[repository_SysLog][SysLogEnrichInfo][ERROR] 批量查询用户失败: %v", err)
		return
	}
	m := make(map[string]SysUserDto, len(users))
	for _, u := range users {
		m[u.Id] = kitmapper.MapperSingle[*SysUser, SysUserDto](u)
	}
	for _, v := range list {
		if u, ok := m[v.Operator]; ok {
			v.OperatorInfo = u
		}
	}
}

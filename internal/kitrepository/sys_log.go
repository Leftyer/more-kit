/* kitRepositorySysLog.go Audit-Log Repository (runtime operator enrichment, write-once read-many) by:Leftyer
   dt:2026-10-14 */

package kitrepository

import (
	"context"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** Entity model: persisted audit-log row (operator stored as raw user-id string) by:Leftyer dt:2026-10-14 */
type SysLog struct {
	kitutility.BaseEntity
	LogTitle       string `db:"logtitle" json:"logTitle"`
	LogDescription string `db:"logdescription" json:"logDescription"`
	Operator       string `db:"operator" json:"operator"`
	LogLevel       int    `db:"loglevel" json:"logLevel"`
	LogType        int    `db:"logtype" json:"logType"`
}

/** DTO: query filters + hydrated OperatorInfo (populated post-query, never persisted) by:Leftyer dt:2026-10-14 */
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
 * Query wrapper. Filter fields shadowed with omitempty so bindings emit them optional; OperatorInfo shadowed
 * as pointer (json omitempty has no effect on struct values) — it is hydrate-only, never a WHERE term.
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

/** ISysLogRepo: audit-log repository contract by:Leftyer dt:2026-10-14 */
type ISysLogRepo interface {
	IBaseRepository[SysLog, SysLogDto]
}

/** sysLogRepo: concrete implementation by:Leftyer dt:2026-10-14 */
type sysLogRepo struct {
	*BaseRepository[SysLog, SysLogDto]
}

/** Constructor: instantiate a typed SysLog repository by:Leftyer dt:2026-10-14 */
func SysLogRepo(db kitdb.DBer) ISysLogRepo {
	base := BaseRepo[SysLog](db, "sys_log", buildSysLogWhere)
	return &sysLogRepo{BaseRepository: base}
}

/** buildSysLogWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-14 */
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

/* SysLogEnrichInfo: hydrate operator info after list query; ids not deduped (legacy) by:Leftyer dt:2026-10-14 */
func SysLogEnrichInfo(ctx context.Context, list []*SysLogDto) {
	if len(list) == 0 {
		return
	}
	ids := make([]string, 0, len(list))
	for _, v := range list {
		if v.Operator != "" {
			ids = append(ids, v.Operator)
		}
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

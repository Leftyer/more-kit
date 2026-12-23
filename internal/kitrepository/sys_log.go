/** sys_log.go 审计日志仓储（运行时补操作人，一次写入多次读取） by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"context"
	"strings"

	"github.com/Leftyer/more-kit/internal/kitdb"
	"github.com/Leftyer/more-kit/internal/kitutility"
)

/** 表实体：落库的审计日志行，操作人存原始用户 id 字符串 by:Leftyer dt:2024-08-06 */
type SysLog struct {
	kitutility.BaseEntity
	LogTitle       string `db:"logtitle" json:"logTitle"`
	LogDescription string `db:"logdescription" json:"logDescription"`
	Operator       string `db:"operator" json:"operator"`
	LogLevel       int    `db:"loglevel" json:"logLevel"`
	LogType        int    `db:"logtype" json:"logType"`
}

/** 查询模型：过滤条件与操作人信息，查询后补齐、永不落库 by:Leftyer dt:2024-08-06 */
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

/** 查询包装 by:Leftyer dt:2024-08-06 */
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

/** 审计日志仓储接口 by:Leftyer dt:2024-08-06 */
type ISysLogRepo interface {
	IBaseRepository[SysLog, SysLogDto]
}

/** 审计日志仓储实现 by:Leftyer dt:2024-08-06 */
type sysLogRepo struct {
	*BaseRepository[SysLog, SysLogDto]
}

/** 构造审计日志仓储 by:Leftyer dt:2024-08-06 */
func SysLogRepo(db kitdb.DBer) ISysLogRepo {
	base := BaseRepo[SysLog](db, `sys_log`, buildSysLogWhere)
	return &sysLogRepo{BaseRepository: base}
}

/** 拼 WHERE 条件与占位参数（$1,$2...） by:Leftyer dt:2024-08-06 */
func buildSysLogWhere(dto SysLogDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	if dto.Keyword != `` {
		kw := `%` + dto.Keyword + `%`
		w.Raw(` AND (t.logtitle LIKE `).Raw(w.Arg(kw))
		w.Raw(` OR t.operator IN (SELECT id FROM sys_user WHERE accountno LIKE `).Raw(w.Arg(kw)).Raw(`))`)
	}
	w.Like(`logtitle`, dto.LogTitleLike).Like(`operator`, dto.OperatorLike).In(`operator`, dto.OperatorIn)
	w.Str(`operator`, dto.Operator).Int(`loglevel`, dto.LogLevel).Int(`logtype`, dto.LogType)
	if dto.CtimeStart != `` && dto.CtimeEnd != `` {
		w.Between(`ctime`, dto.CtimeStart, dto.CtimeEnd)
	}
	return w.args, nil
}

/** 列表查出后补齐操作人信息 操作人先去重再批量查：整页 500 条同几个人时不会把参数个数顶穿 sqlite 的单语句上限 by:Leftyer dt:2024-08-06 */
func SysLogEnrichInfo(ctx context.Context, list []*SysLogDto) {
	enrichOperator(ctx, list, func(v *SysLogDto) string { return v.Operator }, func(v *SysLogDto, u SysUserDto) { v.OperatorInfo = u }, `SysLog`)
}

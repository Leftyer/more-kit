/* kitRepositorySysLog.go 日志仓储 */

package kitRepository

import (
	"context"
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitDB"
	"gitee.com/Leftyer/more-kit/internal/kitMapper"
	"gitee.com/Leftyer/more-kit/internal/kitUtility"
)

/** 表模型 */
type SysLog struct {
	kitUtility.BaseEntity
	LogTitle       string `db:"logtitle" json:"logTitle"`
	LogDescription string `db:"logdescription" json:"logDescription"`
	Operator       string `db:"operator" json:"operator"`
	LogLevel       int    `db:"loglevel" json:"logLevel"`
	LogType        int    `db:"logtype" json:"logType"`
}

/** Dto模型 */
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

/** Query模型 */
type SysLogQuery struct {
	SysLogDto
}

/** 日志仓储接口 */
type ISysLogRepo interface {
	IBaseRepository[SysLog, SysLogDto]
}

/** 仓储实现结构体 */
type sysLogRepo struct {
	*BaseRepository[SysLog, SysLogDto]
	db kitDB.DBer
}

/** 创建仓储实例 */
func SysLogRepo(db kitDB.DBer) ISysLogRepo {
	base := BaseRepo[SysLog](db, "sys_log", buildSysLogWhere)
	return &sysLogRepo{BaseRepository: base, db: db}
}

/** 构建查询条件 */
func buildSysLogWhere(dto SysLogDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }

	if dto.Keyword != "" {
		params = append(params, "%"+dto.Keyword+"%", "%"+dto.Keyword+"%")
		sb.WriteString(` AND (t.logtitle LIKE `)
		sb.WriteString(next())
		sb.WriteString(` OR t.operator IN (SELECT id FROM sys_user WHERE accountno LIKE `)
		sb.WriteString(next())
		sb.WriteString(`))`)
	}
	if dto.LogTitleLike != "" {
		params = append(params, "%"+dto.LogTitleLike+"%")
		sb.WriteString(` AND t.logtitle LIKE `)
		sb.WriteString(next())
	}
	if dto.OperatorLike != "" {
		params = append(params, "%"+dto.OperatorLike+"%")
		sb.WriteString(` AND t.operator LIKE `)
		sb.WriteString(next())
	}
	if len(dto.OperatorIn) > 0 {
		placeholders := make([]string, len(dto.OperatorIn))
		for i := range dto.OperatorIn {
			placeholders[i] = next()
			params = append(params, dto.OperatorIn[i])
		}
		sb.WriteString(` AND t.operator IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
	}
	if dto.Operator != "" {
		params = append(params, dto.Operator)
		sb.WriteString(` AND t.operator = `)
		sb.WriteString(next())
	}
	if dto.LogLevel > 0 {
		params = append(params, dto.LogLevel)
		sb.WriteString(` AND t.loglevel = `)
		sb.WriteString(next())
	}
	if dto.LogType > 0 {
		params = append(params, dto.LogType)
		sb.WriteString(` AND t.logtype = `)
		sb.WriteString(next())
	}
	if dto.CtimeStart != "" && dto.CtimeEnd != "" {
		params = append(params, dto.CtimeStart, dto.CtimeEnd)
		sb.WriteString(` AND t.ctime BETWEEN `)
		sb.WriteString(next())
		sb.WriteString(` AND `)
		sb.WriteString(next())
	}
	return params, nil
}

/** 联表信息 */
func SysLogEnrichInfo(ctx context.Context, list []*SysLogDto) {
	if len(list) <= 0 {
		return
	}
	ids := make([]string, 0, len(list))
	for _, v := range list {
		if v.Operator != "" {
			ids = append(ids, v.Operator)
		}
	}
	if len(ids) <= 0 {
		return
	}
	users, err := SysUserRepo(DBManager).GetList(ctx, SysUserDto{IdIn: ids})
	if err != nil {
		Logger(fmt.Sprintf("[repository_SysLog][SysLogEnrichInfo][ERROR] 批量查询用户失败: %v", err))
		return
	}
	m := make(map[string]SysUserDto, len(users))
	for _, u := range users {
		m[u.Id] = kitMapper.MapperSingle[*SysUser, SysUserDto](u)
	}
	for _, v := range list {
		if u, ok := m[v.Operator]; ok {
			v.OperatorInfo = u
		}
	}
}

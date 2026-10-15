/*
 * repository_BizApprovalFlow.go Approval Chain Repository
 * by:Leftyer
 * dt:2026-10-13
 */
package kitrepository

import (
	"context"
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** Entity model for approval flow definition by:Leftyer dt:2026-10-13 */
type BizApprovalFlow struct {
	kitutility.BaseEntity
	FlowName string `db:"flow_name" json:"flowName"`
	OrgId    string `db:"org_id"    json:"orgId"`
	BizType  int    `db:"biz_type"  json:"bizType"`
	FlowType int    `db:"flow_type"  json:"flowType"`
	Operator string `db:"operator"   json:"operator"`
}

/** DTO: adds query conditions and operator join payload by:Leftyer dt:2026-10-13 */
type BizApprovalFlowDto struct {
	BizApprovalFlow
	FlowNameLike string     `db:"-" json:"flowNameLike,omitempty"`
	OperatorLike string     `db:"-" json:"operatorLike,omitempty"`
	OrgIdIn      []string   `db:"-" json:"orgIdIn,omitempty"`
	OperatorIn   []string   `db:"-" json:"operatorIn,omitempty"`
	OperatorInfo SysUserDto `db:"-" json:"operatorInfo"`
}

/** Query wrapper (reserved for future extension) by:Leftyer dt:2026-10-13 */
type BizApprovalFlowQuery struct {
	BizApprovalFlowDto
}

/** IBizApprovalFlowRepo: approval chain repository contract by:Leftyer dt:2026-10-13 */
type IBizApprovalFlowRepo interface {
	IBaseRepository[BizApprovalFlow, BizApprovalFlowDto]
}

/** bizApprovalFlowRepo: concrete implementation by:Leftyer dt:2026-10-13 */
type bizApprovalFlowRepo struct {
	*BaseRepository[BizApprovalFlow, BizApprovalFlowDto]
	db kitdb.DBer
}

/** Constructor: instantiate a typed BizApprovalFlow repository by:Leftyer dt:2026-10-13 */
func BizApprovalFlowRepo(db kitdb.DBer) IBizApprovalFlowRepo {
	base := BaseRepo[BizApprovalFlow](db, "biz_approval_flow", buildBizApprovalFlowWhere)
	return &bizApprovalFlowRepo{BaseRepository: base, db: db}
}

/** buildBizApprovalFlowWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-13 */
func buildBizApprovalFlowWhere(dto BizApprovalFlowDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }

	if dto.FlowName != "" {
		params = append(params, dto.FlowName)
		sb.WriteString(` AND t.flow_name = `)
		sb.WriteString(next())
	}

	if dto.FlowNameLike != "" {
		params = append(params, "%"+dto.FlowNameLike+"%")
		sb.WriteString(` AND t.flow_name LIKE `)
		sb.WriteString(next())
	}

	if dto.OrgId != "" {
		params = append(params, dto.OrgId)
		sb.WriteString(` AND t.org_id = `)
		sb.WriteString(next())
	}

	if len(dto.OrgIdIn) > 0 {
		placeholders := make([]string, len(dto.OrgIdIn))
		for i := range dto.OrgIdIn {
			placeholders[i] = next()
			params = append(params, dto.OrgIdIn[i])
		}
		sb.WriteString(` AND t.org_id IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
	}

	if dto.BizType > 0 {
		params = append(params, dto.BizType)
		sb.WriteString(` AND t.biz_type = `)
		sb.WriteString(next())
	}

	if dto.FlowType > 0 {
		params = append(params, dto.FlowType)
		sb.WriteString(` AND t.flow_type = `)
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

	return params, nil
}

/** Enrich approval-flow list with operator user info via SysUser lookup by:Leftyer dt:2026-10-13 */
func BizApprovalFlowEnrichInfo(ctx context.Context, list []*BizApprovalFlowDto) {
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
		Logger(fmt.Sprintf("[repository_BizApprovalFlow][BizApprovalFlowEnrichInfo][ERROR] 批量查询用户失败: %v", err))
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

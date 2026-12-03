/* repository_BizApprovalFlow.go Approval Chain Repository by:Leftyer dt:2026-10-13 */

package kitrepository

import (
	"context"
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
}

/** Constructor: instantiate a typed BizApprovalFlow repository by:Leftyer dt:2026-10-13 */
func BizApprovalFlowRepo(db kitdb.DBer) IBizApprovalFlowRepo {
	base := BaseRepo[BizApprovalFlow](db, "biz_approval_flow", buildBizApprovalFlowWhere)
	return &bizApprovalFlowRepo{BaseRepository: base}
}

/** buildBizApprovalFlowWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-13 */
func buildBizApprovalFlowWhere(dto BizApprovalFlowDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str("flow_name", dto.FlowName).Like("flow_name", dto.FlowNameLike)
	w.Str("org_id", dto.OrgId).In("org_id", dto.OrgIdIn)
	w.Int("biz_type", dto.BizType).Int("flow_type", dto.FlowType)
	w.Like("operator", dto.OperatorLike).In("operator", dto.OperatorIn).Str("operator", dto.Operator)
	return w.args, nil
}

/** Enrich approval-flow list with operator user info via SysUser lookup by:Leftyer dt:2026-10-13 */
func BizApprovalFlowEnrichInfo(ctx context.Context, list []*BizApprovalFlowDto) {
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
		Logger("[repository_BizApprovalFlow][BizApprovalFlowEnrichInfo][ERROR] 批量查询用户失败: %v", err)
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

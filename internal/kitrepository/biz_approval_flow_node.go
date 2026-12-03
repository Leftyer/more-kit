/* repository_BizApprovalFlowNode.go Approval Chain Node Repository by:Leftyer dt:2026-10-13 */

package kitrepository

import (
	"context"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** Entity model for a single node inside an approval chain by:Leftyer dt:2026-10-13 */
type BizApprovalFlowNode struct {
	kitutility.BaseEntity
	FlowId       string `db:"flow_id"       json:"flowId"`
	NodeName     string `db:"node_name"     json:"nodeName"`
	NodeId       string `db:"node_id"       json:"nodeId"`
	NodeType     int    `db:"node_type"     json:"nodeType"`
	SortOrder    int    `db:"sort_order"    json:"sortOrder"`
	ApproverType int    `db:"approver_type" json:"approverType"`
	OrgIds       string `db:"org_ids"       json:"orgIds"`
	UserIds      string `db:"user_ids"      json:"userIds"`
	Operator     string `db:"operator"      json:"operator"`
}

/** DTO: adds query conditions, LIKE/IN filters and operator join payload by:Leftyer dt:2026-10-13 */
type BizApprovalFlowNodeDto struct {
	BizApprovalFlowNode
	FlowIdIn     []string   `db:"-" json:"flowIdIn,omitempty"`
	NodeIdIn     []string   `db:"-" json:"nodeIdIn,omitempty"`
	NodeNameLike string     `db:"-" json:"nodeNameLike,omitempty"`
	OperatorLike string     `db:"-" json:"operatorLike,omitempty"`
	OperatorIn   []string   `db:"-" json:"operatorIn,omitempty"`
	OperatorInfo SysUserDto `db:"-" json:"operatorInfo"`
}

/** Query wrapper (reserved for future extension) by:Leftyer dt:2026-10-13 */
type BizApprovalFlowNodeQuery struct {
	BizApprovalFlowNodeDto
}

/** IBizApprovalFlowNodeRepo: approval chain node repository contract by:Leftyer dt:2026-10-13 */
type IBizApprovalFlowNodeRepo interface {
	IBaseRepository[BizApprovalFlowNode, BizApprovalFlowNodeDto]
}

/** bizApprovalFlowNodeRepo: concrete implementation by:Leftyer dt:2026-10-13 */
type bizApprovalFlowNodeRepo struct {
	*BaseRepository[BizApprovalFlowNode, BizApprovalFlowNodeDto]
}

/** Constructor: instantiate a typed BizApprovalFlowNode repository by:Leftyer dt:2026-10-13 */
func BizApprovalFlowNodeRepo(db kitdb.DBer) IBizApprovalFlowNodeRepo {
	base := BaseRepo[BizApprovalFlowNode](db, "biz_approval_flow_node", buildBizApprovalFlowNodeWhere)
	return &bizApprovalFlowNodeRepo{BaseRepository: base}
}

/** buildBizApprovalFlowNodeWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-13 */
func buildBizApprovalFlowNodeWhere(dto BizApprovalFlowNodeDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str("flow_id", dto.FlowId).In("flow_id", dto.FlowIdIn)
	w.Str("node_id", dto.NodeId).In("node_id", dto.NodeIdIn)
	w.Str("node_name", dto.NodeName).Like("node_name", dto.NodeNameLike)
	w.Int("node_type", dto.NodeType).Int("sort_order", dto.SortOrder)
	w.Like("operator", dto.OperatorLike).In("operator", dto.OperatorIn).Str("operator", dto.Operator)
	return w.args, nil
}

/** Enrich approval-chain-node list with operator user info via SysUser lookup by:Leftyer dt:2026-10-13 */
func BizApprovalFlowNodeEnrichInfo(ctx context.Context, list []*BizApprovalFlowNodeDto) {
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
		Logger("[repository_BizApprovalFlowNode][BizApprovalFlowNodeEnrichInfo][ERROR] 批量查询用户失败: %v", err)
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

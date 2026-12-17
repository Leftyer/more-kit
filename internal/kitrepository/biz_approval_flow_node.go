/** biz_approval_flow_node.go 审批链节点仓储 by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"context"
	"strings"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
	"github.com/LeftyerPro/more-kit/internal/kitmapper"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
)

/** BizApprovalFlowNode 表实体：审批流里的单个节点 by:Leftyer dt:2024-08-06 */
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

/** BizApprovalFlowNodeDto 查询模型：附加查询条件、LIKE/IN 过滤与操作人补齐载荷 by:Leftyer dt:2024-08-06 */
type BizApprovalFlowNodeDto struct {
	BizApprovalFlowNode
	FlowIdIn     []string   `db:"-" json:"flowIdIn,omitempty"`
	NodeIdIn     []string   `db:"-" json:"nodeIdIn,omitempty"`
	NodeNameLike string     `db:"-" json:"nodeNameLike,omitempty"`
	OperatorLike string     `db:"-" json:"operatorLike,omitempty"`
	OperatorIn   []string   `db:"-" json:"operatorIn,omitempty"`
	OperatorInfo SysUserDto `db:"-" json:"operatorInfo"`
}

/** BizApprovalFlowNodeQuery 查询包装：审计字段与常用过滤字段影子声明为可选 by:Leftyer dt:2024-08-06 */
type BizApprovalFlowNodeQuery struct {
	BizApprovalFlowNodeDto
	kitutility.QueryAuditShadow
	FlowId       string `db:"-" json:"flowId,omitempty"`
	NodeName     string `db:"-" json:"nodeName,omitempty"`
	NodeId       string `db:"-" json:"nodeId,omitempty"`
	NodeType     int    `db:"-" json:"nodeType,omitempty"`
	SortOrder    int    `db:"-" json:"sortOrder,omitempty"`
	ApproverType int    `db:"-" json:"approverType,omitempty"`
	Operator     string `db:"-" json:"operator,omitempty"`
}

/** IBizApprovalFlowNodeRepo 审批流节点仓储接口 by:Leftyer dt:2024-08-06 */
type IBizApprovalFlowNodeRepo interface {
	IBaseRepository[BizApprovalFlowNode, BizApprovalFlowNodeDto]
}

/** bizApprovalFlowNodeRepo 审批流节点仓储实现 by:Leftyer dt:2024-08-06 */
type bizApprovalFlowNodeRepo struct {
	*BaseRepository[BizApprovalFlowNode, BizApprovalFlowNodeDto]
}

/** BizApprovalFlowNodeRepo 构造审批流节点仓储 by:Leftyer dt:2024-08-06 */
func BizApprovalFlowNodeRepo(db kitdb.DBer) IBizApprovalFlowNodeRepo {
	base := BaseRepo[BizApprovalFlowNode](db, `biz_approval_flow_node`, buildBizApprovalFlowNodeWhere)
	return &bizApprovalFlowNodeRepo{BaseRepository: base}
}

/** buildBizApprovalFlowNodeWhere 拼 WHERE 条件与占位参数（$1,$2...） by:Leftyer dt:2024-08-06 */
func buildBizApprovalFlowNodeWhere(dto BizApprovalFlowNodeDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str(`flow_id`, dto.FlowId).In(`flow_id`, dto.FlowIdIn)
	w.Str(`node_id`, dto.NodeId).In(`node_id`, dto.NodeIdIn)
	w.Str(`node_name`, dto.NodeName).Like(`node_name`, dto.NodeNameLike)
	w.Int(`node_type`, dto.NodeType).Int(`sort_order`, dto.SortOrder)
	w.Like(`operator`, dto.OperatorLike).In(`operator`, dto.OperatorIn).Str(`operator`, dto.Operator)
	return w.args, nil
}

/** BizApprovalFlowNodeEnrichInfo 经用户仓储补齐节点列表的操作人信息 by:Leftyer dt:2024-08-06 */
func BizApprovalFlowNodeEnrichInfo(ctx context.Context, list []*BizApprovalFlowNodeDto) {
	if len(list) == 0 {
		return
	}
	raw := make([]string, 0, len(list))
	for _, v := range list {
		raw = append(raw, v.Operator)
	}
	ids := dedupNonEmpty(raw)
	if len(ids) == 0 {
		return
	}
	users, err := SysUserRepo(DBManager).GetList(ctx, SysUserDto{IdIn: ids})
	if err != nil {
		Logger(`[repository_BizApprovalFlowNode][BizApprovalFlowNodeEnrichInfo][ERROR] 批量查询用户失败: %v`, err)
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

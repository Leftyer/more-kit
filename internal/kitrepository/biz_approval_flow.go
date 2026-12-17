/** biz_approval_flow.go 审批链定义仓储 by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"context"
	"strings"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
	"github.com/LeftyerPro/more-kit/internal/kitmapper"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
)

/** BizApprovalFlow 表实体：审批流定义 by:Leftyer dt:2024-08-06 */
type BizApprovalFlow struct {
	kitutility.BaseEntity
	FlowName string `db:"flow_name" json:"flowName"`
	OrgId    string `db:"org_id"    json:"orgId"`
	BizType  int    `db:"biz_type"  json:"bizType"`
	FlowType int    `db:"flow_type"  json:"flowType"`
	Operator string `db:"operator"   json:"operator"`
}

/** BizApprovalFlowDto 查询模型：附加查询条件与操作人补齐载荷 by:Leftyer dt:2024-08-06 */
type BizApprovalFlowDto struct {
	BizApprovalFlow
	FlowNameLike string     `db:"-" json:"flowNameLike,omitempty"`
	OperatorLike string     `db:"-" json:"operatorLike,omitempty"`
	OrgIdIn      []string   `db:"-" json:"orgIdIn,omitempty"`
	OperatorIn   []string   `db:"-" json:"operatorIn,omitempty"`
	OperatorInfo SysUserDto `db:"-" json:"operatorInfo"`
}

/** BizApprovalFlowQuery 查询包装：审计字段与常用过滤字段影子声明为可选 by:Leftyer dt:2024-08-06 */
type BizApprovalFlowQuery struct {
	BizApprovalFlowDto
	kitutility.QueryAuditShadow
	FlowName string `db:"-" json:"flowName,omitempty"`
	OrgId    string `db:"-" json:"orgId,omitempty"`
	BizType  int    `db:"-" json:"bizType,omitempty"`
	FlowType int    `db:"-" json:"flowType,omitempty"`
	Operator string `db:"-" json:"operator,omitempty"`
}

/** IBizApprovalFlowRepo 审批流仓储接口 by:Leftyer dt:2024-08-06 */
type IBizApprovalFlowRepo interface {
	IBaseRepository[BizApprovalFlow, BizApprovalFlowDto]
}

/** bizApprovalFlowRepo 审批流仓储实现 by:Leftyer dt:2024-08-06 */
type bizApprovalFlowRepo struct {
	*BaseRepository[BizApprovalFlow, BizApprovalFlowDto]
}

/** BizApprovalFlowRepo 构造审批流仓储 by:Leftyer dt:2024-08-06 */
func BizApprovalFlowRepo(db kitdb.DBer) IBizApprovalFlowRepo {
	base := BaseRepo[BizApprovalFlow](db, `biz_approval_flow`, buildBizApprovalFlowWhere)
	return &bizApprovalFlowRepo{BaseRepository: base}
}

/** buildBizApprovalFlowWhere 拼 WHERE 条件与占位参数（$1,$2...） by:Leftyer dt:2024-08-06 */
func buildBizApprovalFlowWhere(dto BizApprovalFlowDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str(`flow_name`, dto.FlowName).Like(`flow_name`, dto.FlowNameLike)
	w.Str(`org_id`, dto.OrgId).In(`org_id`, dto.OrgIdIn)
	w.Int(`biz_type`, dto.BizType).Int(`flow_type`, dto.FlowType)
	w.Like(`operator`, dto.OperatorLike).In(`operator`, dto.OperatorIn).Str(`operator`, dto.Operator)
	return w.args, nil
}

/** BizApprovalFlowEnrichInfo 经用户仓储补齐审批流列表的操作人信息 by:Leftyer dt:2024-08-06 */
func BizApprovalFlowEnrichInfo(ctx context.Context, list []*BizApprovalFlowDto) {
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
		Logger(`[repository_BizApprovalFlow][BizApprovalFlowEnrichInfo][ERROR] 批量查询用户失败: %v`, err)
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

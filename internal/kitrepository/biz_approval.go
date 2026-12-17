/** biz_approval.go 审批单主体仓储 by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"context"
	"strings"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
	"github.com/LeftyerPro/more-kit/internal/kitmapper"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
)

/** BizApproval 表实体：业务审批实例 by:Leftyer dt:2024-08-06 */
type BizApproval struct {
	kitutility.BaseEntity
	BizId           string `db:"biz_id"               json:"bizId"`
	OrgId           string `db:"org_id"               json:"orgId"`
	RoleId          string `db:"role_id"              json:"roleId"`
	FlowId          string `db:"flow_id"              json:"flowId"`
	CurrentNodeId   string `db:"current_node_id"      json:"currentNodeId"`
	ApprovalType    int    `db:"approval_type"        json:"approvalType"`
	ApprovalStatus  int    `db:"approval_status"      json:"approvalStatus"`
	BizStatus       int    `db:"biz_status"           json:"bizStatus"`
	BizResultStatus int    `db:"biz_result_status"    json:"bizResultStatus"`
	Operator        string `db:"operator"             json:"operator"`
}

/** BizApprovalDto 查询模型：附加查询条件与关联补齐载荷 by:Leftyer dt:2024-08-06 */
type BizApprovalDto struct {
	BizApproval
	BizIdIn           []string   `db:"-" json:"bizIdIn,omitempty"`
	OrgIdIn           []string   `db:"-" json:"orgIdIn,omitempty"`
	FlowIdIn          []string   `db:"-" json:"flowIdIn,omitempty"`
	CurrentNodeIdIn   []string   `db:"-" json:"currentNodeIdIn,omitempty"`
	ApprovalStatusIn  []int      `db:"-" json:"approvalStatusIn,omitempty"`
	BizStatusIn       []int      `db:"-" json:"bizStatusIn,omitempty"`
	BizResultStatusIn []int      `db:"-" json:"bizResultStatusIn,omitempty"`
	BizIdLike         string     `db:"-" json:"bizIdLike,omitempty"`
	OperatorIn        []string   `db:"-" json:"operatorIn,omitempty"`
	OperatorLike      string     `db:"-" json:"operatorLike,omitempty"`
	OperatorInfo      SysUserDto `db:"-" json:"operatorInfo"`
}

/** BizApprovalQuery 查询包装：审计字段与常用过滤字段影子声明为可选，前端只传需要的条件 by:Leftyer dt:2024-08-06 */
type BizApprovalQuery struct {
	BizApprovalDto
	kitutility.QueryAuditShadow
	BizId          string `db:"-" json:"bizId,omitempty"`
	FlowId         string `db:"-" json:"flowId,omitempty"`
	CurrentNodeId  string `db:"-" json:"currentNodeId,omitempty"`
	ApprovalType   int    `db:"-" json:"approvalType,omitempty"`
	ApprovalStatus int    `db:"-" json:"approvalStatus,omitempty"`
	Operator       string `db:"-" json:"operator,omitempty"`
}

/** IBizApprovalRepo 业务审批仓储接口 by:Leftyer dt:2024-08-06 */
type IBizApprovalRepo interface {
	IBaseRepository[BizApproval, BizApprovalDto]
}

/** bizApprovalRepo 业务审批仓储实现 by:Leftyer dt:2024-08-06 */
type bizApprovalRepo struct {
	*BaseRepository[BizApproval, BizApprovalDto]
}

/** BizApprovalRepo 构造业务审批仓储 by:Leftyer dt:2024-08-06 */
func BizApprovalRepo(db kitdb.DBer) IBizApprovalRepo {
	base := BaseRepo[BizApproval](db, `biz_approval`, buildBizApprovalWhere)
	return &bizApprovalRepo{BaseRepository: base}
}

/** buildBizApprovalWhere 拼 WHERE 条件与占位参数（$1,$2...） by:Leftyer dt:2024-08-06 */
func buildBizApprovalWhere(dto BizApprovalDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str(`biz_id`, dto.BizId).In(`biz_id`, dto.BizIdIn).Like(`biz_id`, dto.BizIdLike)
	w.Str(`org_id`, dto.OrgId).In(`org_id`, dto.OrgIdIn).Str(`role_id`, dto.RoleId)
	w.Str(`flow_id`, dto.FlowId).In(`flow_id`, dto.FlowIdIn)
	w.Str(`current_node_id`, dto.CurrentNodeId).In(`current_node_id`, dto.CurrentNodeIdIn)
	w.Int(`approval_type`, dto.ApprovalType).Int(`approval_status`, dto.ApprovalStatus)
	w.InAny(`approval_status`, toAnySlice(dto.ApprovalStatusIn))
	w.Int(`biz_status`, dto.BizStatus).InAny(`biz_status`, toAnySlice(dto.BizStatusIn))
	w.Int(`biz_result_status`, dto.BizResultStatus).InAny(`biz_result_status`, toAnySlice(dto.BizResultStatusIn))
	w.Like(`operator`, dto.OperatorLike).In(`operator`, dto.OperatorIn).Str(`operator`, dto.Operator)
	return w.args, nil
}

/** BizApprovalEnrichInfo 经用户仓储补齐审批列表的操作人信息 by:Leftyer dt:2024-08-06 */
func BizApprovalEnrichInfo(ctx context.Context, list []*BizApprovalDto) {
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
		Logger(`[repository_BizApproval][BizApprovalEnrichInfo][ERROR] 批量查询用户失败: %v`, err)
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

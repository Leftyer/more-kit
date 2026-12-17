/** biz_approval_record.go 审批流转记录仓储（审计留痕） by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"context"
	"strings"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
	"github.com/LeftyerPro/more-kit/internal/kitmapper"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
)

/** BizApprovalRecord 表实体：单条审批动作记录，构成审计流水 by:Leftyer dt:2024-08-06 */
type BizApprovalRecord struct {
	kitutility.BaseEntity
	BizId           string `db:"biz_id"          json:"bizId"`
	OrgId           string `db:"org_id"          json:"orgId"`
	RoleId          string `db:"role_id"         json:"roleId"`
	NodeId          string `db:"node_id"         json:"nodeId"`
	Approvaler      string `db:"approver"        json:"approver"`
	ApprovalStatus  int    `db:"approval_status" json:"approvalStatus"`
	ApprovalAction  int    `db:"approval_action" json:"approvalAction"`
	ApprovalComment string `db:"approval_comment" json:"approvalComment"`
	DelegateToId    string `db:"delegate_to_id"  json:"delegateToId"`
	Operator        string `db:"operator"        json:"operator"`
}

/** BizApprovalRecordDto 查询模型：过滤条件、LIKE/IN 集合与操作人补齐载荷 by:Leftyer dt:2024-08-06 */
type BizApprovalRecordDto struct {
	BizApprovalRecord
	BizIdIn             []string   `db:"-" json:"bizIdIn,omitempty"`
	OrgIdIn             []string   `db:"-" json:"orgIdIn,omitempty"`
	NodeIdIn            []string   `db:"-" json:"nodeIdIn,omitempty"`
	ApprovalerIn        []string   `db:"-" json:"approverIn,omitempty"`
	ApprovalStatusIn    []int      `db:"-" json:"approvalStatusIn,omitempty"`
	BizIdLike           string     `db:"-" json:"bizIdLike,omitempty"`
	ApprovalerLike      string     `db:"-" json:"approverLike,omitempty"`
	ApprovalCommentLike string     `db:"-" json:"approvalCommentLike,omitempty"`
	OperatorIn          []string   `db:"-" json:"operatorIn,omitempty"`
	OperatorLike        string     `db:"-" json:"operatorLike,omitempty"`
	OperatorInfo        SysUserDto `db:"-" json:"operatorInfo"`
}

/** BizApprovalRecordQuery 查询包装：审计字段与常用过滤字段影子声明为可选 by:Leftyer dt:2024-08-06 */
type BizApprovalRecordQuery struct {
	BizApprovalRecordDto
	kitutility.QueryAuditShadow
	BizId          string `db:"-" json:"bizId,omitempty"`
	NodeId         string `db:"-" json:"nodeId,omitempty"`
	Approvaler     string `db:"-" json:"approver,omitempty"`
	ApprovalStatus int    `db:"-" json:"approvalStatus,omitempty"`
	ApprovalAction int    `db:"-" json:"approvalAction,omitempty"`
	Operator       string `db:"-" json:"operator,omitempty"`
}

/** IBizApprovalRecordRepo 审批记录仓储接口 by:Leftyer dt:2024-08-06 */
type IBizApprovalRecordRepo interface {
	IBaseRepository[BizApprovalRecord, BizApprovalRecordDto]
}

/** bizApprovalRecordRepo 审批记录仓储实现 by:Leftyer dt:2024-08-06 */
type bizApprovalRecordRepo struct {
	*BaseRepository[BizApprovalRecord, BizApprovalRecordDto]
}

/** BizApprovalRecordRepo 构造审批记录仓储 by:Leftyer dt:2024-08-06 */
func BizApprovalRecordRepo(db kitdb.DBer) IBizApprovalRecordRepo {
	base := BaseRepo[BizApprovalRecord](db, `biz_approval_record`, buildBizApprovalRecordWhere)
	return &bizApprovalRecordRepo{BaseRepository: base}
}

/** buildBizApprovalRecordWhere 拼 WHERE 条件与占位参数（$1,$2...） by:Leftyer dt:2024-08-06 */
func buildBizApprovalRecordWhere(dto BizApprovalRecordDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str(`biz_id`, dto.BizId).In(`biz_id`, dto.BizIdIn).Like(`biz_id`, dto.BizIdLike)
	w.Str(`org_id`, dto.OrgId).In(`org_id`, dto.OrgIdIn).Str(`role_id`, dto.RoleId)
	w.Str(`node_id`, dto.NodeId).In(`node_id`, dto.NodeIdIn)
	w.Str(`approver`, dto.Approvaler).In(`approver`, dto.ApprovalerIn).Like(`approver`, dto.ApprovalerLike)
	w.Int(`approval_status`, dto.ApprovalStatus).InAny(`approval_status`, toAnySlice(dto.ApprovalStatusIn))
	w.Int(`approval_action`, dto.ApprovalAction).Like(`approval_comment`, dto.ApprovalCommentLike)
	w.Str(`delegate_to_id`, dto.DelegateToId)
	w.Like(`operator`, dto.OperatorLike).In(`operator`, dto.OperatorIn).Str(`operator`, dto.Operator)
	return w.args, nil
}

/** BizApprovalRecordEnrichInfo 经用户仓储补齐审批记录列表的操作人信息 by:Leftyer dt:2024-08-06 */
func BizApprovalRecordEnrichInfo(ctx context.Context, list []*BizApprovalRecordDto) {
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
		Logger(`[repository_BizApprovalRecord][BizApprovalRecordEnrichInfo][ERROR] 批量查询用户失败: %v`, err)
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

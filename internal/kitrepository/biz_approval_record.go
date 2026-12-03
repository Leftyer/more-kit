/* repository_BizApprovalRecord.go Approval Audit-Trail Repository by:Leftyer dt:2026-10-13 */

package kitrepository

import (
	"context"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** Entity model for a single approval action record (audit trail) by:Leftyer dt:2026-10-13 */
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

/** DTO: query filters, LIKE/IN sets and operator join payload by:Leftyer dt:2026-10-13 */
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

/** Query wrapper (reserved for future extension) by:Leftyer dt:2026-10-13 */
type BizApprovalRecordQuery struct {
	BizApprovalRecordDto
}

/** IBizApprovalRecordRepo: approval audit-trail repository contract by:Leftyer dt:2026-10-13 */
type IBizApprovalRecordRepo interface {
	IBaseRepository[BizApprovalRecord, BizApprovalRecordDto]
}

/** bizApprovalRecordRepo: concrete implementation by:Leftyer dt:2026-10-13 */
type bizApprovalRecordRepo struct {
	*BaseRepository[BizApprovalRecord, BizApprovalRecordDto]
}

/** Constructor: instantiate a typed BizApprovalRecord repository by:Leftyer dt:2026-10-13 */
func BizApprovalRecordRepo(db kitdb.DBer) IBizApprovalRecordRepo {
	base := BaseRepo[BizApprovalRecord](db, "biz_approval_record", buildBizApprovalRecordWhere)
	return &bizApprovalRecordRepo{BaseRepository: base}
}

/** buildBizApprovalRecordWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-13 */
func buildBizApprovalRecordWhere(dto BizApprovalRecordDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str("biz_id", dto.BizId).In("biz_id", dto.BizIdIn).Like("biz_id", dto.BizIdLike)
	w.Str("org_id", dto.OrgId).In("org_id", dto.OrgIdIn).Str("role_id", dto.RoleId)
	w.Str("node_id", dto.NodeId).In("node_id", dto.NodeIdIn)
	w.Str("approver", dto.Approvaler).In("approver", dto.ApprovalerIn).Like("approver", dto.ApprovalerLike)
	w.Int("approval_status", dto.ApprovalStatus).InAny("approval_status", toAnySlice(dto.ApprovalStatusIn))
	w.Int("approval_action", dto.ApprovalAction).Like("approval_comment", dto.ApprovalCommentLike)
	w.Str("delegate_to_id", dto.DelegateToId)
	w.Like("operator", dto.OperatorLike).In("operator", dto.OperatorIn).Str("operator", dto.Operator)
	return w.args, nil
}

/** Enrich approval-audit-trail list with operator user info via SysUser lookup by:Leftyer dt:2026-10-13 */
func BizApprovalRecordEnrichInfo(ctx context.Context, list []*BizApprovalRecordDto) {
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
		Logger("[repository_BizApprovalRecord][BizApprovalRecordEnrichInfo][ERROR] 批量查询用户失败: %v", err)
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

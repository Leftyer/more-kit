/* repository_BizApprovalRecord.go 审批记录仓储 */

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
type BizApprovalRecord struct {
	kitUtility.BaseEntity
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

/** Dto模型 */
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

/** Query模型 */
type BizApprovalRecordQuery struct {
	BizApprovalRecordDto
}

/** 审批记录仓储接口 */
type IBizApprovalRecordRepo interface {
	IBaseRepository[BizApprovalRecord, BizApprovalRecordDto]
}

/** 仓储实现结构体 */
type bizApprovalRecordRepo struct {
	*BaseRepository[BizApprovalRecord, BizApprovalRecordDto]
	db kitDB.DBer
}

/** 创建仓储实例 */
func BizApprovalRecordRepo(db kitDB.DBer) IBizApprovalRecordRepo {
	base := BaseRepo[BizApprovalRecord](db, "biz_approval_record", buildBizApprovalRecordWhere)
	return &bizApprovalRecordRepo{BaseRepository: base, db: db}
}

/** 构建查询条件 */
func buildBizApprovalRecordWhere(dto BizApprovalRecordDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }

	if dto.BizId != "" {
		params = append(params, dto.BizId)
		sb.WriteString(` AND t.biz_id = `)
		sb.WriteString(next())
	}

	if len(dto.BizIdIn) > 0 {
		placeholders := make([]string, len(dto.BizIdIn))
		for i := range dto.BizIdIn {
			placeholders[i] = next()
			params = append(params, dto.BizIdIn[i])
		}
		sb.WriteString(` AND t.biz_id IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
	}

	if dto.BizIdLike != "" {
		params = append(params, "%"+dto.BizIdLike+"%")
		sb.WriteString(` AND t.biz_id LIKE `)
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

	if dto.RoleId != "" {
		params = append(params, dto.RoleId)
		sb.WriteString(` AND t.role_id = `)
		sb.WriteString(next())
	}

	if dto.NodeId != "" {
		params = append(params, dto.NodeId)
		sb.WriteString(` AND t.node_id = `)
		sb.WriteString(next())
	}

	if len(dto.NodeIdIn) > 0 {
		placeholders := make([]string, len(dto.NodeIdIn))
		for i := range dto.NodeIdIn {
			placeholders[i] = next()
			params = append(params, dto.NodeIdIn[i])
		}
		sb.WriteString(` AND t.node_id IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
	}

	if dto.Approvaler != "" {
		params = append(params, dto.Approvaler)
		sb.WriteString(` AND t.approver = `)
		sb.WriteString(next())
	}

	if len(dto.ApprovalerIn) > 0 {
		placeholders := make([]string, len(dto.ApprovalerIn))
		for i := range dto.ApprovalerIn {
			placeholders[i] = next()
			params = append(params, dto.ApprovalerIn[i])
		}
		sb.WriteString(` AND t.approver IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
	}

	if dto.ApprovalerLike != "" {
		params = append(params, "%"+dto.ApprovalerLike+"%")
		sb.WriteString(` AND t.approver LIKE `)
		sb.WriteString(next())
	}

	if dto.ApprovalStatus > 0 {
		params = append(params, dto.ApprovalStatus)
		sb.WriteString(` AND t.approval_status = `)
		sb.WriteString(next())
	}

	if len(dto.ApprovalStatusIn) > 0 {
		placeholders := make([]string, len(dto.ApprovalStatusIn))
		for i := range dto.ApprovalStatusIn {
			placeholders[i] = next()
			params = append(params, dto.ApprovalStatusIn[i])
		}
		sb.WriteString(` AND t.approval_status IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
	}

	if dto.ApprovalAction > 0 {
		params = append(params, dto.ApprovalAction)
		sb.WriteString(` AND t.approval_action = `)
		sb.WriteString(next())
	}

	if dto.ApprovalCommentLike != "" {
		params = append(params, "%"+dto.ApprovalCommentLike+"%")
		sb.WriteString(` AND t.approval_comment LIKE `)
		sb.WriteString(next())
	}

	if dto.DelegateToId != "" {
		params = append(params, dto.DelegateToId)
		sb.WriteString(` AND t.delegate_to_id = `)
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

/** 联表信息 */
func BizApprovalRecordEnrichInfo(ctx context.Context, list []*BizApprovalRecordDto) {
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
		Logger(fmt.Sprintf("[repository_BizApprovalRecord][BizApprovalRecordEnrichInfo][ERROR] 批量查询用户失败: %v", err))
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

/* repository_BizApproval.go 审批信息仓储 */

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
type BizApproval struct {
	kitUtility.BaseEntity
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

/** Dto模型 */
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

/** Query模型 */
type BizApprovalQuery struct {
	BizApprovalDto
}

/** 审批信息仓储接口 */
type IBizApprovalRepo interface {
	IBaseRepository[BizApproval, BizApprovalDto]
}

/** 仓储实现结构体 */
type bizApprovalRepo struct {
	*BaseRepository[BizApproval, BizApprovalDto]
	db kitDB.DBer
}

/** 创建仓储实例 */
func BizApprovalRepo(db kitDB.DBer) IBizApprovalRepo {
	base := BaseRepo[BizApproval](db, "biz_approval", buildBizApprovalWhere)
	return &bizApprovalRepo{BaseRepository: base, db: db}
}

/** 构建查询条件 */
func buildBizApprovalWhere(dto BizApprovalDto, sb *strings.Builder) ([]any, error) {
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

	if dto.FlowId != "" {
		params = append(params, dto.FlowId)
		sb.WriteString(` AND t.flow_id = `)
		sb.WriteString(next())
	}

	if len(dto.FlowIdIn) > 0 {
		placeholders := make([]string, len(dto.FlowIdIn))
		for i := range dto.FlowIdIn {
			placeholders[i] = next()
			params = append(params, dto.FlowIdIn[i])
		}
		sb.WriteString(` AND t.flow_id IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
	}

	if dto.CurrentNodeId != "" {
		params = append(params, dto.CurrentNodeId)
		sb.WriteString(` AND t.current_node_id = `)
		sb.WriteString(next())
	}

	if len(dto.CurrentNodeIdIn) > 0 {
		placeholders := make([]string, len(dto.CurrentNodeIdIn))
		for i := range dto.CurrentNodeIdIn {
			placeholders[i] = next()
			params = append(params, dto.CurrentNodeIdIn[i])
		}
		sb.WriteString(` AND t.current_node_id IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
	}

	if dto.ApprovalType > 0 {
		params = append(params, dto.ApprovalType)
		sb.WriteString(` AND t.approval_type = `)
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

	if dto.BizStatus > 0 {
		params = append(params, dto.BizStatus)
		sb.WriteString(` AND t.biz_status = `)
		sb.WriteString(next())
	}

	if len(dto.BizStatusIn) > 0 {
		placeholders := make([]string, len(dto.BizStatusIn))
		for i := range dto.BizStatusIn {
			placeholders[i] = next()
			params = append(params, dto.BizStatusIn[i])
		}
		sb.WriteString(` AND t.biz_status IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
	}

	if dto.BizResultStatus > 0 {
		params = append(params, dto.BizResultStatus)
		sb.WriteString(` AND t.biz_result_status = `)
		sb.WriteString(next())
	}

	if len(dto.BizResultStatusIn) > 0 {
		placeholders := make([]string, len(dto.BizResultStatusIn))
		for i := range dto.BizResultStatusIn {
			placeholders[i] = next()
			params = append(params, dto.BizResultStatusIn[i])
		}
		sb.WriteString(` AND t.biz_result_status IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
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
func BizApprovalEnrichInfo(ctx context.Context, list []*BizApprovalDto) {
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
		Logger(fmt.Sprintf("[repository_BizApproval][BizApprovalEnrichInfo][ERROR] 批量查询用户失败: %v", err))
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

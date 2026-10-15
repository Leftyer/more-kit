/*
 * repository_BizApprovalTask.go Approval Pending-Task Repository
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

/** Entity model for a pending approval task (runtime inbox item) by:Leftyer dt:2026-10-13 */
type BizApprovalTask struct {
	kitutility.BaseEntity
	ApprovalId     string `db:"approval_id"     json:"approvalId"`
	BizId          string `db:"biz_id"          json:"bizId"`
	OrgId          string `db:"org_id"          json:"orgId"`
	RoleId         string `db:"role_id"         json:"roleId"`
	NodeId         string `db:"node_id"         json:"nodeId"`
	Approvaler     string `db:"approver"        json:"approver"`
	ApprovalStatus int    `db:"approval_status" json:"approvalStatus"`
	TaskStatus     int    `db:"task_status"     json:"taskStatus"`
	TaskDoneTime   string `db:"task_done_time"  json:"taskDoneTime"`
	Operator       string `db:"operator"        json:"operator"`
}

/** DTO: query filters, task-done-time range, LIKE/IN sets and operator join payload by:Leftyer dt:2026-10-13 */
type BizApprovalTaskDto struct {
	BizApprovalTask
	ApprovalIdIn      []string   `db:"-" json:"approvalIdIn,omitempty"`
	BizIdIn           []string   `db:"-" json:"bizIdIn,omitempty"`
	NodeIdIn          []string   `db:"-" json:"nodeIdIn,omitempty"`
	ApprovalerIn      []string   `db:"-" json:"approverIn,omitempty"`
	TaskStatusIn      []int      `db:"-" json:"taskStatusIn,omitempty"`
	ApprovalStatusIn  []int      `db:"-" json:"approvalStatusIn,omitempty"`
	BeginTaskDoneTime string     `db:"-" json:"beginTaskDoneTime,omitempty"`
	EndTaskDoneTime   string     `db:"-" json:"endTaskDoneTime,omitempty"`
	BizIdLike         string     `db:"-" json:"bizIdLike,omitempty"`
	ApprovalerLike    string     `db:"-" json:"approverLike,omitempty"`
	OperatorIn        []string   `db:"-" json:"operatorIn,omitempty"`
	OperatorLike      string     `db:"-" json:"operatorLike,omitempty"`
	OperatorInfo      SysUserDto `db:"-" json:"operatorInfo"`
}

/** Query wrapper (reserved for future extension) by:Leftyer dt:2026-10-13 */
type BizApprovalTaskQuery struct {
	BizApprovalTaskDto
}

/** IBizApprovalTaskRepo: pending approval-task repository contract by:Leftyer dt:2026-10-13 */
type IBizApprovalTaskRepo interface {
	IBaseRepository[BizApprovalTask, BizApprovalTaskDto]
}

/** bizApprovalTaskRepo: concrete implementation by:Leftyer dt:2026-10-13 */
type bizApprovalTaskRepo struct {
	*BaseRepository[BizApprovalTask, BizApprovalTaskDto]
	db kitdb.DBer
}

/** Constructor: instantiate a typed BizApprovalTask repository by:Leftyer dt:2026-10-13 */
func BizApprovalTaskRepo(db kitdb.DBer) IBizApprovalTaskRepo {
	base := BaseRepo[BizApprovalTask](db, "biz_approval_task", buildBizApprovalTaskWhere)
	return &bizApprovalTaskRepo{BaseRepository: base, db: db}
}

/** buildBizApprovalTaskWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-13 */
func buildBizApprovalTaskWhere(dto BizApprovalTaskDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }

	if dto.ApprovalId != "" {
		params = append(params, dto.ApprovalId)
		sb.WriteString(` AND t.approval_id = `)
		sb.WriteString(next())
	}

	if len(dto.ApprovalIdIn) > 0 {
		placeholders := make([]string, len(dto.ApprovalIdIn))
		for i := range dto.ApprovalIdIn {
			placeholders[i] = next()
			params = append(params, dto.ApprovalIdIn[i])
		}
		sb.WriteString(` AND t.approval_id IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
	}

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

	if dto.TaskStatus > 0 {
		params = append(params, dto.TaskStatus)
		sb.WriteString(` AND t.task_status = `)
		sb.WriteString(next())
	}

	if len(dto.TaskStatusIn) > 0 {
		placeholders := make([]string, len(dto.TaskStatusIn))
		for i := range dto.TaskStatusIn {
			placeholders[i] = next()
			params = append(params, dto.TaskStatusIn[i])
		}
		sb.WriteString(` AND t.task_status IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
	}

	/* task_done_time range: reuse same BETWEEN / >= / <= skeleton as BuildWhere(ctime) by:Leftyer dt:2026-10-13 */
	if dto.BeginTaskDoneTime != "" && dto.EndTaskDoneTime != "" {
		params = append(params, dto.BeginTaskDoneTime, dto.EndTaskDoneTime)
		sb.WriteString(` AND t.task_done_time BETWEEN `)
		sb.WriteString(next())
		sb.WriteString(` AND `)
		sb.WriteString(next())
	} else {
		if dto.BeginTaskDoneTime != "" {
			params = append(params, dto.BeginTaskDoneTime)
			sb.WriteString(` AND t.task_done_time >= `)
			sb.WriteString(next())
		}
		if dto.EndTaskDoneTime != "" {
			params = append(params, dto.EndTaskDoneTime)
			sb.WriteString(` AND t.task_done_time <= `)
			sb.WriteString(next())
		}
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

/** Enrich pending-approval-task list with operator user info via SysUser lookup by:Leftyer dt:2026-10-13 */
func BizApprovalTaskEnrichInfo(ctx context.Context, list []*BizApprovalTaskDto) {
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
		Logger(fmt.Sprintf("[repository_BizApprovalTask][BizApprovalTaskEnrichInfo][ERROR] 批量查询用户失败: %v", err))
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

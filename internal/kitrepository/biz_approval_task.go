/* repository_BizApprovalTask.go Approval Pending-Task Repository by:Leftyer dt:2026-10-13 */

package kitrepository

import (
	"context"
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
}

/** Constructor: instantiate a typed BizApprovalTask repository by:Leftyer dt:2026-10-13 */
func BizApprovalTaskRepo(db kitdb.DBer) IBizApprovalTaskRepo {
	base := BaseRepo[BizApprovalTask](db, "biz_approval_task", buildBizApprovalTaskWhere)
	return &bizApprovalTaskRepo{BaseRepository: base}
}

/** buildBizApprovalTaskWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-13 */
func buildBizApprovalTaskWhere(dto BizApprovalTaskDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str("approval_id", dto.ApprovalId).In("approval_id", dto.ApprovalIdIn)
	w.Str("biz_id", dto.BizId).In("biz_id", dto.BizIdIn).Like("biz_id", dto.BizIdLike)
	w.Str("org_id", dto.OrgId).Str("role_id", dto.RoleId)
	w.Str("node_id", dto.NodeId).In("node_id", dto.NodeIdIn)
	w.Str("approver", dto.Approvaler).In("approver", dto.ApprovalerIn).Like("approver", dto.ApprovalerLike)
	w.Int("approval_status", dto.ApprovalStatus).InAny("approval_status", toAnySlice(dto.ApprovalStatusIn))
	w.Int("task_status", dto.TaskStatus).InAny("task_status", toAnySlice(dto.TaskStatusIn))
	w.Between("task_done_time", dto.BeginTaskDoneTime, dto.EndTaskDoneTime)
	w.Like("operator", dto.OperatorLike).In("operator", dto.OperatorIn).Str("operator", dto.Operator)
	return w.args, nil
}

/** Enrich pending-approval-task list with operator user info via SysUser lookup by:Leftyer dt:2026-10-13 */
func BizApprovalTaskEnrichInfo(ctx context.Context, list []*BizApprovalTaskDto) {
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
		Logger("[repository_BizApprovalTask][BizApprovalTaskEnrichInfo][ERROR] 批量查询用户失败: %v", err)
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

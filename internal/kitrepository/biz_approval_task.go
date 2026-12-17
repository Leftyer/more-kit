/** biz_approval_task.go 审批待办任务仓储 by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"context"
	"strings"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
	"github.com/LeftyerPro/more-kit/internal/kitmapper"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
)

/** BizApprovalTask 表实体：待办审批任务，即运行时收件箱条目 by:Leftyer dt:2024-08-06 */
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

/** BizApprovalTaskDto 查询模型：过滤条件、办结时间区间、LIKE/IN 集合与操作人补齐载荷 by:Leftyer dt:2024-08-06 */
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

/** BizApprovalTaskQuery 查询包装：审计字段与常用过滤字段影子声明为可选 by:Leftyer dt:2024-08-06 */
type BizApprovalTaskQuery struct {
	BizApprovalTaskDto
	kitutility.QueryAuditShadow
	ApprovalId     string `db:"-" json:"approvalId,omitempty"`
	BizId          string `db:"-" json:"bizId,omitempty"`
	NodeId         string `db:"-" json:"nodeId,omitempty"`
	Approvaler     string `db:"-" json:"approver,omitempty"`
	ApprovalStatus int    `db:"-" json:"approvalStatus,omitempty"`
	TaskStatus     int    `db:"-" json:"taskStatus,omitempty"`
	Operator       string `db:"-" json:"operator,omitempty"`
}

/** IBizApprovalTaskRepo 审批待办仓储接口 by:Leftyer dt:2024-08-06 */
type IBizApprovalTaskRepo interface {
	IBaseRepository[BizApprovalTask, BizApprovalTaskDto]
}

/** bizApprovalTaskRepo 审批待办仓储实现 by:Leftyer dt:2024-08-06 */
type bizApprovalTaskRepo struct {
	*BaseRepository[BizApprovalTask, BizApprovalTaskDto]
}

/** BizApprovalTaskRepo 构造审批待办仓储 by:Leftyer dt:2024-08-06 */
func BizApprovalTaskRepo(db kitdb.DBer) IBizApprovalTaskRepo {
	base := BaseRepo[BizApprovalTask](db, `biz_approval_task`, buildBizApprovalTaskWhere)
	return &bizApprovalTaskRepo{BaseRepository: base}
}

/** buildBizApprovalTaskWhere 拼 WHERE 条件与占位参数（$1,$2...） by:Leftyer dt:2024-08-06 */
func buildBizApprovalTaskWhere(dto BizApprovalTaskDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str(`approval_id`, dto.ApprovalId).In(`approval_id`, dto.ApprovalIdIn)
	w.Str(`biz_id`, dto.BizId).In(`biz_id`, dto.BizIdIn).Like(`biz_id`, dto.BizIdLike)
	w.Str(`org_id`, dto.OrgId).Str(`role_id`, dto.RoleId)
	w.Str(`node_id`, dto.NodeId).In(`node_id`, dto.NodeIdIn)
	w.Str(`approver`, dto.Approvaler).In(`approver`, dto.ApprovalerIn).Like(`approver`, dto.ApprovalerLike)
	w.Int(`approval_status`, dto.ApprovalStatus).InAny(`approval_status`, toAnySlice(dto.ApprovalStatusIn))
	w.Int(`task_status`, dto.TaskStatus).InAny(`task_status`, toAnySlice(dto.TaskStatusIn))
	w.Between(`task_done_time`, dto.BeginTaskDoneTime, dto.EndTaskDoneTime)
	w.Like(`operator`, dto.OperatorLike).In(`operator`, dto.OperatorIn).Str(`operator`, dto.Operator)
	return w.args, nil
}

/** BizApprovalTaskEnrichInfo 经用户仓储补齐待办列表的操作人信息 by:Leftyer dt:2024-08-06 */
func BizApprovalTaskEnrichInfo(ctx context.Context, list []*BizApprovalTaskDto) {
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
		Logger(`[repository_BizApprovalTask][BizApprovalTaskEnrichInfo][ERROR] 批量查询用户失败: %v`, err)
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

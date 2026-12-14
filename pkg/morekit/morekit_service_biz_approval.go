/** morekit_service_biz_approval.go 业务审批实例服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** BizApprovalService 审批实例域服务 by:Leftyer dt:2024-08-06 */
type BizApprovalService struct{}

/** ManBizApprovalService 构造函数 by:Leftyer dt:2024-08-06 */
func ManBizApprovalService() *BizApprovalService {
	return &BizApprovalService{}
}

/** GetBizApprovalSingle 单条查询，查完由 BizApprovalEnrichInfo 补关联信息 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalService) GetBizApprovalSingle(ctx context.Context, query kitrepository.BizApprovalQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), query, `审批信息`,
		func(items []*kitrepository.BizApprovalDto) { kitrepository.BizApprovalEnrichInfo(ctx, items) })
}

/** GetBizApprovalList 全量列表，附关联信息 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalService) GetBizApprovalList(ctx context.Context, query kitrepository.BizApprovalQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), query, `审批信息`, ``, ``,
		func(items []*kitrepository.BizApprovalDto) { kitrepository.BizApprovalEnrichInfo(ctx, items) })
}

/** GetBizApprovalCount 只查总数 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalService) GetBizApprovalCount(ctx context.Context, query kitrepository.BizApprovalQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), query, `审批信息`)
}

/** GetBizApprovalPage 分页列表，附关联信息 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalService) GetBizApprovalPage(ctx context.Context, query kitrepository.BizApprovalQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), query, `审批信息`,
		func(items []*kitrepository.BizApprovalDto) { kitrepository.BizApprovalEnrichInfo(ctx, items) })
}

/** AddBizApproval 新增审批：业务号与流程号组合唯一，操作人自动写入 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalService) AddBizApproval(ctx context.Context, dto kitrepository.BizApprovalDto) kitutility.APIResult {
	if dto.BizId == `` {
		return fail(`业务ID不能为空`)
	}
	if dto.FlowId == `` {
		return fail(`审批链ID不能为空`)
	}
	if dto.ApprovalType <= 0 {
		return fail(`审批类型不能为空`)
	}

	repo := kitrepository.BizApprovalRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.BizApprovalDto{BizId: dto.BizId, FlowId: dto.FlowId})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	if len(list) > 0 {
		return fail(`该业务下同一审批链已存在审批信息，不能重复添加`)
	}

	approval := kitmapper.MapperSingle[kitrepository.BizApprovalDto, *kitrepository.BizApproval](dto)
	approval.Operator = kitrepository.CurrentOperatorID(ctx)
	if err := repo.Add(ctx, approval); err != nil {
		return fail(`新增审批信息失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.BizApproval, kitrepository.BizApprovalDto](approval)}
}

/** EditBizApproval 编辑审批：7 个维度零值回填（含业务号、流程号），查重排除自身 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalService) EditBizApproval(ctx context.Context, dto kitrepository.BizApprovalDto) kitutility.APIResult {
	if dto.Id == `` {
		return fail(`审批信息ID不能为空`)
	}

	repo := kitrepository.BizApprovalRepo(kitrepository.DBManager)
	oldApproval, err := repo.GetSingle(ctx, kitrepository.BizApprovalDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该审批信息`)
		}
		return fail(`查询审批信息失败：` + err.Error())
	}

	if dto.BizId == `` {
		dto.BizId = oldApproval.BizId
	}
	if dto.FlowId == `` {
		dto.FlowId = oldApproval.FlowId
	}
	if dto.ApprovalType == 0 {
		dto.ApprovalType = oldApproval.ApprovalType
	}
	if dto.ApprovalStatus == 0 {
		dto.ApprovalStatus = oldApproval.ApprovalStatus
	}
	if dto.BizStatus == 0 {
		dto.BizStatus = oldApproval.BizStatus
	}
	if dto.BizResultStatus == 0 {
		dto.BizResultStatus = oldApproval.BizResultStatus
	}
	if dto.CurrentNodeId == `` {
		dto.CurrentNodeId = oldApproval.CurrentNodeId
	}
	if dto.Operator == `` {
		dto.Operator = oldApproval.Operator
	}

	/** 回填后键值恒等于旧记录，故查重必须无条件执行并排除自身 by:Leftyer dt:2024-08-06 */
	list, err := repo.GetList(ctx, kitrepository.BizApprovalDto{BizId: dto.BizId, FlowId: dto.FlowId})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	for _, e := range list {
		if e.Id != dto.Id {
			return fail(`该业务下同一审批链已存在审批信息，不能重复添加`)
		}
	}

	approval := kitmapper.MapperSingle[kitrepository.BizApprovalDto, *kitrepository.BizApproval](dto)
	if err := repo.Edit(ctx, approval); err != nil {
		return fail(`编辑审批信息失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.BizApproval, kitrepository.BizApprovalDto](approval)}
}

/** RemoveBizApproval 软删除 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalService) RemoveBizApproval(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), id, `审批信息`)
}

/** BatchRemoveBizApproval 批量软删除 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalService) BatchRemoveBizApproval(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), ids, `审批信息`)
}

/** 审批运行时取值：approval_status 与 biz_status/biz_result_status 共用同一套语义 by:Leftyer dt:2024-08-06 */
const (
	approvalStatusRunning   = 1 /** 审批中 */
	approvalStatusPass      = 2 /** 通过 */
	approvalStatusReject    = 3 /** 拒绝 */
	approvalStatusWithdrawn = 4 /** 撤销 */

	taskStatusTodo = 1 /** 待办 */
	taskStatusDone = 2 /** 已办 */

	approvalActionSubmit   = 1 /** 提交 */
	approvalActionAgree    = 2 /** 同意 */
	approvalActionReject   = 3 /** 拒绝 */
	approvalActionWithdraw = 4 /** 撤销 */

	approvalTimeLayout = `2006-01-02 15:04:05`
)

/** approvalBlocked 开关关闭时直接拒绝，避免落到「表不存在」的底层错误 by:Leftyer dt:2024-08-06 */
func approvalBlocked() (kitutility.APIResult, bool) {
	if ApprovalEnabled() {
		return kitutility.APIResult{}, false
	}
	return fail(`审批功能未启用`), true
}

/** SubmitBizApproval 业务提交后按业务类型取审批链，生成实例与首节点待办；同一业务重复提交被拒 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalService) SubmitBizApproval(ctx context.Context, bizId string, approvalType int) kitutility.APIResult {
	if res, blocked := approvalBlocked(); blocked {
		return res
	}
	if bizId == `` {
		return fail(`业务ID不能为空`)
	}
	if approvalType <= 0 {
		return fail(`业务类型不能为空`)
	}
	flows, err := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager).GetList(ctx, kitrepository.BizApprovalFlowDto{BizType: approvalType})
	if err != nil {
		return fail(`查询审批链失败：` + err.Error())
	}
	if len(flows) == 0 {
		return fail(`当前业务类型尚未配置审批链`)
	}
	flow := flows[0]
	node, approvers, err := firstApproveNode(ctx, kitrepository.DBManager, flow.Id)
	if err != nil {
		return fail(err.Error())
	}
	if node == nil {
		return fail(`该审批链尚未配置有效的审批节点`)
	}

	operator := kitrepository.CurrentOperatorID(ctx)
	orgId, roleId := currentUserScope(ctx, operator)
	approvalId := ``
	err = kitdb.Transact(ctx, kitrepository.DBManager, func(tx kitdb.DBer) error {
		approvalRepo := kitrepository.BizApprovalRepo(tx)
		exist, listErr := approvalRepo.GetList(ctx, kitrepository.BizApprovalDto{BizId: bizId, FlowId: flow.Id})
		if listErr != nil {
			return fmt.Errorf(`校验重复提交失败: %w`, listErr)
		}
		for _, e := range exist {
			if e.ApprovalStatus == approvalStatusRunning {
				return fmt.Errorf(`该业务已提交审批，请勿重复提交`)
			}
			if e.ApprovalStatus == approvalStatusPass {
				return fmt.Errorf(`该业务已审批通过`)
			}
		}
		approval := &kitrepository.BizApproval{
			BizId: bizId, OrgId: orgId, RoleId: roleId, FlowId: flow.Id, CurrentNodeId: node.Id,
			ApprovalType: approvalType, ApprovalStatus: approvalStatusRunning, BizStatus: approvalStatusRunning, Operator: operator,
		}
		if err := approvalRepo.Add(ctx, approval); err != nil {
			return fmt.Errorf(`创建审批实例失败: %w`, err)
		}
		approvalId = approval.Id
		taskRepo := kitrepository.BizApprovalTaskRepo(tx)
		for _, uid := range approvers {
			task := &kitrepository.BizApprovalTask{
				ApprovalId: approval.Id, BizId: bizId, OrgId: orgId, RoleId: roleId, NodeId: node.Id,
				Approvaler: uid, ApprovalStatus: approvalStatusRunning, TaskStatus: taskStatusTodo, Operator: operator,
			}
			if err := taskRepo.Add(ctx, task); err != nil {
				return fmt.Errorf(`生成审批待办失败: %w`, err)
			}
		}
		record := &kitrepository.BizApprovalRecord{
			BizId: bizId, OrgId: orgId, RoleId: roleId, NodeId: node.Id, Approvaler: operator,
			ApprovalStatus: approvalStatusRunning, ApprovalAction: approvalActionSubmit, ApprovalComment: `提交审批`, Operator: operator,
		}
		if err := kitrepository.BizApprovalRecordRepo(tx).Add(ctx, record); err != nil {
			return fmt.Errorf(`写入审批记录失败: %w`, err)
		}
		return nil
	})
	if err != nil {
		return fail(err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: `已提交审批`, Data: map[string]any{`approvalId`: approvalId, `flowName`: flow.FlowName}}
}

/** ApproveBizApprovalTask 处理一条待办：留痕后判定同节点是否还有待办，无则流转下一节点或整体通过 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalService) ApproveBizApprovalTask(ctx context.Context, taskId string, agree bool, comment string) kitutility.APIResult {
	if res, blocked := approvalBlocked(); blocked {
		return res
	}
	if taskId == `` {
		return fail(`审批任务ID不能为空`)
	}
	task, err := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.BizApprovalTaskDto{Id: taskId})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该审批任务`)
		}
		return fail(`查询审批任务失败：` + err.Error())
	}
	if task.TaskStatus != taskStatusTodo {
		return fail(`该审批任务已处理`)
	}
	operator := kitrepository.CurrentOperatorID(ctx)
	if operator == `` {
		return fail(`未获取到当前登录用户`)
	}
	if task.Approvaler != operator && !operatorIsRoot(ctx, operator) {
		return fail(`当前账号不是该节点的审批人，无权处理`)
	}
	approval, err := kitrepository.BizApprovalRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.BizApprovalDto{Id: task.ApprovalId})
	if err != nil {
		return fail(`查询审批实例失败：` + err.Error())
	}
	if approval.ApprovalStatus != approvalStatusRunning {
		return fail(`该审批已结束，无需处理`)
	}
	if err := advanceApproval(ctx, approval, task, agree, comment, operator); err != nil {
		return fail(err.Error())
	}
	if agree {
		return kitutility.APIResult{Code: 1, Message: `审批已通过`}
	}
	return kitutility.APIResult{Code: 1, Message: `已驳回`}
}

/** WithdrawBizApproval 提交人撤回审批：实例置撤销、关闭全部待办并留痕，仅本人或管理角色可撤 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalService) WithdrawBizApproval(ctx context.Context, bizId, comment string) kitutility.APIResult {
	if res, blocked := approvalBlocked(); blocked {
		return res
	}
	if bizId == `` {
		return fail(`业务ID不能为空`)
	}
	list, err := kitrepository.BizApprovalRepo(kitrepository.DBManager).GetList(ctx, kitrepository.BizApprovalDto{BizId: bizId})
	if err != nil {
		return fail(`查询审批实例失败：` + err.Error())
	}
	var approval *kitrepository.BizApproval
	for _, a := range list {
		if a.ApprovalStatus == approvalStatusRunning {
			approval = a
			break
		}
	}
	if approval == nil {
		return fail(`该业务没有进行中的审批`)
	}
	operator := kitrepository.CurrentOperatorID(ctx)
	if approval.Operator != operator && !operatorIsRoot(ctx, operator) {
		return fail(`只有提交人本人可以撤回审批`)
	}
	err = kitdb.Transact(ctx, kitrepository.DBManager, func(tx kitdb.DBer) error {
		approval.ApprovalStatus, approval.BizStatus, approval.BizResultStatus = approvalStatusWithdrawn, approvalStatusWithdrawn, approvalStatusWithdrawn
		if err := kitrepository.BizApprovalRepo(tx).Edit(ctx, approval); err != nil {
			return fmt.Errorf(`更新审批实例失败: %w`, err)
		}
		if err := closeNodeTasks(ctx, kitrepository.BizApprovalTaskRepo(tx), approval.Id, ``, approvalStatusWithdrawn, operator); err != nil {
			return err
		}
		record := &kitrepository.BizApprovalRecord{
			BizId: approval.BizId, OrgId: approval.OrgId, RoleId: approval.RoleId, NodeId: approval.CurrentNodeId,
			Approvaler: operator, ApprovalStatus: approvalStatusWithdrawn, ApprovalAction: approvalActionWithdraw,
			ApprovalComment: comment, Operator: operator,
		}
		return kitrepository.BizApprovalRecordRepo(tx).Add(ctx, record)
	})
	if err != nil {
		return fail(err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: `审批已撤回`}
}

/** GetMyApprovalTaskPage 我的待办/已办分页：审批人强制为当前账号，前端只需给出状态 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalService) GetMyApprovalTaskPage(ctx context.Context, query kitrepository.BizApprovalTaskQuery) kitutility.APIResult {
	if res, blocked := approvalBlocked(); blocked {
		return res
	}
	operator := kitrepository.CurrentOperatorID(ctx)
	if operator == `` {
		return fail(`未获取到当前登录用户`)
	}
	query.Approvaler = operator
	if query.TaskStatus == 0 {
		query.TaskStatus = taskStatusTodo
	}
	return kitrepository.CrudGetPage(ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), query, `审批任务`,
		func(items []*kitrepository.BizApprovalTaskDto) { kitrepository.BizApprovalTaskEnrichInfo(ctx, items) })
}

/** GetBizApprovalProgress 按业务号取审批全貌：实例、流程节点、待办与流转记录 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalService) GetBizApprovalProgress(ctx context.Context, bizId string) kitutility.APIResult {
	if res, blocked := approvalBlocked(); blocked {
		return res
	}
	if bizId == `` {
		return fail(`业务ID不能为空`)
	}
	approvals, err := kitrepository.BizApprovalRepo(kitrepository.DBManager).GetList(ctx, kitrepository.BizApprovalDto{BizId: bizId})
	if err != nil {
		return fail(`查询审批实例失败：` + err.Error())
	}
	var approval *kitrepository.BizApproval
	if len(approvals) > 0 {
		approval = approvals[0]
		for _, a := range approvals {
			if a.ApprovalStatus == approvalStatusRunning {
				approval = a
				break
			}
		}
	}
	tasks, err := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager).GetList(ctx, kitrepository.BizApprovalTaskDto{BizId: bizId})
	if err != nil {
		return fail(`查询审批任务失败：` + err.Error())
	}
	records, err := kitrepository.BizApprovalRecordRepo(kitrepository.DBManager).GetList(ctx, kitrepository.BizApprovalRecordDto{BizId: bizId})
	if err != nil {
		return fail(`查询审批记录失败：` + err.Error())
	}
	nodes := make([]*kitrepository.BizApprovalFlowNode, 0)
	if approval != nil {
		nodes, err = kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager).GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: approval.FlowId})
		if err != nil {
			return fail(`查询审批节点失败：` + err.Error())
		}
		slices.SortFunc(nodes, func(a, b *kitrepository.BizApprovalFlowNode) int { return cmp.Compare(a.SortOrder, b.SortOrder) })
	}
	return kitutility.APIResult{Code: 1, Message: msgFetchOK, Data: map[string]any{
		`approval`: approval, `tasks`: tasks, `records`: records, `nodes`: nodes,
	}}
}

/** advanceApproval 单条任务的处理事务：更新任务、留痕、驳回即终结，同意则看同节点余量再决定推进或通过 by:Leftyer dt:2024-08-06 */
func advanceApproval(ctx context.Context, approval *kitrepository.BizApproval, task *kitrepository.BizApprovalTask, agree bool, comment, operator string) error {
	return kitdb.Transact(ctx, kitrepository.DBManager, func(tx kitdb.DBer) error {
		taskRepo := kitrepository.BizApprovalTaskRepo(tx)
		task.TaskStatus, task.TaskDoneTime, task.Operator = taskStatusDone, time.Now().Format(approvalTimeLayout), operator
		task.ApprovalStatus = approvalStatusReject
		if agree {
			task.ApprovalStatus = approvalStatusPass
		}
		if err := taskRepo.Edit(ctx, task); err != nil {
			return fmt.Errorf(`更新审批任务失败: %w`, err)
		}

		record := &kitrepository.BizApprovalRecord{
			BizId: task.BizId, OrgId: task.OrgId, RoleId: task.RoleId, NodeId: task.NodeId, Approvaler: operator,
			ApprovalStatus: task.ApprovalStatus, ApprovalAction: approvalActionReject, ApprovalComment: comment, Operator: operator,
		}
		if agree {
			record.ApprovalAction = approvalActionAgree
		}
		if err := kitrepository.BizApprovalRecordRepo(tx).Add(ctx, record); err != nil {
			return fmt.Errorf(`写入审批记录失败: %w`, err)
		}

		approvalRepo := kitrepository.BizApprovalRepo(tx)
		if !agree {
			approval.ApprovalStatus, approval.BizStatus, approval.BizResultStatus = approvalStatusReject, approvalStatusReject, approvalStatusReject
			if err := closeNodeTasks(ctx, taskRepo, approval.Id, task.NodeId, approvalStatusReject, operator); err != nil {
				return err
			}
			return approvalRepo.Edit(ctx, approval)
		}

		todo, err := taskRepo.GetCount(ctx, kitrepository.BizApprovalTaskDto{ApprovalId: approval.Id, NodeId: task.NodeId, TaskStatus: taskStatusTodo})
		if err != nil {
			return fmt.Errorf(`查询同节点待办失败: %w`, err)
		}
		if todo > 0 {
			return nil
		}

		next, approvers, err := nextApproveNode(ctx, tx, approval)
		if err != nil {
			return err
		}
		if next == nil {
			approval.ApprovalStatus, approval.BizStatus, approval.BizResultStatus = approvalStatusPass, approvalStatusPass, approvalStatusPass
			return approvalRepo.Edit(ctx, approval)
		}
		approval.CurrentNodeId = next.Id
		if err := approvalRepo.Edit(ctx, approval); err != nil {
			return fmt.Errorf(`推进审批节点失败: %w`, err)
		}
		for _, uid := range approvers {
			task := &kitrepository.BizApprovalTask{
				ApprovalId: approval.Id, BizId: approval.BizId, OrgId: approval.OrgId, RoleId: approval.RoleId, NodeId: next.Id,
				Approvaler: uid, ApprovalStatus: approvalStatusRunning, TaskStatus: taskStatusTodo, Operator: operator,
			}
			if err := taskRepo.Add(ctx, task); err != nil {
				return fmt.Errorf(`生成下一节点待办失败: %w`, err)
			}
		}
		return nil
	})
}

/** closeNodeTasks 关闭同节点剩余待办；nodeId 为空表示整个实例的待办全部关闭 by:Leftyer dt:2024-08-06 */
func closeNodeTasks(ctx context.Context, repo kitrepository.IBizApprovalTaskRepo, approvalId, nodeId string, status int, operator string) error {
	list, err := repo.GetList(ctx, kitrepository.BizApprovalTaskDto{ApprovalId: approvalId, NodeId: nodeId, TaskStatus: taskStatusTodo})
	if err != nil {
		return fmt.Errorf(`查询剩余待办失败: %w`, err)
	}
	now := time.Now().Format(approvalTimeLayout)
	for _, t := range list {
		t.TaskStatus, t.ApprovalStatus, t.TaskDoneTime, t.Operator = taskStatusDone, status, now, operator
		if err := repo.Edit(ctx, t); err != nil {
			return fmt.Errorf(`关闭剩余待办失败: %w`, err)
		}
	}
	return nil
}

/** firstApproveNode 取排序最靠前的审批节点及其审批人，没有有效节点返回 nil by:Leftyer dt:2024-08-06 */
func firstApproveNode(ctx context.Context, db kitdb.DBer, flowId string) (*kitrepository.BizApprovalFlowNode, []string, error) {
	nodes, err := kitrepository.BizApprovalFlowNodeRepo(db).GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId})
	if err != nil {
		return nil, nil, fmt.Errorf(`查询审批节点失败: %w`, err)
	}
	slices.SortFunc(nodes, func(a, b *kitrepository.BizApprovalFlowNode) int { return cmp.Compare(a.SortOrder, b.SortOrder) })
	for _, n := range nodes {
		if n.NodeType != nodeTypeApprove {
			continue
		}
		approvers, err := resolveNodeApprovers(ctx, db, n)
		if err != nil {
			return nil, nil, err
		}
		if len(approvers) > 0 {
			return n, approvers, nil
		}
	}
	return nil, nil, nil
}

/** nextApproveNode 取当前节点之后最近一个能解析出审批人的审批节点；返回 nil 表示流转结束 by:Leftyer dt:2024-08-06 */
func nextApproveNode(ctx context.Context, db kitdb.DBer, approval *kitrepository.BizApproval) (*kitrepository.BizApprovalFlowNode, []string, error) {
	nodes, err := kitrepository.BizApprovalFlowNodeRepo(db).GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: approval.FlowId})
	if err != nil {
		return nil, nil, fmt.Errorf(`查询审批节点失败: %w`, err)
	}
	order := 0
	for _, n := range nodes {
		if n.Id == approval.CurrentNodeId {
			order = n.SortOrder
			break
		}
	}
	slices.SortFunc(nodes, func(a, b *kitrepository.BizApprovalFlowNode) int { return cmp.Compare(a.SortOrder, b.SortOrder) })
	for _, n := range nodes {
		if n.SortOrder <= order || n.NodeType != nodeTypeApprove {
			continue
		}
		approvers, err := resolveNodeApprovers(ctx, db, n)
		if err != nil {
			return nil, nil, err
		}
		if len(approvers) > 0 {
			return n, approvers, nil
		}
	}
	return nil, nil, nil
}

/** resolveNodeApprovers 按节点审批方式展开审批人：1 组织、2 人员、3 混合、0（历史数据）两侧合并 by:Leftyer dt:2024-08-06 */
func resolveNodeApprovers(ctx context.Context, db kitdb.DBer, node *kitrepository.BizApprovalFlowNode) ([]string, error) {
	seen := make(map[string]bool)
	out := make([]string, 0)
	add := func(id string) {
		if id != `` && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if node.OrgIds != `` && node.ApproverType != approverTypeUser {
		rels, err := kitrepository.SysUserOrgRoleRepo(db).GetList(ctx, kitrepository.SysUserOrgRoleDto{OrgIdIn: splitApproverIds(node.OrgIds)})
		if err != nil {
			return nil, fmt.Errorf(`展开组织审批人失败: %w`, err)
		}
		for _, r := range rels {
			add(r.UserId)
		}
	}
	if node.UserIds != `` && node.ApproverType != approverTypeOrg {
		for _, id := range splitApproverIds(node.UserIds) {
			add(id)
		}
	}
	return out, nil
}

/** splitApproverIds 逗号分隔的 id 串转切片，去空格去空项 by:Leftyer dt:2024-08-06 */
func splitApproverIds(s string) []string {
	parts := strings.Split(s, `,`)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != `` {
			out = append(out, p)
		}
	}
	return out
}

/** currentUserScope 取当前操作人首个绑定的组织与角色，作为审批单归属 by:Leftyer dt:2024-08-06 */
func currentUserScope(ctx context.Context, userId string) (string, string) {
	if userId == `` {
		return ``, ``
	}
	rels, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil || len(rels) == 0 {
		return ``, ``
	}
	return rels[0].OrgId, rels[0].RoleId
}

/** operatorIsRoot 判断操作人是否管理角色，用于放行代审与撤回 by:Leftyer dt:2024-08-06 */
func operatorIsRoot(ctx context.Context, userId string) bool {
	if userId == `` {
		return false
	}
	rels, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil || len(rels) == 0 {
		return false
	}
	roleIds := make([]string, 0, len(rels))
	for _, r := range rels {
		roleIds = append(roleIds, r.RoleId)
	}
	return isRoot(ctx, roleIds)
}

/** morekit_service_biz_approval_task.go 审批待办任务服务门面 by:Leftyer dt:2024-08-06 */

/** BizApprovalTaskService 审批待办任务服务 by:Leftyer dt:2024-08-06 */
type BizApprovalTaskService struct{}

/** ManBizApprovalTaskService 构造函数 by:Leftyer dt:2024-08-06 */
func ManBizApprovalTaskService() *BizApprovalTaskService {
	return &BizApprovalTaskService{}
}

/** GetBizApprovalTaskSingle 单条查询 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalTaskService) GetBizApprovalTaskSingle(ctx context.Context, query kitrepository.BizApprovalTaskQuery) kitutility.APIResult {
	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	return kitrepository.CrudGetSingle(ctx, repo, query, entityApprovalTask,
		func(items []*kitrepository.BizApprovalTaskDto) { kitrepository.BizApprovalTaskEnrichInfo(ctx, items) })
}

/** GetBizApprovalTaskList 列表查询 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalTaskService) GetBizApprovalTaskList(ctx context.Context, query kitrepository.BizApprovalTaskQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(
		ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), query, entityApprovalTask, ``, ``,
		func(items []*kitrepository.BizApprovalTaskDto) { kitrepository.BizApprovalTaskEnrichInfo(ctx, items) },
	)
}

/** GetBizApprovalTaskCount 只查总数 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalTaskService) GetBizApprovalTaskCount(ctx context.Context, query kitrepository.BizApprovalTaskQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), query, entityApprovalTask)
}

/** GetBizApprovalTaskPage 分页查询 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalTaskService) GetBizApprovalTaskPage(ctx context.Context, query kitrepository.BizApprovalTaskQuery) kitutility.APIResult {
	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	return kitrepository.CrudGetPage(ctx, repo, query, entityApprovalTask,
		func(items []*kitrepository.BizApprovalTaskDto) { kitrepository.BizApprovalTaskEnrichInfo(ctx, items) })
}

/** AddBizApprovalTask 新增待办：按审批号、节点号、审批人查重 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalTaskService) AddBizApprovalTask(ctx context.Context, dto kitrepository.BizApprovalTaskDto) kitutility.APIResult {
	if dto.ApprovalId == `` {
		return fail(`审批信息ID不能为空`)
	}
	if dto.NodeId == `` {
		return fail(`节点ID不能为空`)
	}
	if dto.Approvaler == `` {
		return fail(`审批人不能为空`)
	}

	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.BizApprovalTaskDto{ApprovalId: dto.ApprovalId, NodeId: dto.NodeId, Approvaler: dto.Approvaler})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	if len(list) > 0 {
		return fail(`该审批信息下同一节点同一审批人的任务已存在，不能重复添加`)
	}

	task := kitmapper.MapperSingle[kitrepository.BizApprovalTaskDto, *kitrepository.BizApprovalTask](dto)
	task.Operator = kitrepository.CurrentOperatorID(ctx)
	if err := repo.Add(ctx, task); err != nil {
		return fail(`新增审批任务失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.BizApprovalTask, kitrepository.BizApprovalTaskDto](task)}
}

/** EditBizApprovalTask 编辑待办：7 个维度零值回填（含审批号、节点号、审批人），查重排除自身 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalTaskService) EditBizApprovalTask(ctx context.Context, dto kitrepository.BizApprovalTaskDto) kitutility.APIResult {
	if dto.Id == `` {
		return fail(`任务ID不能为空`)
	}

	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	oldTask, err := repo.GetSingle(ctx, kitrepository.BizApprovalTaskDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该审批任务`)
		}
		return fail(`查询审批任务失败：` + err.Error())
	}

	if dto.ApprovalId == `` {
		dto.ApprovalId = oldTask.ApprovalId
	}
	if dto.NodeId == `` {
		dto.NodeId = oldTask.NodeId
	}
	if dto.Approvaler == `` {
		dto.Approvaler = oldTask.Approvaler
	}
	if dto.ApprovalStatus == 0 {
		dto.ApprovalStatus = oldTask.ApprovalStatus
	}
	if dto.TaskStatus == 0 {
		dto.TaskStatus = oldTask.TaskStatus
	}
	if dto.TaskDoneTime == `` {
		dto.TaskDoneTime = oldTask.TaskDoneTime
	}
	if dto.Operator == `` {
		dto.Operator = oldTask.Operator
	}

	list, err := repo.GetList(ctx, kitrepository.BizApprovalTaskDto{ApprovalId: dto.ApprovalId, NodeId: dto.NodeId, Approvaler: dto.Approvaler})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	for _, e := range list {
		if e.Id != dto.Id {
			return fail(`该审批信息下同一节点同一审批人的任务已存在，不能重复添加`)
		}
	}

	task := kitmapper.MapperSingle[kitrepository.BizApprovalTaskDto, *kitrepository.BizApprovalTask](dto)
	if err := repo.Edit(ctx, task); err != nil {
		return fail(`编辑审批任务失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.BizApprovalTask, kitrepository.BizApprovalTaskDto](task)}
}

/** RemoveBizApprovalTask 软删除 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalTaskService) RemoveBizApprovalTask(ctx context.Context, id string) kitutility.APIResult {
	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	return kitrepository.CrudRemove(ctx, repo, id, entityApprovalTask)
}

/** BatchRemoveBizApprovalTask 批量软删除 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalTaskService) BatchRemoveBizApprovalTask(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), ids, entityApprovalTask)
}

/** morekit_service_biz_approval_record.go 审批记录服务门面 by:Leftyer dt:2024-08-06 */

/** BizApprovalRecordService 审批记录服务 by:Leftyer dt:2024-08-06 */
type BizApprovalRecordService struct{}

/** ManBizApprovalRecordService 构造函数 by:Leftyer dt:2024-08-06 */
func ManBizApprovalRecordService() *BizApprovalRecordService {
	return &BizApprovalRecordService{}
}

/** GetBizApprovalRecordSingle 单条查询 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalRecordService) GetBizApprovalRecordSingle(ctx context.Context, query kitrepository.BizApprovalRecordQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, `审批记录`,
		func(items []*kitrepository.BizApprovalRecordDto) {
			kitrepository.BizApprovalRecordEnrichInfo(ctx, items)
		})
}

/** GetBizApprovalRecordList 列表查询 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalRecordService) GetBizApprovalRecordList(ctx context.Context, query kitrepository.BizApprovalRecordQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(
		ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, `审批记录`, ``, ``,
		func(items []*kitrepository.BizApprovalRecordDto) {
			kitrepository.BizApprovalRecordEnrichInfo(ctx, items)
		},
	)
}

/** GetBizApprovalRecordCount 只查总数 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalRecordService) GetBizApprovalRecordCount(ctx context.Context, query kitrepository.BizApprovalRecordQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, `审批记录`)
}

/** GetBizApprovalRecordPage 分页查询 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalRecordService) GetBizApprovalRecordPage(ctx context.Context, query kitrepository.BizApprovalRecordQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, `审批记录`,
		func(items []*kitrepository.BizApprovalRecordDto) {
			kitrepository.BizApprovalRecordEnrichInfo(ctx, items)
		})
}

/** AddBizApprovalRecord 新增记录：按业务号、节点号、审批人三元组查重 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalRecordService) AddBizApprovalRecord(ctx context.Context, dto kitrepository.BizApprovalRecordDto) kitutility.APIResult {
	if dto.BizId == `` {
		return fail(`业务ID不能为空`)
	}
	if dto.NodeId == `` {
		return fail(`节点ID不能为空`)
	}
	if dto.Approvaler == `` {
		return fail(`审批人不能为空`)
	}
	if dto.ApprovalStatus <= 0 {
		return fail(`审批状态不能为空`)
	}

	repo := kitrepository.BizApprovalRecordRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.BizApprovalRecordDto{BizId: dto.BizId, NodeId: dto.NodeId, Approvaler: dto.Approvaler})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	if len(list) > 0 {
		return fail(`该业务下同一节点同一审批人的记录已存在，不能重复添加`)
	}

	record := kitmapper.MapperSingle[kitrepository.BizApprovalRecordDto, *kitrepository.BizApprovalRecord](dto)
	record.Operator = kitrepository.CurrentOperatorID(ctx)
	if err := repo.Add(ctx, record); err != nil {
		return fail(`新增审批记录失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.BizApprovalRecord, kitrepository.BizApprovalRecordDto](record)}
}

/** EditBizApprovalRecord 编辑记录：6 个维度零值回填（含业务号、节点号、审批人），查重排除自身 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalRecordService) EditBizApprovalRecord(ctx context.Context, dto kitrepository.BizApprovalRecordDto) kitutility.APIResult {
	if dto.Id == `` {
		return fail(`记录ID不能为空`)
	}

	repo := kitrepository.BizApprovalRecordRepo(kitrepository.DBManager)
	oldRecord, err := repo.GetSingle(ctx, kitrepository.BizApprovalRecordDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该审批记录`)
		}
		return fail(`查询审批记录失败：` + err.Error())
	}

	if dto.BizId == `` {
		dto.BizId = oldRecord.BizId
	}
	if dto.NodeId == `` {
		dto.NodeId = oldRecord.NodeId
	}
	if dto.Approvaler == `` {
		dto.Approvaler = oldRecord.Approvaler
	}
	if dto.ApprovalStatus == 0 {
		dto.ApprovalStatus = oldRecord.ApprovalStatus
	}
	if dto.ApprovalAction == 0 {
		dto.ApprovalAction = oldRecord.ApprovalAction
	}
	if dto.Operator == `` {
		dto.Operator = oldRecord.Operator
	}

	list, err := repo.GetList(ctx, kitrepository.BizApprovalRecordDto{BizId: dto.BizId, NodeId: dto.NodeId, Approvaler: dto.Approvaler})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	for _, e := range list {
		if e.Id != dto.Id {
			return fail(`该业务下同一节点同一审批人的记录已存在，不能重复添加`)
		}
	}

	record := kitmapper.MapperSingle[kitrepository.BizApprovalRecordDto, *kitrepository.BizApprovalRecord](dto)
	if err := repo.Edit(ctx, record); err != nil {
		return fail(`编辑审批记录失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.BizApprovalRecord, kitrepository.BizApprovalRecordDto](record)}
}

/** RemoveBizApprovalRecord 软删除 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalRecordService) RemoveBizApprovalRecord(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), id, `审批记录`)
}

/** BatchRemoveBizApprovalRecord 批量软删除 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalRecordService) BatchRemoveBizApprovalRecord(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), ids, `审批记录`)
}

/* morekit_service_biz_approval_task.go 审批待办任务服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* ========================== service_biz_approval_task.go : runtime pending-task queue
   ========================== by:Leftyer dt:2026-10-14 */

/* BizApprovalTaskService by:Leftyer dt:2026-10-14 */
type BizApprovalTaskService struct{}

/* ManBizApprovalTaskService : constructor by:Leftyer dt:2026-10-14 */
func ManBizApprovalTaskService() *BizApprovalTaskService {
	return &BizApprovalTaskService{}
}

/* GetBizApprovalTaskSingle by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) GetBizApprovalTaskSingle(
	ctx context.Context, query kitrepository.BizApprovalTaskQuery,
) kitutility.APIResult {
	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	return kitrepository.CrudGetSingle(ctx, repo, query, entityApprovalTask,
		func(items []*kitrepository.BizApprovalTaskDto) { kitrepository.BizApprovalTaskEnrichInfo(ctx, items) })
}

/* GetBizApprovalTaskList by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) GetBizApprovalTaskList(
	ctx context.Context, query kitrepository.BizApprovalTaskQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetList(
		ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), query, entityApprovalTask, "", "",
		func(items []*kitrepository.BizApprovalTaskDto) { kitrepository.BizApprovalTaskEnrichInfo(ctx, items) },
	)
}

/* GetBizApprovalTaskCount by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) GetBizApprovalTaskCount(
	ctx context.Context, query kitrepository.BizApprovalTaskQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetCount(
		ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), query, entityApprovalTask,
	)
}

/* GetBizApprovalTaskPage by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) GetBizApprovalTaskPage(
	ctx context.Context, query kitrepository.BizApprovalTaskQuery,
) kitutility.APIResult {
	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	return kitrepository.CrudGetPage(ctx, repo, query, entityApprovalTask,
		func(items []*kitrepository.BizApprovalTaskDto) { kitrepository.BizApprovalTaskEnrichInfo(ctx, items) })
}

/* AddBizApprovalTask : dup (ApprovalId,NodeId,Approvaler) by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) AddBizApprovalTask(
	ctx context.Context, dto kitrepository.BizApprovalTaskDto,
) kitutility.APIResult {
	if dto.ApprovalId == "" {
		return fail("审批信息ID不能为空")
	}
	if dto.NodeId == "" {
		return fail("节点ID不能为空")
	}
	if dto.Approvaler == "" {
		return fail("审批人不能为空")
	}

	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	list, err := repo.GetList(
		ctx,
		kitrepository.BizApprovalTaskDto{ApprovalId: dto.ApprovalId, NodeId: dto.NodeId, Approvaler: dto.Approvaler},
	)
	if err != nil {
		return fail("校验list失败：" + err.Error())
	}
	if len(list) > 0 {
		return fail("该审批信息下同一节点同一审批人的任务已存在，不能重复添加")
	}

	task := kitmapper.MapperSingle[kitrepository.BizApprovalTaskDto, *kitrepository.BizApprovalTask](dto)
	task.Operator = kitrepository.GetCurrentUserInfo().Id
	if err := repo.Add(ctx, task); err != nil {
		return fail("新增审批任务失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.BizApprovalTask, kitrepository.BizApprovalTaskDto](task),
	}
}

/* EditBizApprovalTask : zero-fill 4 dims; re-dup on triplet change by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) EditBizApprovalTask(
	ctx context.Context, dto kitrepository.BizApprovalTaskDto,
) kitutility.APIResult {
	if dto.Id == "" {
		return fail("任务ID不能为空")
	}

	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	oldTask, err := repo.GetSingle(ctx, kitrepository.BizApprovalTaskDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该审批任务")
		}
		return fail("查询审批任务失败：" + err.Error())
	}

	if dto.ApprovalStatus == 0 {
		dto.ApprovalStatus = oldTask.ApprovalStatus
	}
	if dto.TaskStatus == 0 {
		dto.TaskStatus = oldTask.TaskStatus
	}
	if dto.TaskDoneTime == "" {
		dto.TaskDoneTime = oldTask.TaskDoneTime
	}
	if dto.Operator == "" {
		dto.Operator = oldTask.Operator
	}

	if dto.ApprovalId != oldTask.ApprovalId || dto.NodeId != oldTask.NodeId || dto.Approvaler != oldTask.Approvaler {
		list, err := repo.GetList(
			ctx,
			kitrepository.BizApprovalTaskDto{ApprovalId: dto.ApprovalId, NodeId: dto.NodeId, Approvaler: dto.Approvaler},
		)
		if err != nil {
			return fail("校验list失败：" + err.Error())
		}
		if len(list) > 0 {
			return fail("该审批信息下同一节点同一审批人的任务已存在，不能重复添加")
		}
	}

	task := kitmapper.MapperSingle[kitrepository.BizApprovalTaskDto, *kitrepository.BizApprovalTask](dto)
	if err := repo.Edit(ctx, task); err != nil {
		return fail("编辑审批任务失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.BizApprovalTask, kitrepository.BizApprovalTaskDto](task),
	}
}

/* RemoveBizApprovalTask by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) RemoveBizApprovalTask(ctx context.Context, id string) kitutility.APIResult {
	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	return kitrepository.CrudRemove(ctx, repo, id, entityApprovalTask)
}

/* BatchRemoveBizApprovalTask by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) BatchRemoveBizApprovalTask(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(
		ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), ids, entityApprovalTask,
	)
}

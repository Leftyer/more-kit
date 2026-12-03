/* morekit_service_biz_approval_task.go 审批待办任务服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* ========================== 运行时待办任务队列 ========================== by:Leftyer dt:2026-10-14 */

/* BizApprovalTaskService 审批待办任务服务 by:Leftyer dt:2026-10-14 */
type BizApprovalTaskService struct{}

/* ManBizApprovalTaskService 构造函数 by:Leftyer dt:2026-10-14 */
func ManBizApprovalTaskService() *BizApprovalTaskService {
	return &BizApprovalTaskService{}
}

/* GetBizApprovalTaskSingle 单条查询 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) GetBizApprovalTaskSingle(
	ctx context.Context, query kitrepository.BizApprovalTaskQuery,
) kitutility.APIResult {
	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	return kitrepository.CrudGetSingle(ctx, repo, query, entityApprovalTask,
		func(items []*kitrepository.BizApprovalTaskDto) { kitrepository.BizApprovalTaskEnrichInfo(ctx, items) })
}

/* GetBizApprovalTaskList 列表查询 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) GetBizApprovalTaskList(
	ctx context.Context, query kitrepository.BizApprovalTaskQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetList(
		ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), query, entityApprovalTask, "", "",
		func(items []*kitrepository.BizApprovalTaskDto) { kitrepository.BizApprovalTaskEnrichInfo(ctx, items) },
	)
}

/* GetBizApprovalTaskCount 只查总数 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) GetBizApprovalTaskCount(
	ctx context.Context, query kitrepository.BizApprovalTaskQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetCount(
		ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), query, entityApprovalTask,
	)
}

/* GetBizApprovalTaskPage 分页查询 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) GetBizApprovalTaskPage(
	ctx context.Context, query kitrepository.BizApprovalTaskQuery,
) kitutility.APIResult {
	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	return kitrepository.CrudGetPage(ctx, repo, query, entityApprovalTask,
		func(items []*kitrepository.BizApprovalTaskDto) { kitrepository.BizApprovalTaskEnrichInfo(ctx, items) })
}

/* AddBizApprovalTask 新增待办：按审批号、节点号、审批人查重 by:Leftyer dt:2026-10-14 */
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
	task.Operator = kitrepository.CurrentOperatorID()
	if err := repo.Add(ctx, task); err != nil {
		return fail("新增审批任务失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.BizApprovalTask, kitrepository.BizApprovalTaskDto](task),
	}
}

/* EditBizApprovalTask 编辑待办：7 个维度零值回填（含审批号、节点号、审批人），查重排除自身 by:Leftyer dt:2026-12-03 */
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

	if dto.ApprovalId == "" {
		dto.ApprovalId = oldTask.ApprovalId
	}
	if dto.NodeId == "" {
		dto.NodeId = oldTask.NodeId
	}
	if dto.Approvaler == "" {
		dto.Approvaler = oldTask.Approvaler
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

	/* 回填后键值恒等于旧记录，故查重必须无条件执行并排除自身 */
	list, err := repo.GetList(
		ctx,
		kitrepository.BizApprovalTaskDto{ApprovalId: dto.ApprovalId, NodeId: dto.NodeId, Approvaler: dto.Approvaler},
	)
	if err != nil {
		return fail("校验list失败：" + err.Error())
	}
	for _, e := range list {
		if e.Id != dto.Id {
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

/* RemoveBizApprovalTask 软删除 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) RemoveBizApprovalTask(ctx context.Context, id string) kitutility.APIResult {
	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	return kitrepository.CrudRemove(ctx, repo, id, entityApprovalTask)
}

/* BatchRemoveBizApprovalTask 批量软删除 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) BatchRemoveBizApprovalTask(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(
		ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), ids, entityApprovalTask,
	)
}

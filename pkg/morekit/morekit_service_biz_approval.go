/* morekit_service_biz_approval.go 业务审批实例服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* morekit_service_biz_approval.go 业务审批实例 + 操作人自动写入（kitrepository.CurrentOperatorID()） by:Leftyer dt:2026-10-14 */

/* BizApprovalService 审批实例域服务 by:Leftyer dt:2026-10-14 */
type BizApprovalService struct{}

/* ManBizApprovalService 构造函数 by:Leftyer dt:2026-10-14 */
func ManBizApprovalService() *BizApprovalService {
	return &BizApprovalService{}
}

/* GetBizApprovalSingle 单条查询，查完由 BizApprovalEnrichInfo 补关联信息 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) GetBizApprovalSingle(
	ctx context.Context, query kitrepository.BizApprovalQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), query, "审批信息",
		func(items []*kitrepository.BizApprovalDto) { kitrepository.BizApprovalEnrichInfo(ctx, items) })
}

/* GetBizApprovalList 全量列表，附关联信息 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) GetBizApprovalList(
	ctx context.Context, query kitrepository.BizApprovalQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), query, "审批信息", "", "",
		func(items []*kitrepository.BizApprovalDto) { kitrepository.BizApprovalEnrichInfo(ctx, items) })
}

/* GetBizApprovalCount 只查总数 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) GetBizApprovalCount(
	ctx context.Context, query kitrepository.BizApprovalQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), query, "审批信息")
}

/* GetBizApprovalPage 分页列表，附关联信息 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) GetBizApprovalPage(
	ctx context.Context, query kitrepository.BizApprovalQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), query, "审批信息",
		func(items []*kitrepository.BizApprovalDto) { kitrepository.BizApprovalEnrichInfo(ctx, items) })
}

/* AddBizApproval 新增审批：业务号与流程号组合唯一，操作人自动写入 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) AddBizApproval(
	ctx context.Context, dto kitrepository.BizApprovalDto,
) kitutility.APIResult {
	if dto.BizId == "" {
		return fail("业务ID不能为空")
	}
	if dto.FlowId == "" {
		return fail("审批链ID不能为空")
	}
	if dto.ApprovalType <= 0 {
		return fail("审批类型不能为空")
	}

	repo := kitrepository.BizApprovalRepo(kitrepository.DBManager)
	list, err := repo.GetList(
		ctx, kitrepository.BizApprovalDto{BizId: dto.BizId, FlowId: dto.FlowId},
	)
	if err != nil {
		return fail("校验list失败：" + err.Error())
	}
	if len(list) > 0 {
		return fail("该业务下同一审批链已存在审批信息，不能重复添加")
	}

	approval := kitmapper.MapperSingle[kitrepository.BizApprovalDto, *kitrepository.BizApproval](dto)
	approval.Operator = kitrepository.CurrentOperatorID()
	if err := repo.Add(ctx, approval); err != nil {
		return fail("新增审批信息失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.BizApproval, kitrepository.BizApprovalDto](approval),
	}
}

/* EditBizApproval 编辑审批：7 个维度零值回填（含业务号、流程号），查重排除自身 by:Leftyer dt:2026-12-03 */
func (s *BizApprovalService) EditBizApproval(
	ctx context.Context, dto kitrepository.BizApprovalDto,
) kitutility.APIResult {
	if dto.Id == "" {
		return fail("审批信息ID不能为空")
	}

	repo := kitrepository.BizApprovalRepo(kitrepository.DBManager)
	oldApproval, err := repo.GetSingle(ctx, kitrepository.BizApprovalDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该审批信息")
		}
		return fail("查询审批信息失败：" + err.Error())
	}

	if dto.BizId == "" {
		dto.BizId = oldApproval.BizId
	}
	if dto.FlowId == "" {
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
	if dto.CurrentNodeId == "" {
		dto.CurrentNodeId = oldApproval.CurrentNodeId
	}
	if dto.Operator == "" {
		dto.Operator = oldApproval.Operator
	}

	/* 回填后键值恒等于旧记录，故查重必须无条件执行并排除自身 */
	list, err := repo.GetList(ctx, kitrepository.BizApprovalDto{BizId: dto.BizId, FlowId: dto.FlowId})
	if err != nil {
		return fail("校验list失败：" + err.Error())
	}
	for _, e := range list {
		if e.Id != dto.Id {
			return fail("该业务下同一审批链已存在审批信息，不能重复添加")
		}
	}

	approval := kitmapper.MapperSingle[kitrepository.BizApprovalDto, *kitrepository.BizApproval](dto)
	if err := repo.Edit(ctx, approval); err != nil {
		return fail("编辑审批信息失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.BizApproval, kitrepository.BizApprovalDto](approval),
	}
}

/* RemoveBizApproval 软删除 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) RemoveBizApproval(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), id, "审批信息")
}

/* BatchRemoveBizApproval 批量软删除 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) BatchRemoveBizApproval(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), ids, "审批信息")
}

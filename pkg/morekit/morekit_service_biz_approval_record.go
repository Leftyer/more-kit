/* morekit_service_biz_approval_record.go 审批记录服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* ========================== 审批记录（近似不可变的决策流水） ========================== by:Leftyer dt:2026-10-14 */

/* BizApprovalRecordService 审批记录服务 by:Leftyer dt:2026-10-14 */
type BizApprovalRecordService struct{}

/* ManBizApprovalRecordService 构造函数 by:Leftyer dt:2026-10-14 */
func ManBizApprovalRecordService() *BizApprovalRecordService {
	return &BizApprovalRecordService{}
}

/* GetBizApprovalRecordSingle 单条查询 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) GetBizApprovalRecordSingle(
	ctx context.Context, query kitrepository.BizApprovalRecordQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, "审批记录",
		func(items []*kitrepository.BizApprovalRecordDto) {
			kitrepository.BizApprovalRecordEnrichInfo(ctx, items)
		})
}

/* GetBizApprovalRecordList 列表查询 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) GetBizApprovalRecordList(
	ctx context.Context, query kitrepository.BizApprovalRecordQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetList(
		ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, "审批记录", "", "",
		func(items []*kitrepository.BizApprovalRecordDto) {
			kitrepository.BizApprovalRecordEnrichInfo(ctx, items)
		},
	)
}

/* GetBizApprovalRecordCount 只查总数 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) GetBizApprovalRecordCount(
	ctx context.Context, query kitrepository.BizApprovalRecordQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetCount(
		ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, "审批记录",
	)
}

/* GetBizApprovalRecordPage 分页查询 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) GetBizApprovalRecordPage(
	ctx context.Context, query kitrepository.BizApprovalRecordQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, "审批记录",
		func(items []*kitrepository.BizApprovalRecordDto) {
			kitrepository.BizApprovalRecordEnrichInfo(ctx, items)
		})
}

/* AddBizApprovalRecord 新增记录：按业务号、节点号、审批人三元组查重 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) AddBizApprovalRecord(
	ctx context.Context, dto kitrepository.BizApprovalRecordDto,
) kitutility.APIResult {
	if dto.BizId == "" {
		return fail("业务ID不能为空")
	}
	if dto.NodeId == "" {
		return fail("节点ID不能为空")
	}
	if dto.Approvaler == "" {
		return fail("审批人不能为空")
	}
	if dto.ApprovalStatus <= 0 {
		return fail("审批状态不能为空")
	}

	repo := kitrepository.BizApprovalRecordRepo(kitrepository.DBManager)
	list, err := repo.GetList(
		ctx, kitrepository.BizApprovalRecordDto{BizId: dto.BizId, NodeId: dto.NodeId, Approvaler: dto.Approvaler},
	)
	if err != nil {
		return fail("校验list失败：" + err.Error())
	}
	if len(list) > 0 {
		return fail("该业务下同一节点同一审批人的记录已存在，不能重复添加")
	}

	record := kitmapper.MapperSingle[kitrepository.BizApprovalRecordDto, *kitrepository.BizApprovalRecord](dto)
	record.Operator = kitrepository.CurrentOperatorID()
	if err := repo.Add(ctx, record); err != nil {
		return fail("新增审批记录失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.BizApprovalRecord, kitrepository.BizApprovalRecordDto](record),
	}
}

/* EditBizApprovalRecord 编辑记录：6 个维度零值回填（含业务号、节点号、审批人），查重排除自身 by:Leftyer dt:2026-12-03 */
func (s *BizApprovalRecordService) EditBizApprovalRecord(
	ctx context.Context, dto kitrepository.BizApprovalRecordDto,
) kitutility.APIResult {
	if dto.Id == "" {
		return fail("记录ID不能为空")
	}

	repo := kitrepository.BizApprovalRecordRepo(kitrepository.DBManager)
	oldRecord, err := repo.GetSingle(ctx, kitrepository.BizApprovalRecordDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该审批记录")
		}
		return fail("查询审批记录失败：" + err.Error())
	}

	if dto.BizId == "" {
		dto.BizId = oldRecord.BizId
	}
	if dto.NodeId == "" {
		dto.NodeId = oldRecord.NodeId
	}
	if dto.Approvaler == "" {
		dto.Approvaler = oldRecord.Approvaler
	}
	if dto.ApprovalStatus == 0 {
		dto.ApprovalStatus = oldRecord.ApprovalStatus
	}
	if dto.ApprovalAction == 0 {
		dto.ApprovalAction = oldRecord.ApprovalAction
	}
	if dto.Operator == "" {
		dto.Operator = oldRecord.Operator
	}

	/* 回填后键值恒等于旧记录，故查重必须无条件执行并排除自身 */
	list, err := repo.GetList(
		ctx, kitrepository.BizApprovalRecordDto{BizId: dto.BizId, NodeId: dto.NodeId, Approvaler: dto.Approvaler},
	)
	if err != nil {
		return fail("校验list失败：" + err.Error())
	}
	for _, e := range list {
		if e.Id != dto.Id {
			return fail("该业务下同一节点同一审批人的记录已存在，不能重复添加")
		}
	}

	record := kitmapper.MapperSingle[kitrepository.BizApprovalRecordDto, *kitrepository.BizApprovalRecord](dto)
	if err := repo.Edit(ctx, record); err != nil {
		return fail("编辑审批记录失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.BizApprovalRecord, kitrepository.BizApprovalRecordDto](record),
	}
}

/* RemoveBizApprovalRecord 软删除 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) RemoveBizApprovalRecord(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), id, "审批记录")
}

/* BatchRemoveBizApprovalRecord 批量软删除 by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) BatchRemoveBizApprovalRecord(
	ctx context.Context, ids []string,
) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(
		ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), ids, "审批记录",
	)
}

/* morekit_service_biz_approval_record.go 审批记录服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* ========================== service_biz_approval_record.go : immutable-ish audit trail of decisions
   ========================== by:Leftyer dt:2026-10-14 */

/* BizApprovalRecordService by:Leftyer dt:2026-10-14 */
type BizApprovalRecordService struct{}

/* ManBizApprovalRecordService : constructor by:Leftyer dt:2026-10-14 */
func ManBizApprovalRecordService() *BizApprovalRecordService {
	return &BizApprovalRecordService{}
}

/* GetBizApprovalRecordSingle by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) GetBizApprovalRecordSingle(
	ctx context.Context, query kitrepository.BizApprovalRecordQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, "审批记录",
		func(items []*kitrepository.BizApprovalRecordDto) {
			kitrepository.BizApprovalRecordEnrichInfo(ctx, items)
		})
}

/* GetBizApprovalRecordList by:Leftyer dt:2026-10-14 */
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

/* GetBizApprovalRecordCount by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) GetBizApprovalRecordCount(
	ctx context.Context, query kitrepository.BizApprovalRecordQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetCount(
		ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, "审批记录",
	)
}

/* GetBizApprovalRecordPage by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) GetBizApprovalRecordPage(
	ctx context.Context, query kitrepository.BizApprovalRecordQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, "审批记录",
		func(items []*kitrepository.BizApprovalRecordDto) {
			kitrepository.BizApprovalRecordEnrichInfo(ctx, items)
		})
}

/* AddBizApprovalRecord : dup scope (BizId,NodeId,Approvaler) by:Leftyer dt:2026-10-14 */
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
	record.Operator = kitrepository.GetCurrentUserInfo().Id
	if err := repo.Add(ctx, record); err != nil {
		return fail("新增审批记录失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.BizApprovalRecord, kitrepository.BizApprovalRecordDto](record),
	}
}

/* EditBizApprovalRecord : zero-fill 3 dims; re-dup on triplet change by:Leftyer dt:2026-10-14 */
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

	if dto.ApprovalStatus == 0 {
		dto.ApprovalStatus = oldRecord.ApprovalStatus
	}
	if dto.ApprovalAction == 0 {
		dto.ApprovalAction = oldRecord.ApprovalAction
	}
	if dto.Operator == "" {
		dto.Operator = oldRecord.Operator
	}

	if dto.BizId != oldRecord.BizId || dto.NodeId != oldRecord.NodeId || dto.Approvaler != oldRecord.Approvaler {
		list, err := repo.GetList(
			ctx, kitrepository.BizApprovalRecordDto{BizId: dto.BizId, NodeId: dto.NodeId, Approvaler: dto.Approvaler},
		)
		if err != nil {
			return fail("校验list失败：" + err.Error())
		}
		if len(list) > 0 {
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

/* RemoveBizApprovalRecord by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) RemoveBizApprovalRecord(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), id, "审批记录")
}

/* BatchRemoveBizApprovalRecord by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) BatchRemoveBizApprovalRecord(
	ctx context.Context, ids []string,
) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(
		ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), ids, "审批记录",
	)
}

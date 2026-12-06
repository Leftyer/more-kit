/** repository_page_batch_test.go 分页单页上限与超长 IN 分片删除的用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"fmt"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** kitSeedManyUser 直插 n 个用户，绕开逐条反射新增，保证大表用例跑得快 by:Leftyer dt:2024-08-06 */
func kitSeedManyUser(t *testing.T, db morekit.DBer, n int) []string {
	t.Helper()
	ctx := context.Background()
	ids := make([]string, n)
	for i := range n {
		ids[i] = fmt.Sprintf(`U%05d`, i)
		if _, err := db.Exec(ctx, `INSERT INTO sys_user (id,ctime,utime,isdeleted,accountno,isactive,accounttype) VALUES ($1,$2,$3,0,$4,1,2)`, ids[i], `2024-08-06 00:00:00`, `2024-08-06 00:00:00`, fmt.Sprintf(`acc%05d`, i)); err != nil {
			t.Fatalf(`播种用户失败: %v`, err)
		}
	}
	return ids
}

/** TestKitRepositoryGetPageSizeCap 前端传超大 pageSize 时按 500 截断，Total 仍为真实总数 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryGetPageSizeCap(t *testing.T) {
	ctx := context.Background()
	db := newKitRepoSysDB(t)
	kitSeedManyUser(t, db, 520)
	repo := kitrepository.SysUserRepo(db)

	var dto kitrepository.SysUserDto
	dto.Page_Index, dto.Page_Size = 1, 9999
	res, err := repo.GetPage(ctx, dto)
	if err != nil {
		t.Fatalf(`GetPage 失败: %v`, err)
	}
	if len(res.List) != 500 {
		t.Fatalf(`单页条数=%d want 500`, len(res.List))
	}
	if res.Total != 520 {
		t.Fatalf(`Total=%d want 520`, res.Total)
	}
}

/** TestKitRepositoryBatchRemoveChunk 一次软删除 1200 条不能因 SQLite 变量上限报错，且全部生效 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryBatchRemoveChunk(t *testing.T) {
	ctx := context.Background()
	db := newKitRepoSysDB(t)
	ids := kitSeedManyUser(t, db, 1200)
	repo := kitrepository.SysUserRepo(db)

	if err := repo.BatchRemove(ctx, ids); err != nil {
		t.Fatalf(`批量删除失败: %v`, err)
	}
	kitRepoCount(t, repo, kitrepository.SysUserDto{}, 0)
}

/** TestKitRepositoryBatchRemoveEmptyID 列表中途有空 id 时整体拒绝，不能删掉前面已经拼好的部分 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryBatchRemoveEmptyID(t *testing.T) {
	ctx := context.Background()
	db := newKitRepoSysDB(t)
	ids := kitSeedManyUser(t, db, 3)
	repo := kitrepository.SysUserRepo(db)

	if err := repo.BatchRemove(ctx, []string{ids[0], ``, ids[2]}); err == nil {
		t.Fatal(`含空 id 应报错`)
	}
	kitRepoCount(t, repo, kitrepository.SysUserDto{}, 3)
}

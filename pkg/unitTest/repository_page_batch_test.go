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
	ctx := kitrepository.SystemContext(context.Background())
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
	ctx := kitrepository.SystemContext(context.Background())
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

/** TestKitRepositoryGetPageSmallSize 前端明确要小页时按请求执行，只有非正数才回落默认 8 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryGetPageSmallSize(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := newKitRepoSysDB(t)
	kitSeedManyUser(t, db, 20)
	repo := kitrepository.SysUserRepo(db)
	for _, size := range []int{0, -1, 3, 8} {
		var dto kitrepository.SysUserDto
		dto.Page_Index, dto.Page_Size = 1, size
		res, err := repo.GetPage(ctx, dto)
		if err != nil {
			t.Fatalf(`GetPage size=%d 失败: %v`, size, err)
		}
		want := size
		if size <= 0 {
			want = 8
		}
		if len(res.List) != want {
			t.Fatalf(`size=%d 返回 %d 条, want %d`, size, len(res.List), want)
		}
		if res.Total != 20 {
			t.Fatalf(`size=%d Total=%d, want 20`, size, res.Total)
		}
	}
}

/** TestKitRepositoryGetPageBeyondLast 页码越过末页时 Total 仍给真实总数，不能被算成 0 把前端分页带跑偏 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryGetPageBeyondLast(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := newKitRepoSysDB(t)
	kitSeedManyUser(t, db, 5)
	repo := kitrepository.SysUserRepo(db)

	var dto kitrepository.SysUserDto
	dto.Page_Index, dto.Page_Size = 9, 8
	res, err := repo.GetPage(ctx, dto)
	if err != nil {
		t.Fatalf(`GetPage 失败: %v`, err)
	}
	if len(res.List) != 0 {
		t.Fatalf(`越界页应返回 0 条，实际 %d`, len(res.List))
	}
	if res.Total != 5 {
		t.Fatalf(`越界页 Total=%d, want 5`, res.Total)
	}
}

/** TestKitRepositoryBatchRemoveChunk 一次软删除 1200 条不能因 SQLite 变量上限报错，且全部生效 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryBatchRemoveChunk(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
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
	ctx := kitrepository.SystemContext(context.Background())
	db := newKitRepoSysDB(t)
	ids := kitSeedManyUser(t, db, 3)
	repo := kitrepository.SysUserRepo(db)

	if err := repo.BatchRemove(ctx, []string{ids[0], ``, ids[2]}); err == nil {
		t.Fatal(`含空 id 应报错`)
	}
	kitRepoCount(t, repo, kitrepository.SysUserDto{}, 3)
}

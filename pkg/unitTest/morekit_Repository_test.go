/* morekit_Repository_test.go 泛型仓储与条件构建夹具（10-13 历史快照） by:Leftyer dt:2026-10-13 */

package unitTest

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* repoTestEntity 最小测试模型，内嵌 BaseEntity by:Leftyer dt:2026-10-13 */
type repoTestEntity struct {
	morekit.BaseEntity
	Name string `db:"name" json:"name"`
}

/* repoTestDto 查询模型，NameLike/SortField/SortType 是不落库的投影维度 by:Leftyer dt:2026-10-13 */
type repoTestDto struct {
	repoTestEntity
	NameLike  string `db:"-" json:"nameLike,omitempty"`
	SortField string `db:"-" json:"sortField,omitempty"`
	SortType  string `db:"-" json:"sortType,omitempty"`
}

/*
 * buildRepoTestWhere 构建测试条件：Id 精确匹配加 NameLike 模糊（等价 ILIKE，$N 占位、sqlite 方言）
 * 占位序号由闭包自增；此处不注入排序，SortField 由仓储层处理
 * by:Leftyer dt:2026-10-13
 */
func buildRepoTestWhere(dto repoTestDto, sb *strings.Builder) ([]any, error) {
	var (
		params []any
		ph     int
		next   = func() string { ph++; return fmt.Sprintf("$%d", ph) }
	)
	if dto.Id != "" {
		params = append(params, dto.Id)
		sb.WriteString(` AND t.id = `)
		sb.WriteString(next())
	}
	if dto.NameLike != "" {
		params = append(params, "%"+dto.NameLike+"%")
		sb.WriteString(` AND t.name LIKE `)
		sb.WriteString(next())
	}
	return params, nil
}

/* newRepoTest 建临时 sqlite 目录并初始化 repo_test 表，返回指定类型的仓储 by:Leftyer dt:2026-10-13 */
func newRepoTest(t *testing.T) *morekit.BaseRepository[repoTestEntity, repoTestDto] {
	cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: "repo_test", ConnStr: t.TempDir()}
	db, err := morekit.DBCore(cfg)
	if err != nil {
		skipIfNoCGO(t, err)
		t.Fatalf("DBCore init fail: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	createSQL := `CREATE TABLE IF NOT EXISTS repo_test (
		id TEXT PRIMARY KEY,
		ctime TEXT,
		utime TEXT,
		isdeleted INTEGER,
		remark TEXT,
		name TEXT
	)`
	if _, err := db.Exec(context.Background(), createSQL); err != nil {
		t.Fatalf("create table fail: %v", err)
	}
	return morekit.BaseRepo[repoTestEntity](db, "repo_test", buildRepoTestWhere)
}

/* TestRepository 全生命周期用例 Add/GetCount/GetSingle/GetList/GetPage/Edit/Remove by:Leftyer dt:2026-10-13 */
func TestRepository(t *testing.T) {
	fmt.Println(`========== TestRepository Begin ==========`)
	repo := newRepoTest(t)
	ctx := context.Background()

	/* 新增 */
	m1 := &repoTestEntity{Name: "张三"}
	if err := repo.Add(ctx, m1); err != nil {
		t.Fatalf("Add fail: %v", err)
	}
	if m1.Id == "" {
		t.Fatalf("Add 后 Id 不应为空")
	}
	m2 := &repoTestEntity{Name: "李四"}
	if err := repo.Add(ctx, m2); err != nil {
		t.Fatalf("Add fail: %v", err)
	}

	/* 统计 */
	if total, err := repo.GetCount(ctx, repoTestDto{}); err != nil || total != 2 {
		t.Fatalf("GetCount=%d err=%v want 2", total, err)
	}

	/* 单条查询 */
	dto := repoTestDto{
		Id: m1.Id}
	one, err := repo.GetSingle(ctx, dto)
	if err != nil {
		t.Fatalf("GetSingle fail: %v", err)
	}
	if one.Name != "张三" {
		t.Fatalf("GetSingle name=%q want 张三", one.Name)
	}

	/* 列表查询：NameLike 只命中 m1 */
	list, err := repo.GetList(ctx, repoTestDto{NameLike: "张"})
	if err != nil {
		t.Fatalf("GetList fail: %v", err)
	}
	if len(list) != 1 || list[0].Id != m1.Id {
		t.Fatalf("GetList len=%d want 1", len(list))
	}

	/* 分页查询 */
	pageDto := repoTestDto{
		Page_Index: 1,
		Page_Size:  10}
	page, err := repo.GetPage(ctx, pageDto)
	if err != nil {
		t.Fatalf("GetPage fail: %v", err)
	}
	if page.Total != 2 || len(page.List) != 2 {
		t.Fatalf("GetPage total=%d len=%d want 2/2", page.Total, len(page.List))
	}

	/* 编辑：改 m1 名称 */
	m1.Name = "张三改"
	if err := repo.Edit(ctx, m1); err != nil {
		t.Fatalf("Edit fail: %v", err)
	}
	one, _ = repo.GetSingle(ctx, dto)
	if one.Name != "张三改" {
		t.Fatalf("Edit 后 name=%q want 张三改", one.Name)
	}

	/* 删除：删 m2，期望总数剩 1 */
	if err := repo.Remove(ctx, m2.Id); err != nil {
		t.Fatalf("Remove fail: %v", err)
	}
	if total, _ := repo.GetCount(ctx, repoTestDto{}); total != 1 {
		t.Fatalf("Remove 后 GetCount=%d want 1", total)
	}

	fmt.Println(`========== TestRepository End ==========`)
}

/*
 * TestBuildWhere 条件构建用例
 * 场景一：id 精确 + IN + BETWEEN（完整语句）
 * 场景二：只给起始时间，即 ctime >=
 * 场景三：只给结束时间，即 ctime <=
 * 占位序号每个 Builder 重新计数，用例之间靠 sb.Reset() 复位
 * by:Leftyer dt:2026-10-13
 */
func TestBuildWhere(t *testing.T) {
	var sb strings.Builder
	params := morekit.BuildWhere("id1", []string{"a", "b"}, "2026-01-01", "2026-01-31", &sb)
	if want := ` AND t.id = $1 AND t.id IN ($2, $3) AND t.ctime BETWEEN $4 AND $5`; sb.String() != want {
		t.Fatalf("BuildWhere sql=%q want %q", sb.String(), want)
	}
	if len(params) != 5 || params[0] != "id1" || params[1] != "a" || params[2] != "b" ||
		params[3] != "2026-01-01" || params[4] != "2026-01-31" {
		t.Fatalf("BuildWhere params=%v", params)
	}

	sb.Reset()
	params = morekit.BuildWhere("", nil, "2026-02-01", "", &sb)
	if want := ` AND t.ctime >= $1`; sb.String() != want || len(params) != 1 || params[0] != "2026-02-01" {
		t.Fatalf("BuildWhere begin-only sql=%q params=%v", sb.String(), params)
	}

	sb.Reset()
	params = morekit.BuildWhere("", nil, "", "2026-02-28", &sb)
	if want := ` AND t.ctime <= $1`; sb.String() != want || len(params) != 1 || params[0] != "2026-02-28" {
		t.Fatalf("BuildWhere end-only sql=%q params=%v", sb.String(), params)
	}
}

/*
 * BenchmarkRepository 仓储基准测试
 * 历史问题：DBCore 的错误被下划线丢弃，与九表基准同一处遗留
 * b.Loop() 需 Go1.24 工具链；建表语句内联，不复用夹具
 * by:Leftyer dt:2026-10-13
 */
func BenchmarkRepository(b *testing.B) {
	fmt.Println(`========== BenchmarkRepository Begin ==========`)
	cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: "repo_bench", ConnStr: b.TempDir()}
	db, _ := morekit.DBCore(cfg)
	defer func() { _ = db.Close() }()
	ctx := context.Background()
	_, _ = db.Exec(ctx, `CREATE TABLE IF NOT EXISTS repo_test (
		id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT, name TEXT
	)`)
	repo := morekit.BaseRepo[repoTestEntity](db, "repo_test", buildRepoTestWhere)
	b.ResetTimer()
	for b.Loop() {
		m := &repoTestEntity{Name: repoBenchTable}
		_ = repo.Add(ctx, m)
	}
	fmt.Println(`========== BenchmarkRepository End ==========`)
}

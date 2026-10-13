/*
 * morekit_Repository_test.go Test-define
 * by:Leftyer
 * dt:2026-10-13
 */
package unitTest

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

// 测试实体
type repoTestEntity struct {
	morekit.BaseEntity
	Name string `db:"name" json:"name"`
}

// 测试 DTO
type repoTestDto struct {
	repoTestEntity
	NameLike  string `db:"-" json:"nameLike,omitempty"`
	SortField string `db:"-" json:"sortField,omitempty"`
	SortType  string `db:"-" json:"sortType,omitempty"`
}

// 构建查询条件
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

// 建临时 SQLite 仓储
func newRepoTest(t *testing.T) *morekit.BaseRepository[repoTestEntity, repoTestDto] {
	cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: "repo_test", ConnStr: t.TempDir()}
	db, err := morekit.DBCore(cfg)
	if err != nil {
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

/* TestUnit-Repository by:Leftyer dt:2026-10-13 */
func TestRepository(t *testing.T) {
	fmt.Println(`========== TestRepository Begin ==========`)
	repo := newRepoTest(t)
	ctx := context.Background()

	// Add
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

	// GetCount
	if total, err := repo.GetCount(ctx, repoTestDto{}); err != nil || total != 2 {
		t.Fatalf("GetCount=%d err=%v want 2", total, err)
	}

	// GetSingle
	dto := repoTestDto{}
	dto.Id = m1.Id
	one, err := repo.GetSingle(ctx, dto)
	if err != nil {
		t.Fatalf("GetSingle fail: %v", err)
	}
	if one.Name != "张三" {
		t.Fatalf("GetSingle name=%q want 张三", one.Name)
	}

	// GetList
	list, err := repo.GetList(ctx, repoTestDto{NameLike: "张"})
	if err != nil {
		t.Fatalf("GetList fail: %v", err)
	}
	if len(list) != 1 || list[0].Id != m1.Id {
		t.Fatalf("GetList len=%d want 1", len(list))
	}

	// GetPage
	pageDto := repoTestDto{}
	pageDto.Page_Index = 1
	pageDto.Page_Size = 10
	page, err := repo.GetPage(ctx, pageDto)
	if err != nil {
		t.Fatalf("GetPage fail: %v", err)
	}
	if page.Total != 2 || len(page.List) != 2 {
		t.Fatalf("GetPage total=%d len=%d want 2/2", page.Total, len(page.List))
	}

	// Edit
	m1.Name = "张三改"
	if err := repo.Edit(ctx, m1); err != nil {
		t.Fatalf("Edit fail: %v", err)
	}
	one, _ = repo.GetSingle(ctx, dto)
	if one.Name != "张三改" {
		t.Fatalf("Edit 后 name=%q want 张三改", one.Name)
	}

	// Remove
	if err := repo.Remove(ctx, m2.Id); err != nil {
		t.Fatalf("Remove fail: %v", err)
	}
	if total, _ := repo.GetCount(ctx, repoTestDto{}); total != 1 {
		t.Fatalf("Remove 后 GetCount=%d want 1", total)
	}

	fmt.Println(`========== TestRepository End ==========`)
}

/* BenchmarkRepository by:Leftyer dt:2026-10-13 */
func BenchmarkRepository(b *testing.B) {
	fmt.Println(`========== BenchmarkRepository Begin ==========`)
	cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: "repo_bench", ConnStr: b.TempDir()}
	db, _ := morekit.DBCore(cfg)
	defer db.Close()
	ctx := context.Background()
	_, _ = db.Exec(ctx, `CREATE TABLE IF NOT EXISTS repo_test (
		id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT, name TEXT
	)`)
	repo := morekit.BaseRepo[repoTestEntity](db, "repo_test", buildRepoTestWhere)
	b.ResetTimer()
	for b.Loop() {
		m := &repoTestEntity{Name: "bench"}
		_ = repo.Add(ctx, m)
	}
	fmt.Println(`========== BenchmarkRepository End ==========`)
}

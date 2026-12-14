/** main_repository.go 仓储子命令 by:Leftyer dt:2024-08-06 */

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** 演示实体嵌入 基本实体 by:Leftyer dt:2024-08-06 */
type RepoDemoEntity struct {
	morekit.BaseEntity
	Name string `db:"name" json:"name"`
}

/** 演示 DTO：嵌入实体，附加查询条件和排序字段 by:Leftyer dt:2024-08-06 */
type RepoDemoDto struct {
	RepoDemoEntity
	NameLike  string `db:"-" json:"nameLike,omitempty"`
	SortField string `db:"-" json:"sortField,omitempty"`
	SortType  string `db:"-" json:"sortType,omitempty"`
}

/** buildRepoDemoWhere: 组装 WHERE 子句和位置参数（$1, $2...） by:Leftyer dt:2024-08-06 */
func buildRepoDemoWhere(dto RepoDemoDto, sb *strings.Builder) ([]any, error) {
	var (
		params []any
		ph     int
		next   = func() string { ph++; return fmt.Sprintf(`$%d`, ph) }
	)
	if dto.Id != `` {
		params = append(params, dto.Id)
		sb.WriteString(` AND t.id = `)
		sb.WriteString(next())
	}
	if dto.NameLike != `` {
		params = append(params, `%`+dto.NameLike+`%`)
		sb.WriteString(` AND t.name LIKE `)
		sb.WriteString(next())
	}
	return params, nil
}

/** Sub-command 调度器 by:Leftyer dt:2024-08-06 */
func repositoryDemo(fs *flag.FlagSet) int {
	_ = fs.Parse(os.Args[2:])

	dir, err := os.MkdirTemp(``, `morekit_repo`)
	if err != nil {
		fmt.Println(`temp dir err:`, err)
		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()

	cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: `repo_demo`, ConnStr: dir}
	db, err := morekit.DBCore(cfg)
	if err != nil {
		fmt.Println(`DBCore err:`, err)
		return 1
	}
	defer func() { _ = db.Close() }()

	ctx := context.Background()
	createSQL := `CREATE TABLE IF NOT EXISTS repo_demo (
	id TEXT PRIMARY KEY,
	ctime TEXT,
	utime TEXT,
	isdeleted INTEGER,
	remark TEXT,
	name TEXT)`
	if _, err := db.Exec(ctx, createSQL); err != nil {
		fmt.Println(`create table err:`, err)
		return 1
	}

	repo := morekit.BaseRepo[RepoDemoEntity](db, `repo_demo`, buildRepoDemoWhere)

	/** Add by:Leftyer dt:2024-08-06 */
	m1 := &RepoDemoEntity{Name: `张三`}
	if err := repo.Add(ctx, m1); err != nil {
		fmt.Println(`Add err:`, err)
		return 1
	}
	fmt.Println(`Add → id=`+m1.Id, `name=`+m1.Name)

	m2 := &RepoDemoEntity{Name: `李四`}
	if err := repo.Add(ctx, m2); err != nil {
		fmt.Println(`Add err:`, err)
		return 1
	}
	fmt.Println(`Add → id=`+m2.Id, `name=`+m2.Name)

	/** GetSingle by:Leftyer dt:2024-08-06 */
	dto := RepoDemoDto{Id: m1.Id}
	one, err := repo.GetSingle(ctx, dto)
	if err != nil {
		fmt.Println(`GetSingle err:`, err)
		return 1
	}
	fmt.Println(`GetSingle →`, fmt.Sprintf(`%+v`, *one))

	/** GetList by:Leftyer dt:2024-08-06 */
	list, err := repo.GetList(ctx, RepoDemoDto{NameLike: `张`})
	if err != nil {
		fmt.Println(`GetList err:`, err)
		return 1
	}
	fmt.Println(`GetList → count=` + strconv.Itoa(int(len(list))))

	/** GetPage by:Leftyer dt:2024-08-06 */
	pageDto := RepoDemoDto{Page_Index: 1, Page_Size: 10, SortField: `ctime`, SortType: `asc`}
	page, err := repo.GetPage(ctx, pageDto)
	if err != nil {
		fmt.Println(`GetPage err:`, err)
		return 1
	}
	fmt.Println(`GetPage → total=`+strconv.Itoa(int(page.Total)), `list=`+strconv.Itoa(int(len(page.List))))

	/** Edit by:Leftyer dt:2024-08-06 */
	m1.Name = `张三(改)`
	if err := repo.Edit(ctx, m1); err != nil {
		fmt.Println(`Edit err:`, err)
		return 1
	}
	fmt.Println(`Edit → id=`+m1.Id, `name=`+m1.Name)

	/** GetCount by:Leftyer dt:2024-08-06 */
	total, err := repo.GetCount(ctx, RepoDemoDto{})
	if err != nil {
		fmt.Println(`GetCount err:`, err)
		return 1
	}
	fmt.Println(`GetCount →`, total)

	/** Remove by:Leftyer dt:2024-08-06 */
	if err := repo.Remove(ctx, m2.Id); err != nil {
		fmt.Println(`Remove err:`, err)
		return 1
	}
	fmt.Println(`Remove → id=` + m2.Id)

	total, _ = repo.GetCount(ctx, RepoDemoDto{})
	fmt.Println(`After Remove GetCount →`, total)

	return 0
}

/** runRepository 只负责把 demo 退出码交给进程，让 defer 清理（临时库、连接）先跑完 by:Leftyer dt:2024-08-06 */
func runRepository(fs *flag.FlagSet) {
	os.Exit(repositoryDemo(fs))
}

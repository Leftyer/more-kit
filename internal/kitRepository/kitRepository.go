/*
 * kitRepository.go Repository-difine
 * by:Leftyer
 * dt:2026-10-13
 */
package kitRepository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"reflect"
	"strings"
	"time"
	"uuid"

	"gitee.com/Leftyer/more-kit/internal/kitDB"
	"gitee.com/Leftyer/more-kit/internal/kitUtility"
)

/* 软删除过滤条件配置 by:Leftyer dt:2026-10-13 */
var isdeletedWhere = ` t.isdeleted = 0 `

/* 统一错误变量 by:Leftyer dt:2026-10-13 */
var (
	ErrRecordNotFound = errors.New("记录不存在！")
	ErrEmptyList      = errors.New("列表为空！")
	ErrInvalidID      = errors.New("ID不能为空！")
	ErrEntityBase     = errors.New("实体必须嵌入BaseEntity")
	ErrSqlEmpty       = errors.New("传入SQL语句不能为空")
)

/* 仓储错误日志函数，默认使用标准库 log，可被外部覆盖 by:Leftyer dt:2026-10-13 */
var Logger = log.Printf

/* 通用仓储接口 by:Leftyer dt:2026-10-13 */
type IBaseRepository[T any, DTO any] interface {
	GetSingle(ctx context.Context, dto DTO) (*T, error)
	GetList(ctx context.Context, dto DTO) ([]*T, error)
	GetCount(ctx context.Context, dto DTO) (int64, error)
	GetPage(ctx context.Context, dto DTO) (kitUtility.PageResult[T], error)

	Add(ctx context.Context, model *T) error
	Edit(ctx context.Context, model *T) error
	Remove(ctx context.Context, id string) error
	BatchRemove(ctx context.Context, ids []string) error
}

/* 泛型基础仓储 by:Leftyer dt:2026-10-13 */
type BaseRepository[T any, DTO any] struct {
	db           kitDB.DBer
	table        string
	whereBuilder WhereBuilder[DTO]
}

/* 业务实现此函数，根据dto拼接条件 by:Leftyer dt:2026-10-13 */
type WhereBuilder[DTO any] func(dto DTO, sb *strings.Builder) ([]any, error)

/* 创建泛型仓储 by:Leftyer dt:2026-10-13 */
func BaseRepo[T any, DTO any](db kitDB.DBer, tableName string, builder WhereBuilder[DTO]) *BaseRepository[T, DTO] {
	return &BaseRepository[T, DTO]{db: db, table: tableName, whereBuilder: builder}
}

func (b *BaseRepository[T, DTO]) buildQuery(dto DTO, selectSQL string) (string, []any, error) {
	var sb strings.Builder
	fmt.Fprintf(&sb, selectSQL, getDefaultSql(b.table))
	args, err := b.whereBuilder(dto, &sb)
	return sb.String(), args, err
}

/* DTO条件查询单条 by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) GetSingle(ctx context.Context, dto DTO) (*T, error) {
	query, args, err := b.buildQuery(dto, `SELECT * FROM %s `)
	if err != nil {
		Logger("[GetSingle][ERROR] : %v", err)
		return nil, err
	}
	query += ` LIMIT 1`
	var model T
	if err := b.db.QueryRow(ctx, query, args...).Scan(expandStructAllFields(&model)...); err != nil {
		if errors.Is(err, sql.ErrNoRows) || err.Error() == "no rows in result set" {
			return nil, ErrRecordNotFound
		}
		Logger("[GetSingle][ERROR] : %v", err)
		return nil, err
	}
	return &model, nil
}

/* 通用统计总条数 by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) GetCount(ctx context.Context, dto DTO) (int64, error) {
	query, args, err := b.buildQuery(dto, `SELECT COUNT(1) FROM %s `)
	if err != nil {
		Logger("[GetCount][ERROR] : %v", err)
		return 0, err
	}
	var total int64
	return total, b.db.QueryRow(ctx, query, args...).Scan(&total)
}

/* 通用列表查询 by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) GetList(ctx context.Context, dto DTO) ([]*T, error) {
	query, args, err := b.buildQuery(dto, `SELECT * FROM %s `)
	if err != nil {
		Logger("[GetList][ERROR] : %v", err)
		return nil, err
	}
	query += getOrderBySql(dto)
	if idx, size := getPaginationParams(dto); idx > 0 && size > 0 {
		query += fmt.Sprintf(` LIMIT %d OFFSET %d `, size, (idx-1)*size)
	}
	rows, err := b.db.Query(ctx, query, args...)
	if err != nil {
		Logger("[GetList][ERROR] : %v", err)
		return nil, err
	}
	defer rows.Close()
	var list []*T
	for rows.Next() {
		var item T
		if err := rows.Scan(expandStructAllFields(&item)...); err != nil {
			Logger("[GetList][ERROR] : %v", err)
			return nil, err
		}
		list = append(list, &item)
	}
	return list, rows.Err()
}

/* 通用分页查询 by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) GetPage(ctx context.Context, dto DTO) (kitUtility.PageResult[T], error) {
	query, args, err := b.buildQuery(dto, `SELECT *, COUNT(*) OVER() AS total FROM %s `)
	if err != nil {
		Logger("[GetPage][ERROR] : %v", err)
		return kitUtility.PageResult[T]{}, err
	}
	query += getOrderBySql(dto)
	idx, size := getPaginationParams(dto)
	if idx < 1 {
		idx = 1
	}
	if size <= 0 {
		size = 8
	}
	offset := (idx - 1) * size
	args = append(args, size, offset)
	query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := b.db.Query(ctx, query, args...)
	if err != nil {
		Logger("[GetPage][ERROR] : %v", err)
		return kitUtility.PageResult[T]{}, err
	}
	defer rows.Close()
	var res kitUtility.PageResult[T]
	for rows.Next() {
		var item T
		scanDest := append(expandStructAllFields(&item), &res.Total)
		if err := rows.Scan(scanDest...); err != nil {
			Logger("[GetPage][ERROR] : %v", err)
			return kitUtility.PageResult[T]{}, err
		}
		res.List = append(res.List, &item)
	}
	return res, rows.Err()
}

/* 添加 by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) Add(ctx context.Context, model *T) error {
	if model == nil {
		return fmt.Errorf("model 不能为空")
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	rv := reflect.ValueOf(model).Elem()
	if base := rv.FieldByName("BaseEntity"); base.IsValid() {
		setField(base, "Id", uuid.NewV7().String())
		setField(base, "CTime", now)
		setField(base, "UTime", now)
		setField(base, "IsDeleted", 0)
	}
	fields, values, err := b.expandFieldsForInsert(model)
	if err != nil {
		Logger("[Add][ERROR] : %v", err)
		return err
	}

	_, err = b.db.Exec(ctx, fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)`, b.table, strings.Join(fields, ","), buildPlaceholders(len(fields))), values...)
	if err != nil {
		Logger("[Add][ERROR] : %v", err)
	}
	return err
}

/* 编辑 by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) Edit(ctx context.Context, model *T) error {
	rv := reflect.ValueOf(model).Elem()
	id := rv.FieldByName("BaseEntity").FieldByName("Id").String()
	if id == "" {
		return ErrInvalidID
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	setField(rv.FieldByName("BaseEntity"), "UTime", now)
	sets, values, err := b.expandFieldsForUpdate(model)
	if err != nil {
		Logger("[Edit][ERROR] : %v", err)
		return err
	}
	values = append(values, id)
	result, err := b.db.Exec(ctx, fmt.Sprintf(`UPDATE %s SET %s WHERE id = $%d AND isdeleted = 0`, b.table, strings.Join(sets, ", "), len(values)), values...)
	if err != nil {
		Logger("[Edit][ERROR] : %v", err)
		return err
	}
	rows, _ := result.RowsAffected()
	if rows <= 0 {
		return ErrRecordNotFound
	}
	return nil
}

/* 删除 by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) Remove(ctx context.Context, id string) error {
	if id == "" {
		return ErrInvalidID
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := b.db.Exec(ctx, fmt.Sprintf(`UPDATE %s SET isdeleted = 1, utime = $1 WHERE isdeleted = 0 AND id = $2`, b.table), now, id)
	if err != nil {
		Logger("[Remove][ERROR] : %v", err)
		return err
	}
	rows, _ := res.RowsAffected()
	if rows <= 0 {
		return ErrRecordNotFound
	}
	return nil
}

/* 批量删除 by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) BatchRemove(ctx context.Context, ids []string) error {
	if len(ids) <= 0 {
		return ErrEmptyList
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	args := make([]any, 0, len(ids)+1)
	args = append(args, now)
	ph := make([]string, len(ids))
	for i, id := range ids {
		if id == "" {
			return fmt.Errorf("第%d个ID为空", i+1)
		}
		ph[i], args = fmt.Sprintf("$%d", i+2), append(args, id)
	}
	sql := fmt.Sprintf(`UPDATE %s SET isdeleted=1,utime=$1 WHERE isdeleted=0 AND id IN (%s)`, b.table, strings.Join(ph, ","))
	res, err := b.db.Exec(ctx, sql, args...)
	if err != nil {
		Logger("[BatchRemove][ERROR] : %v", err)
		return err
	}
	if rows, _ := res.RowsAffected(); rows <= 0 {
		return ErrRecordNotFound
	}
	return nil
}

/* 构建查询条件 by:Leftyer dt:2026-10-13 */
func BuildWhere(id string, idIn []string, beginCTime string, endCTime string, sb *strings.Builder) []any {
	var (
		params []any
		ph     int
		next   = func() string { ph++; return fmt.Sprintf("$%d", ph) }
	)
	if id != "" {
		params = append(params, id)
		sb.WriteString(` AND t.id = `)
		sb.WriteString(next())
	}
	if len(idIn) > 0 {
		placeholders := make([]string, len(idIn))
		for i := range idIn {
			placeholders[i] = next()
			params = append(params, idIn[i])
		}
		sb.WriteString(` AND t.id IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
	}
	if beginCTime != "" && endCTime != "" {
		params = append(params, beginCTime, endCTime)
		sb.WriteString(` AND t.ctime BETWEEN `)
		sb.WriteString(next())
		sb.WriteString(` AND `)
		sb.WriteString(next())
	} else {
		if beginCTime != "" {
			params = append(params, beginCTime)
			sb.WriteString(` AND t.ctime >= `)
			sb.WriteString(next())
		}
		if endCTime != "" {
			params = append(params, endCTime)
			sb.WriteString(` AND t.ctime <= `)
			sb.WriteString(next())
		}
	}
	return params
}

// -----------------------------------------------------------------------------
// 内部函数
// -----------------------------------------------------------------------------

/* 获取表名 by:Leftyer dt:2026-10-13 */
func getTable(tb string) string { return fmt.Sprintf(` %s AS t `, tb) }

/* 默认sql by:Leftyer dt:2026-10-13 */
func getDefaultSql(tb string) string {
	return fmt.Sprintf(` %s WHERE %s `, getTable(tb), isdeletedWhere)
}

/* 排序 by:Leftyer dt:2026-10-13 */
func getOrderBySql(dto any) string {
	rv := reflect.ValueOf(dto)
	var sortField, sortDir string

	fSortField := rv.FieldByName("SortField")
	if fSortField.IsValid() && fSortField.Kind() == reflect.String {
		sortField = fSortField.String()
	}
	fSortOrder := rv.FieldByName("SortType")
	if fSortOrder.IsValid() && fSortOrder.Kind() == reflect.String {
		sortDir = strings.ToLower(fSortOrder.String())
	}

	defaultOrder := ` ORDER BY ctime DESC `
	if sortField == "" {
		return defaultOrder
	}
	dir := "DESC"
	if sortDir == "asc" {
		dir = "ASC"
	}
	return fmt.Sprintf(` ORDER BY %s %s `, sortField, dir)
}

/* 获取分页参数 by:Leftyer dt:2026-10-13 */
func getPaginationParams(dto any) (int, int) {
	rv := reflect.ValueOf(dto)
	pi, ps := rv.FieldByName("Page_Index"), rv.FieldByName("Page_Size")
	if pi.IsValid() && ps.IsValid() {
		return int(pi.Int()), int(ps.Int())
	}
	return 0, 0
}

/* 反射展开所有结构体字段 by:Leftyer dt:2026-10-13 */
func expandStructAllFields[T any](model *T) []any {
	var dest []any
	rv := reflect.ValueOf(model).Elem()
	walkDBFields(rv, func(_ string, value reflect.Value) {
		dest = append(dest, value.Addr().Interface())
	})
	return dest
}

func walkDBFields(value reflect.Value, fn func(string, reflect.Value)) {
	typ := value.Type()
	for i := range typ.NumField() {
		field, current := typ.Field(i), value.Field(i)
		if field.Anonymous && current.Kind() == reflect.Struct {
			walkDBFields(current, fn)
			continue
		}

		tag := field.Tag.Get("db")
		if idx := strings.IndexByte(tag, ','); idx >= 0 {
			tag = tag[:idx]
		}
		if tag != "" && tag != "-" {
			fn(tag, current)
		}
	}
}

/* 反射设置结构体字段值 by:Leftyer dt:2026-10-13 */
func setField(v reflect.Value, name string, val any) {
	f := v.FieldByName(name)
	if !f.IsValid() || !f.CanSet() {
		return
	}
	switch f.Kind() {
	case reflect.String:
		if v, ok := val.(string); ok {
			f.SetString(v)
		}
	case reflect.Int, reflect.Int64:
		switch v := val.(type) {
		case int:
			f.SetInt(int64(v))
		case int64:
			f.SetInt(v)
		}
	}
}

/* 生成SQL参数占位符 by:Leftyer dt:2026-10-13 */
func buildPlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	ph := make([]string, n)
	for i := range n {
		ph[i] = fmt.Sprintf("$%d", i+1)
	}
	return strings.Join(ph, ",")
}

/* 反射展开结构体所有可插入字段（用于INSERT） by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) expandFieldsForInsert(model *T) ([]string, []any, error) {
	if model == nil {
		return nil, nil, fmt.Errorf("model 不能为空")
	}

	rv := reflect.ValueOf(model).Elem()
	base := rv.FieldByName("BaseEntity")
	if !base.IsValid() {
		return nil, nil, ErrEntityBase
	}

	fields := []string{"id", "ctime", "utime", "isdeleted"}
	values := []any{
		base.FieldByName("Id").String(),
		base.FieldByName("CTime").String(),
		base.FieldByName("UTime").String(),
		base.FieldByName("IsDeleted").Int(),
	}

	walkDBFields(rv, func(tag string, value reflect.Value) {
		switch tag {
		case "id", "ctime", "utime", "isdeleted":
			return
		}
		fields = append(fields, tag)
		values = append(values, value.Interface())
	})

	return fields, values, nil
}

/* 反射展开结构体所有可更新字段（用于UPDATE） by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) expandFieldsForUpdate(model *T) ([]string, []any, error) {
	if model == nil {
		return nil, nil, fmt.Errorf("model 不能为空")
	}

	rv := reflect.ValueOf(model).Elem()
	base := rv.FieldByName("BaseEntity")
	if !base.IsValid() {
		return nil, nil, ErrEntityBase
	}

	var (
		sets   []string
		values []any
	)
	walkDBFields(rv, func(tag string, value reflect.Value) {
		switch tag {
		case "id", "ctime", "isdeleted":
			return
		}
		sets = append(sets, fmt.Sprintf("%s = $%d", tag, len(values)+1))
		values = append(values, value.Interface())
	})

	return sets, values, nil
}

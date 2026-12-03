/* kitrepository.go Repository-define by:Leftyer dt:2026-10-13 */

package kitrepository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"reflect"
	"regexp"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* 通用列名与列类型：SQL 拼接、列过滤、前端渲染组件都按这组值判断 */
const (
	colCTime      = "ctime"
	colUTime      = "utime"
	colIsDeleted  = "isdeleted"
	colTypeString = "string"
)

/* 单条查询的统一成功文案，与 pkg/morekit 的 msgQueryOK 保持同一措辞 */
const msgQueryOK = "查询成功"

/* 审计时间字段的统一格式，动态表与业务表共用 */
const timeLayout = "2006-01-02 15:04:05"

/* Global DB manager singletons; populated via injector, never constructed inside repository layer dt:2026-10-14 */
var (
	DBManager   kitdb.DBer /* sqlite */
	PGDBManager kitdb.DBer /* postgresql */
)

/* SetDBManager: inject the sqlite handle (call once during app bootstrap) by:Leftyer dt:2026-10-14 */
func SetDBManager(db kitdb.DBer) { DBManager = db }

/* SetPGDBManager: inject the postgresql handle (call once during app bootstrap) by:Leftyer dt:2026-10-14 */
func SetPGDBManager(db kitdb.DBer) { PGDBManager = db }

/* Soft-delete WHERE clause constant by:Leftyer dt:2026-10-13 */
const isdeletedWhere = ` t.isdeleted = 0 `

/* Centralized sentinel errors for repository layer by:Leftyer dt:2026-10-13 */
var (
	ErrRecordNotFound = errors.New("记录不存在！")
	ErrEmptyList      = errors.New("列表为空！")
	ErrInvalidID      = errors.New("ID不能为空！")
	ErrEntityBase     = errors.New("实体必须嵌入BaseEntity")
)

/* Repository logger; defaults to log.Printf, overridable by consumer by:Leftyer dt:2026-10-13 */
var Logger = log.Printf

/* IBaseRepository: generic CRUD contract (T=entity, DTO=query model) by:Leftyer dt:2026-10-13 */
type IBaseRepository[T any, DTO any] interface {
	GetSingle(ctx context.Context, dto DTO) (*T, error)
	GetList(ctx context.Context, dto DTO) ([]*T, error)
	GetCount(ctx context.Context, dto DTO) (int64, error)
	GetPage(ctx context.Context, dto DTO) (kitutility.PageResult[T], error)

	Add(ctx context.Context, model *T) error
	Edit(ctx context.Context, model *T) error
	Remove(ctx context.Context, id string) error
	BatchRemove(ctx context.Context, ids []string) error
}

/* Generic base repository holding db handle, table name and DTO where-builder by:Leftyer dt:2026-10-13 */
type BaseRepository[T any, DTO any] struct {
	db           kitdb.DBer
	table        string
	whereBuilder WhereBuilder[DTO]
}

/* WhereBuilder: consumer-implemented fn to assemble WHERE clauses from DTO by:Leftyer dt:2026-10-13 */
type WhereBuilder[DTO any] func(dto DTO, sb *strings.Builder) ([]any, error)

/* Constructor: instantiate a typed BaseRepository by:Leftyer dt:2026-10-13 */
func BaseRepo[T any, DTO any](db kitdb.DBer, tableName string, builder WhereBuilder[DTO]) *BaseRepository[T, DTO] {
	return &BaseRepository[T, DTO]{db: db, table: tableName, whereBuilder: builder}
}

func (b *BaseRepository[T, DTO]) buildQuery(dto DTO, selectSQL string) (string, []any, error) {
	var sb strings.Builder
	fmt.Fprintf(&sb, selectSQL, getDefaultSql(b.table))
	args, err := b.whereBuilder(dto, &sb)
	return sb.String(), args, err
}

/* Fetch exactly one row by DTO conditions; returns ErrRecordNotFound on empty result by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) GetSingle(ctx context.Context, dto DTO) (*T, error) {
	query, args, err := b.buildQuery(dto, `SELECT * FROM %s `)
	if err != nil {
		Logger("[GetSingle][ERROR] : %v", err)
		return nil, err
	}
	query += ` LIMIT 1`
	var model T
	if err := b.db.QueryRow(ctx, query, args...).Scan(expandStructAllFields(&model)...); err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		Logger("[GetSingle][ERROR] : %v", err)
		return nil, err
	}
	return &model, nil
}

/* Count total rows matching DTO conditions by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) GetCount(ctx context.Context, dto DTO) (int64, error) {
	query, args, err := b.buildQuery(dto, `SELECT COUNT(1) FROM %s `)
	if err != nil {
		Logger("[GetCount][ERROR] : %v", err)
		return 0, err
	}
	var total int64
	return total, b.db.QueryRow(ctx, query, args...).Scan(&total)
}

/* Query unordered list; applies ORDER BY + optional LIMIT/OFFSET from pagination DTO by:Leftyer dt:2026-10-13 */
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
	defer func() { _ = rows.Close() }()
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

/* Paged query using COUNT(*) OVER(); default page=1, size=8 by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) GetPage(ctx context.Context, dto DTO) (kitutility.PageResult[T], error) {
	query, args, err := b.buildQuery(dto, `SELECT *, COUNT(*) OVER() AS total FROM %s `)
	if err != nil {
		Logger("[GetPage][ERROR] : %v", err)
		return kitutility.PageResult[T]{}, err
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
		return kitutility.PageResult[T]{}, err
	}
	defer func() { _ = rows.Close() }()
	var res kitutility.PageResult[T]
	for rows.Next() {
		var item T
		scanDest := append(expandStructAllFields(&item), &res.Total)
		if err := rows.Scan(scanDest...); err != nil {
			Logger("[GetPage][ERROR] : %v", err)
			return kitutility.PageResult[T]{}, err
		}
		res.List = append(res.List, &item)
	}
	return res, rows.Err()
}

/* Insert new entity; auto-fill Id(v7)/CTime/UTime/IsDeleted via reflection by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) Add(ctx context.Context, model *T) error {
	if model == nil {
		return fmt.Errorf("model 不能为空")
	}
	now := time.Now().Format(timeLayout)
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
		return fmt.Errorf("组装 %s 表新增字段: %w", b.table, err)
	}

	_, err = b.db.Exec(ctx, fmt.Sprintf(
		`INSERT INTO %s (%s) VALUES (%s)`, b.table, strings.Join(fields, ","), kitdb.Placeholders(len(fields)),
	), values...)
	if err != nil {
		Logger("[Add][ERROR] : %v", err)
		return fmt.Errorf("写入 %s 表记录: %w", b.table, err)
	}
	return nil
}

/* Update existing entity; refresh UTime, reject when Id is empty by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) Edit(ctx context.Context, model *T) error {
	if model == nil {
		return fmt.Errorf("model 不能为空")
	}
	rv := indirectValue(reflect.ValueOf(model))
	if rv.Kind() != reflect.Struct {
		return ErrEntityBase
	}
	base := rv.FieldByName("BaseEntity")
	if !base.IsValid() {
		return ErrEntityBase
	}
	id := base.FieldByName("Id").String()
	if id == "" {
		return ErrInvalidID
	}
	now := time.Now().Format(timeLayout)
	setField(base, "UTime", now)
	sets, values, err := b.expandFieldsForUpdate(model)
	if err != nil {
		Logger("[Edit][ERROR] : %v", err)
		return fmt.Errorf("组装 %s 表更新字段: %w", b.table, err)
	}
	values = append(values, id)
	result, err := b.db.Exec(ctx, fmt.Sprintf(
		`UPDATE %s SET %s WHERE id = $%d AND isdeleted = 0`, b.table, strings.Join(sets, ", "), len(values),
	), values...)
	if err != nil {
		Logger("[Edit][ERROR] : %v", err)
		return fmt.Errorf("更新 %s 表记录 %s: %w", b.table, id, err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		Logger("[Edit][ERROR] : %v", err)
		return fmt.Errorf("读取 %s 表更新结果 %s: %w", b.table, id, err)
	}
	if rows <= 0 {
		return ErrRecordNotFound
	}
	return nil
}

/* Soft-delete single record by id by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) Remove(ctx context.Context, id string) error {
	if id == "" {
		return ErrInvalidID
	}
	now := time.Now().Format(timeLayout)
	res, err := b.db.Exec(
		ctx, fmt.Sprintf(`UPDATE %s SET isdeleted = 1, utime = $1 WHERE isdeleted = 0 AND id = $2`, b.table), now, id,
	)
	if err != nil {
		Logger("[Remove][ERROR] : %v", err)
		return fmt.Errorf("删除 %s 表记录 %s: %w", b.table, id, err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		Logger("[Remove][ERROR] : %v", err)
		return fmt.Errorf("读取 %s 表删除结果 %s: %w", b.table, id, err)
	}
	if rows <= 0 {
		return ErrRecordNotFound
	}
	return nil
}

/* Soft-delete multiple records by id list; rejects empty list by:Leftyer dt:2026-10-13 */
func (b *BaseRepository[T, DTO]) BatchRemove(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return ErrEmptyList
	}
	now := time.Now().Format(timeLayout)
	args := make([]any, 0, len(ids)+1)
	args = append(args, now)
	ph := make([]string, len(ids))
	for i, id := range ids {
		if id == "" {
			return fmt.Errorf("第%d个ID为空", i+1)
		}
		ph[i] = fmt.Sprintf("$%d", i+2)
		args = append(args, id)
	}
	sql := fmt.Sprintf(
		`UPDATE %s SET isdeleted=1,utime=$1 WHERE isdeleted=0 AND id IN (%s)`, b.table, strings.Join(ph, ","),
	)
	res, err := b.db.Exec(ctx, sql, args...)
	if err != nil {
		Logger("[BatchRemove][ERROR] : %v", err)
		return fmt.Errorf("批量删除 %s 表记录: %w", b.table, err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		Logger("[BatchRemove][ERROR] : %v", err)
		return fmt.Errorf("读取 %s 表批量删除结果: %w", b.table, err)
	}
	if rows <= 0 {
		return ErrRecordNotFound
	}
	return nil
}

/* Assemble common WHERE fragments: id / idIn / ctime range; returns positional params by:Leftyer dt:2026-10-13 */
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

/*##################################### Internal helpers Begin #####################################*/

/* Alias table as t by:Leftyer dt:2026-10-13 */
func getTable(tb string) string { return fmt.Sprintf(` %s AS t `, tb) }

/* Default FROM..WHERE skeleton with soft-delete predicate by:Leftyer dt:2026-10-13 */
func getDefaultSql(tb string) string {
	return fmt.Sprintf(` %s WHERE %s `, getTable(tb), isdeletedWhere)
}

/* sortFieldRegex 仅允许合法列标识符，防止 ORDER BY 注入 by:Leftyer dt:2026-10-15 */
var sortFieldRegex = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

/* Resolve ORDER BY from DTO.SortField / SortType; SortField may hold a comma-separated column list, default ctime DESC by:Leftyer dt:2026-12-03 */
func getOrderBySql(dto any) string {
	defaultOrder := ` ORDER BY ctime DESC `
	rv := indirectValue(reflect.ValueOf(dto))
	if rv.Kind() != reflect.Struct {
		return defaultOrder
	}
	var sortField, sortDir string

	fSortField := rv.FieldByName("SortField")
	if fSortField.IsValid() && fSortField.Kind() == reflect.String {
		sortField = fSortField.String()
	}
	fSortOrder := rv.FieldByName("SortType")
	if fSortOrder.IsValid() && fSortOrder.Kind() == reflect.String {
		sortDir = strings.ToLower(fSortOrder.String())
	}
	if sortField == "" {
		return defaultOrder
	}
	dir := "DESC"
	if sortDir == "asc" {
		dir = "ASC"
	}
	fields := strings.Split(sortField, ",")
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if !sortFieldRegex.MatchString(field) {
			return defaultOrder
		}
		parts = append(parts, field+` `+dir)
	}
	return ` ORDER BY ` + strings.Join(parts, `, `) + ` `
}

/* Extract Page_Index / Page_Size from DTO via reflection by:Leftyer dt:2026-10-13 */
func getPaginationParams(dto any) (int, int) {
	rv := indirectValue(reflect.ValueOf(dto))
	if rv.Kind() != reflect.Struct {
		return 0, 0
	}
	pi, ps := rv.FieldByName("Page_Index"), rv.FieldByName("Page_Size")
	if pi.IsValid() && ps.IsValid() {
		return int(pi.Int()), int(ps.Int())
	}
	return 0, 0
}

/* indirectValue 解引用到非指针值；nil 指针返回零值，调用方按 Kind 判断 */
func indirectValue(rv reflect.Value) reflect.Value {
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return reflect.Value{}
		}
		rv = rv.Elem()
	}
	return rv
}

/* Flatten all db-tagged struct fields into scan destinations by:Leftyer dt:2026-10-13 */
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

/* Set exported BaseEntity field via reflection; no-op when unexported/missing by:Leftyer dt:2026-10-13 */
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

/* Collect insertable fields: always id/ctime/utime/isdeleted first, then db-tagged biz fields */
func (b *BaseRepository[T, DTO]) expandFieldsForInsert(model *T) ([]string, []any, error) {
	if model == nil {
		return nil, nil, fmt.Errorf("model 不能为空")
	}

	rv := reflect.ValueOf(model).Elem()
	base := rv.FieldByName("BaseEntity")
	if !base.IsValid() {
		return nil, nil, ErrEntityBase
	}

	fields := []string{"id", colCTime, colUTime, colIsDeleted}
	values := []any{
		base.FieldByName("Id").String(),
		base.FieldByName("CTime").String(),
		base.FieldByName("UTime").String(),
		base.FieldByName("IsDeleted").Int(),
	}

	walkDBFields(rv, func(tag string, value reflect.Value) {
		switch tag {
		case "id", colCTime, colUTime, colIsDeleted:
			return
		}
		fields = append(fields, tag)
		values = append(values, value.Interface())
	})

	return fields, values, nil
}

/* Collect updatable SET fragments; skip id/ctime/isdeleted, refresh only biz + utime handled upstream dt:2026-10-13 */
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
		case "id", colCTime, colIsDeleted:
			return
		}
		sets = append(sets, fmt.Sprintf("%s = $%d", tag, len(values)+1))
		values = append(values, value.Interface())
	})

	return sets, values, nil
}

/*##################################### Internal helpers End #####################################*/

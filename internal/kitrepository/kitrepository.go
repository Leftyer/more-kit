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
	"sync"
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
	if base, err := baseEntity(reflect.ValueOf(model).Elem()); err == nil {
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
	base, err := baseEntity(rv)
	if err != nil {
		return err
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

/* toAnySlice 把同类型切片转成 []any，供 IN 条件统一绑定 */
func toAnySlice[T any](vs []T) []any {
	out := make([]any, len(vs))
	for i, v := range vs {
		out[i] = v
	}
	return out
}

/* Where 累积 WHERE 片段与位置参数，取代各仓储自行维护的 ph/next 闭包 by:Leftyer dt:2026-12-03 */
type Where struct {
	sb   *strings.Builder
	args []any
}

/* NewWhere 绑定目标 SQL 构造器 */
func NewWhere(sb *strings.Builder) *Where { return &Where{sb: sb} }

/* NewWhereFrom 复用已绑定参数，供 BuildWhere 之后继续追加条件 */
func NewWhereFrom(sb *strings.Builder, args []any) *Where { return &Where{sb: sb, args: args} }

/* Arg 追加参数并返回其 $n 占位符，供复合条件原样拼接 */
func (w *Where) Arg(v any) string {
	w.args = append(w.args, v)
	return fmt.Sprintf("$%d", len(w.args))
}

/* Raw 原样写入 SQL 片段 */
func (w *Where) Raw(sql string) *Where {
	w.sb.WriteString(sql)
	return w
}

/* Eq 追加 AND t.col = $n，空值照常绑定 */
func (w *Where) Eq(col string, v any) *Where {
	w.sb.WriteString(" AND t." + col + " = ")
	w.sb.WriteString(w.Arg(v))
	return w
}

/* Str 同 Eq，空串视为不参与过滤 */
func (w *Where) Str(col, v string) *Where {
	if v == "" {
		return w
	}
	return w.Eq(col, v)
}

/* Int 同 Eq，非正数视为不参与过滤（DTO 约定 0 表示不过滤） */
func (w *Where) Int(col string, v int) *Where {
	if v <= 0 {
		return w
	}
	return w.Eq(col, v)
}

/* Int64 同 Int，覆盖 int64 字段 */
func (w *Where) Int64(col string, v int64) *Where {
	if v <= 0 {
		return w
	}
	return w.Eq(col, v)
}

/* In 追加 AND t.col IN ($n,...)，空列表跳过 */
func (w *Where) In(col string, vs []string) *Where {
	return w.InAny(col, toAnySlice(vs))
}

/* Ints 同 In，覆盖 []int 字段 */
func (w *Where) Ints(col string, vs []int) *Where {
	return w.InAny(col, toAnySlice(vs))
}

/* InAny 追加 AND t.col IN ($n,...)，空列表跳过 */
func (w *Where) InAny(col string, vs []any) *Where {
	if len(vs) == 0 {
		return w
	}
	ph := make([]string, len(vs))
	for i, v := range vs {
		ph[i] = w.Arg(v)
	}
	w.sb.WriteString(" AND t." + col + " IN (" + strings.Join(ph, ", ") + ")")
	return w
}

/* Like 追加 AND t.col LIKE $n，自动补 % */
func (w *Where) Like(col, v string) *Where {
	if v == "" {
		return w
	}
	w.sb.WriteString(" AND t." + col + " LIKE " + w.Arg("%"+v+"%"))
	return w
}

/* OrLike 供 Group 内使用，追加 OR t.col LIKE $n */
func (w *Where) OrLike(col, v string) *Where {
	if v == "" {
		return w
	}
	w.sb.WriteString(" OR t." + col + " LIKE " + w.Arg("%"+v+"%"))
	return w
}

/* Group 以 (1=0 ... ) 承载多字段模糊 OR；组内无条件时不写入任何片段 */
func (w *Where) Group(fn func(g *Where)) *Where {
	inner := &Where{sb: &strings.Builder{}, args: w.args}
	fn(inner)
	w.args = inner.args
	if inner.sb.Len() == 0 {
		return w
	}
	w.sb.WriteString(" AND (1=0 " + inner.sb.String() + " ) ")
	return w
}

/* Between 追加 AND t.col BETWEEN $n AND $n，单端为空时退化为 >= 或 <= */
func (w *Where) Between(col, from, to string) *Where {
	switch {
	case from != "" && to != "":
		w.sb.WriteString(" AND t." + col + " BETWEEN " + w.Arg(from) + " AND " + w.Arg(to))
	case from != "":
		w.sb.WriteString(" AND t." + col + " >= " + w.Arg(from))
	case to != "":
		w.sb.WriteString(" AND t." + col + " <= " + w.Arg(to))
	}
	return w
}

/* Assemble common WHERE fragments: id / idIn / ctime range; returns positional params by:Leftyer dt:2026-10-13 */
func BuildWhere(id string, idIn []string, beginCTime string, endCTime string, sb *strings.Builder) []any {
	w := NewWhere(sb).Str("id", id).In("id", idIn).Between("ctime", beginCTime, endCTime)
	return w.args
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
	fields := dbFields(reflect.TypeOf(model).Elem())
	rv := reflect.ValueOf(model).Elem()
	dest := make([]any, 0, len(fields))
	for _, f := range fields {
		/* 缓存的是索引路径而不是字段值，扫描目标仍需按行取地址 */
		dest = append(dest, rv.FieldByIndex(f.path).Addr().Interface())
	}
	return dest
}

/* dbField 一个带 db 标签的字段：列名 + 索引路径 */
type dbField struct {
	tag  string
	path []int
}

/* dbFieldCache 按类型缓存字段索引路径，避免每行扫描都重新解析结构体标签 */
var dbFieldCache sync.Map /* map[reflect.Type][]dbField */

/* dbFields 取类型对应的 db 字段表，首次解析后常驻缓存 */
func dbFields(typ reflect.Type) []dbField {
	if cached, ok := dbFieldCache.Load(typ); ok {
		return cached.([]dbField)
	}
	var fields []dbField
	collectDBFields(typ, nil, &fields)
	dbFieldCache.Store(typ, fields)
	return fields
}

/* collectDBFields 递归展开内嵌结构体，拼出到叶子字段的索引路径 */
func collectDBFields(typ reflect.Type, prefix []int, out *[]dbField) {
	for i := range typ.NumField() {
		field := typ.Field(i)
		path := make([]int, len(prefix)+1)
		copy(path, prefix)
		path[len(prefix)] = i
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			collectDBFields(field.Type, path, out)
			continue
		}
		tag := field.Tag.Get("db")
		if idx := strings.IndexByte(tag, ','); idx >= 0 {
			tag = tag[:idx]
		}
		if tag != "" && tag != "-" {
			*out = append(*out, dbField{tag: tag, path: path})
		}
	}
}

func walkDBFields(value reflect.Value, fn func(string, reflect.Value)) {
	for _, f := range dbFields(value.Type()) {
		fn(f.tag, value.FieldByIndex(f.path))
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

/* baseEntity 取内嵌 BaseEntity 字段，缺失即非法实体 by:Leftyer dt:2026-12-03 */
func baseEntity(rv reflect.Value) (reflect.Value, error) {
	base := rv.FieldByName("BaseEntity")
	if !base.IsValid() {
		return base, ErrEntityBase
	}
	return base, nil
}

/* Collect insertable fields: always id/ctime/utime/isdeleted first, then db-tagged biz fields */
func (b *BaseRepository[T, DTO]) expandFieldsForInsert(model *T) ([]string, []any, error) {
	rv := reflect.ValueOf(model).Elem()
	base, err := baseEntity(rv)
	if err != nil {
		return nil, nil, err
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

/* Collect updatable SET fragments; skip id/ctime/isdeleted, utime is refreshed by Edit by:Leftyer dt:2026-12-03 */
func (b *BaseRepository[T, DTO]) expandFieldsForUpdate(model *T) ([]string, []any, error) {
	rv := reflect.ValueOf(model).Elem()
	if _, err := baseEntity(rv); err != nil {
		return nil, nil, err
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

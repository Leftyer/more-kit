/** kitrepository.go 泛型仓储：查询 / 分页 / 增删改与反射字段缓存 by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Leftyer/more-kit/internal/kitdb"
	"github.com/Leftyer/more-kit/internal/kitutility"
)

/** 通用列名与列类型：SQL 拼接、列过滤、前端渲染组件都按这组值判断；ColCTime 是全生态唯一真源 by:Leftyer dt:2026-12-22 */
const (
	ColCTime      = `ctime`
	colUTime      = `utime`
	colIsDeleted  = `isdeleted`
	colTypeString = `string`
)

/** 单条查询的统一成功文案：全生态唯一真源，pkg/morekit 只引用本常量，禁止再写字面量 by:Leftyer dt:2026-12-22 */
const MsgQueryOK = `查询成功`

/** 审计时间字段的统一格式，动态表与业务表共用 by:Leftyer dt:2024-08-06 */
const TimeLayout = `2006-01-02 15:04:05`

/** 全局库句柄单例，由宿主注入，仓储层内部从不自行构造 by:Leftyer dt:2024-08-06 */
var (
	DBManager   kitdb.DBer /** sqlite 句柄 by:Leftyer dt:2026-12-23 */
	PGDBManager kitdb.DBer /** postgresql 句柄 by:Leftyer dt:2026-12-23 */
)

/** 注入 sqlite 句柄，应用启动时调用一次 by:Leftyer dt:2024-08-06 */
func SetDBManager(db kitdb.DBer) { DBManager = db }

/** 注入 postgresql 句柄，应用启动时调用一次 by:Leftyer dt:2024-08-06 */
func SetPGDBManager(db kitdb.DBer) { PGDBManager = db }

/** 软删过滤条件常量 by:Leftyer dt:2024-08-06 */
const isdeletedWhere = ` t.isdeleted = 0 `

/** 仓储层统一哨兵错误 by:Leftyer dt:2024-08-06 */
var (
	ErrRecordNotFound = errors.New(`记录不存在！`)
	ErrEmptyList      = errors.New(`列表为空！`)
	ErrInvalidID      = errors.New(`ID不能为空！`)
	ErrEntityBase     = errors.New(`实体必须嵌入BaseEntity`)
	ErrDBUnavailable  = errors.New(`数据库未初始化`)
	/** 页参为负数时拒绝执行，避免被解释成“不分页”一次拉全表 by:Leftyer dt:2026-12-20 */
	ErrInvalidPagination = errors.New(`分页参数非法`)
)

/** 仓储的库句柄由宿主启动时注入，未注入时所有方法都要早退，不能等到调用空接口才 panic by:Leftyer dt:2024-08-06 */
func (b *BaseRepository[T, DTO]) ensureDB() error {
	if b.db == nil {
		Logger(`[BaseRepository][ERROR] : 数据库未初始化，表 %s 的操作已拒绝`, b.table)
		return ErrDBUnavailable
	}
	return nil
}

/** 仓储层日志函数，默认 log.Printf，可由调用方替换 by:Leftyer dt:2024-08-06 */
var Logger = log.Printf

/** 泛型增删改查契约（T 为实体，DTO 为查询模型） by:Leftyer dt:2024-08-06 */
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

/** 基础仓储：持有库句柄、表名与条件构建函数 by:Leftyer dt:2024-08-06 */
type BaseRepository[T any, DTO any] struct {
	db           kitdb.DBer
	table        string
	whereBuilder WhereBuilder[DTO]
}

/** 由调用方实现，负责把 DTO 拼成 WHERE 条件与占位参数 by:Leftyer dt:2024-08-06 */
type WhereBuilder[DTO any] func(dto DTO, sb *strings.Builder) ([]any, error)

/** 构造指定类型的仓储 by:Leftyer dt:2024-08-06 */
func BaseRepo[T any, DTO any](db kitdb.DBer, tableName string, builder WhereBuilder[DTO]) *BaseRepository[T, DTO] {
	return &BaseRepository[T, DTO]{db: db, table: tableName, whereBuilder: builder}
}

/** 拼 SELECT 语句并收集 WHERE 参数 by:Leftyer dt:2024-08-06 */
func (b *BaseRepository[T, DTO]) buildQuery(dto DTO, selectSQL string) (string, []any, error) {
	var sb strings.Builder
	fmt.Fprintf(&sb, selectSQL, getDefaultSql(b.table))
	args, err := b.whereBuilder(dto, &sb)
	return sb.String(), args, err
}

/** 统一 ensureDB 与拼 SELECT，失败按调用方 tag 打点后原样返回 by:Leftyer dt:2024-08-06 */
func (b *BaseRepository[T, DTO]) selectQuery(dto DTO, selectSQL, tag string) (string, []any, error) {
	if err := b.ensureDB(); err != nil {
		return ``, nil, err
	}
	query, args, err := b.buildQuery(dto, selectSQL)
	if err != nil {
		Logger(`[%s][ERROR] : %v`, tag, err)
	}
	return query, args, err
}

/** 按条件查一条，无结果返回 ErrRecordNotFound by:Leftyer dt:2024-08-06 */
func (b *BaseRepository[T, DTO]) GetSingle(ctx context.Context, dto DTO) (*T, error) {
	query, args, err := b.selectQuery(dto, `SELECT * FROM %s `, `GetSingle`)
	if err != nil {
		return nil, err
	}
	query += ` LIMIT 1`
	var model T
	if err := b.db.QueryRow(ctx, query, args...).Scan(expandStructAllFields(&model)...); err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		Logger(`[GetSingle][ERROR] : %v`, err)
		return nil, err
	}
	return &model, nil
}

/** 统计符合条件的总行数 by:Leftyer dt:2024-08-06 */
func (b *BaseRepository[T, DTO]) GetCount(ctx context.Context, dto DTO) (int64, error) {
	query, args, err := b.selectQuery(dto, `SELECT COUNT(1) FROM %s `, `GetCount`)
	if err != nil {
		return 0, err
	}
	var total int64
	return total, b.db.QueryRow(ctx, query, args...).Scan(&total)
}

/** 列表查询，按 DTO 追加 ORDER BY 与可选 LIMIT/OFFSET by:Leftyer dt:2024-08-06 */
func (b *BaseRepository[T, DTO]) GetList(ctx context.Context, dto DTO) ([]*T, error) {
	query, args, err := b.selectQuery(dto, `SELECT * FROM %s `, `GetList`)
	if err != nil {
		return nil, err
	}
	query += getOrderBySql(dto)
	idx, size := getPaginationParams(dto)
	/** 负数页参一律拒绝：历史实现把 pageSize 当“大于 0 才分页”，传 -1 等于把整表拉出来 by:Leftyer dt:2026-12-20 */
	if idx < 0 || size < 0 {
		return nil, ErrInvalidPagination
	}
	if idx > 0 && size > 0 {
		if size > MaxPageSize {
			size = MaxPageSize
		}
		if idx > maxPageIndex {
			idx = maxPageIndex
		}
		query += fmt.Sprintf(` LIMIT %d OFFSET %d `, size, (idx-1)*size)
	}
	rows, err := b.db.Query(ctx, query, args...)
	if err != nil {
		Logger(`[GetList][ERROR] : %v`, err)
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var list []*T
	for rows.Next() {
		var item T
		if err := rows.Scan(expandStructAllFields(&item)...); err != nil {
			Logger(`[GetList][ERROR] : %v`, err)
			return nil, err
		}
		list = append(list, &item)
	}
	return list, rows.Err()
}

/** 分页查询，用 COUNT(*) OVER() 一次取总数，默认第 1 页每页 8 条 by:Leftyer dt:2024-08-06 */
func (b *BaseRepository[T, DTO]) GetPage(ctx context.Context, dto DTO) (kitutility.PageResult[T], error) {
	query, args, err := b.selectQuery(dto, `SELECT *, COUNT(*) OVER() AS total FROM %s `, `GetPage`)
	if err != nil {
		return kitutility.PageResult[T]{}, err
	}
	query += getOrderBySql(dto)
	idx, size := getPaginationParams(dto)
	/** 页码至少 1；pageSize 仅在非正时取默认 8，超出上限才截断，其余按请求原样执行 by:Leftyer dt:2024-08-06 */
	if idx < 1 {
		idx = 1
	}
	if idx > maxPageIndex {
		idx = maxPageIndex
	}
	switch {
	case size <= 0:
		size = defaultPageSize
	case size > MaxPageSize:
		size = MaxPageSize
	}
	offset := (idx - 1) * size
	args = append(args, size, offset)
	query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := b.db.Query(ctx, query, args...)
	if err != nil {
		Logger(`[GetPage][ERROR] : %v`, err)
		return kitutility.PageResult[T]{}, err
	}
	defer func() { _ = rows.Close() }()
	var res kitutility.PageResult[T]
	for rows.Next() {
		var item T
		scanDest := append(expandStructAllFields(&item), &res.Total)
		if err := rows.Scan(scanDest...); err != nil {
			Logger(`[GetPage][ERROR] : %v`, err)
			return kitutility.PageResult[T]{}, err
		}
		res.List = append(res.List, &item)
	}
	if err := rows.Err(); err != nil {
		return res, err
	}
	/** 页码越过末页时无行可带总数，补一次 COUNT，避免前端拿 Total=0 把页码算错 by:Leftyer dt:2024-08-06 */
	if res.Total == 0 && len(res.List) == 0 {
		if total, countErr := b.GetCount(ctx, dto); countErr != nil {
			Logger(`[GetPage][ERROR] : %v`, countErr)
		} else {
			res.Total = total
		}
	}
	return res, nil
}

/** 校验实体非空、可解引用且内嵌 BaseEntity，返回基类字段值 by:Leftyer dt:2024-08-06 */
func baseOf[T any](model *T) (reflect.Value, error) {
	if model == nil {
		return reflect.Value{}, fmt.Errorf(`model 不能为空`)
	}
	rv := indirectValue(reflect.ValueOf(model))
	if rv.Kind() != reflect.Struct {
		return reflect.Value{}, ErrEntityBase
	}
	return baseEntity(rv)
}

/** 新增实体，反射补齐 Id（v7）、CTime、UTime、IsDeleted by:Leftyer dt:2024-08-06 */
func (b *BaseRepository[T, DTO]) Add(ctx context.Context, model *T) error {
	base, err := baseOf(model)
	if err != nil {
		return err
	}
	now := time.Now().Format(TimeLayout)
	if err := b.ensureDB(); err != nil {
		return err
	}
	setField(base, `Id`, uuid.NewV7().String())
	setField(base, `CTime`, now)
	setField(base, `UTime`, now)
	setField(base, `IsDeleted`, 0)
	fields, values, err := b.expandFieldsForInsert(model)
	if err != nil {
		Logger(`[Add][ERROR] : %v`, err)
		return fmt.Errorf(`组装 %s 表新增字段: %w`, b.table, err)
	}

	_, err = b.db.Exec(ctx, fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)`, b.table, strings.Join(fields, `,`), kitdb.Placeholders(len(fields))), values...)
	if err != nil {
		Logger(`[Add][ERROR] : %v`, err)
		return fmt.Errorf(`写入 %s 表记录: %w`, b.table, err)
	}
	return nil
}

/** 更新实体，刷新 UTime，Id 为空直接拒绝 by:Leftyer dt:2024-08-06 */
func (b *BaseRepository[T, DTO]) Edit(ctx context.Context, model *T) error {
	base, err := baseOf(model)
	if err != nil {
		return err
	}
	id := base.FieldByName(`Id`).String()
	if id == `` {
		return ErrInvalidID
	}
	if err := b.ensureDB(); err != nil {
		return err
	}
	now := time.Now().Format(TimeLayout)
	setField(base, `UTime`, now)
	sets, values, err := b.expandFieldsForUpdate(model)
	if err != nil {
		Logger(`[Edit][ERROR] : %v`, err)
		return fmt.Errorf(`组装 %s 表更新字段: %w`, b.table, err)
	}
	values = append(values, id)
	result, err := b.db.Exec(ctx, fmt.Sprintf(`UPDATE %s SET %s WHERE id = $%d AND isdeleted = 0`, b.table, strings.Join(sets, `, `), len(values)), values...)
	if err != nil {
		Logger(`[Edit][ERROR] : %v`, err)
		return fmt.Errorf(`更新 %s 表记录 %s: %w`, b.table, id, err)
	}
	return ensureAffected(result, b.table, id, `更新`)
}

/** 校验写操作命中行数，0 行按记录不存在返回 by:Leftyer dt:2024-08-06 */
func ensureAffected(res kitdb.DBResult, table, id, action string) error {
	rows, err := res.RowsAffected()
	if err != nil {
		Logger(`[%s][ERROR] : %v`, action, err)
		return fmt.Errorf(`读取 %s 表%s结果 %s: %w`, table, action, id, err)
	}
	if rows <= 0 {
		return ErrRecordNotFound
	}
	return nil
}

/** 按 id 软删除单条 by:Leftyer dt:2024-08-06 */
func (b *BaseRepository[T, DTO]) Remove(ctx context.Context, id string) error {
	if err := b.ensureDB(); err != nil {
		return err
	}
	if id == `` {
		return ErrInvalidID
	}
	now := time.Now().Format(TimeLayout)
	res, err := b.db.Exec(ctx, fmt.Sprintf(`UPDATE %s SET isdeleted = 1, utime = $1 WHERE isdeleted = 0 AND id = $2`, b.table), now, id)
	if err != nil {
		Logger(`[Remove][ERROR] : %v`, err)
		return fmt.Errorf(`删除 %s 表记录 %s: %w`, b.table, id, err)
	}
	return ensureAffected(res, b.table, id, `删除`)
}

/** 单条 IN 的 id 上限；SQLite 默认只允许 999 个绑定变量，留出 utime 的位置 by:Leftyer dt:2024-08-06 */
const batchRemoveChunk = 400

/** 通用分页单页上限：全生态唯一真源，门面与动态表分页都引用它，防前端传超大 pageSize 一次拉全表 by:Leftyer dt:2026-12-22 */
const MaxPageSize = 500

/** 分页缺省每页条数 by:Leftyer dt:2024-08-06 */
const defaultPageSize = 8

/** 页码上限，防超大页码让 OFFSET 在整型乘法里溢出成负值 by:Leftyer dt:2026-12-20 */
const maxPageIndex = 1000000

/** 按 id 列表批量软删除，空列表直接拒绝；超过 SQLite 变量上限时分片执行 by:Leftyer dt:2024-08-06 */
func (b *BaseRepository[T, DTO]) BatchRemove(ctx context.Context, ids []string) error {
	if err := b.ensureDB(); err != nil {
		return err
	}
	if len(ids) == 0 {
		return ErrEmptyList
	}
	/** 先把所有 id 校验完，避免前几片已删、后面才因空 id 报错留下半截 by:Leftyer dt:2024-08-06 */
	for i, id := range ids {
		if id == `` {
			return fmt.Errorf(`第%d个ID为空`, i+1)
		}
	}
	now := time.Now().Format(TimeLayout)
	var total int64
	/** 分片必须同事务：中途失败时前面已软的记录要一起回滚，避免留下半截删除 by:Leftyer dt:2024-08-06 */
	err := kitdb.Transact(ctx, b.db, func(tx kitdb.DBer) error {
		for start := 0; start < len(ids); start += batchRemoveChunk {
			chunk := ids[start:min(start+batchRemoveChunk, len(ids))]
			args, ph := make([]any, 1, len(chunk)+1), make([]string, len(chunk))
			args[0] = now
			for i, id := range chunk {
				ph[i] = `$` + strconv.Itoa(i+2)
				args = append(args, id)
			}
			stmt := fmt.Sprintf(`UPDATE %s SET isdeleted=1,utime=$1 WHERE isdeleted=0 AND id IN (%s)`, b.table, strings.Join(ph, `,`))
			res, err := tx.Exec(ctx, stmt, args...)
			if err != nil {
				Logger(`[BatchRemove][ERROR] : %v`, err)
				return fmt.Errorf(`批量删除 %s 表记录: %w`, b.table, err)
			}
			rows, err := res.RowsAffected()
			if err != nil {
				Logger(`[BatchRemove][ERROR] : %v`, err)
				return fmt.Errorf(`读取 %s 表批量删除结果: %w`, b.table, err)
			}
			total += rows
		}
		return nil
	})
	if err != nil {
		return err
	}
	if total <= 0 {
		return ErrRecordNotFound
	}
	return nil
}

/** 把同类型切片转成 []any，供 IN 条件统一绑定 by:Leftyer dt:2024-08-06 */
func toAnySlice[T any](vs []T) []any {
	out := make([]any, len(vs))
	for i, v := range vs {
		out[i] = v
	}
	return out
}

/** 累积 WHERE 片段与位置参数，取代各仓储自行维护的 ph/next 闭包 by:Leftyer dt:2024-08-06 */
type Where struct {
	sb   *strings.Builder
	args []any
}

/** 绑定目标 SQL 构造器 by:Leftyer dt:2024-08-06 */
func NewWhere(sb *strings.Builder) *Where { return &Where{sb: sb} }

/** 复用已绑定参数，供 BuildWhere 之后继续追加条件 by:Leftyer dt:2024-08-06 */
func NewWhereFrom(sb *strings.Builder, args []any) *Where { return &Where{sb: sb, args: args} }

/** 追加参数并返回其 $n 占位符，供复合条件原样拼接 by:Leftyer dt:2024-08-06 */
func (w *Where) Arg(v any) string {
	w.args = append(w.args, v)
	return `$` + strconv.Itoa(len(w.args))
}

/** 原样写入 SQL 片段 by:Leftyer dt:2024-08-06 */
func (w *Where) Raw(sql string) *Where {
	w.sb.WriteString(sql)
	return w
}

/** 顺序写入片段，避免拼接产生中间字符串 by:Leftyer dt:2024-08-06 */
func (w *Where) write(parts ...string) {
	for _, p := range parts {
		w.sb.WriteString(p)
	}
}

/** 追加 AND t.col = $n，空值照常绑定 by:Leftyer dt:2024-08-06 */
func (w *Where) Eq(col string, v any) *Where {
	w.write(` AND t.`, col, ` = `)
	w.sb.WriteString(w.Arg(v))
	return w
}

/** 同 Eq，空串视为不参与过滤 by:Leftyer dt:2024-08-06 */
func (w *Where) Str(col, v string) *Where {
	if v == `` {
		return w
	}
	return w.Eq(col, v)
}

/** 同 Eq，非正数视为不参与过滤（DTO 约定 0 表示不过滤） by:Leftyer dt:2024-08-06 */
func (w *Where) Int(col string, v int) *Where {
	if v <= 0 {
		return w
	}
	return w.Eq(col, v)
}

/** 同 Int，覆盖 int64 字段 by:Leftyer dt:2024-08-06 */
func (w *Where) Int64(col string, v int64) *Where {
	if v <= 0 {
		return w
	}
	return w.Eq(col, v)
}

/** 追加 AND t.col IN ($n,...)，空列表跳过 by:Leftyer dt:2024-08-06 */
func (w *Where) In(col string, vs []string) *Where {
	return w.InAny(col, toAnySlice(vs))
}

/** 同 In，覆盖 []int 字段 by:Leftyer dt:2024-08-06 */
func (w *Where) Ints(col string, vs []int) *Where {
	return w.InAny(col, toAnySlice(vs))
}

/** 追加 AND t.col IN ($n,...)，空列表跳过 by:Leftyer dt:2024-08-06 */
func (w *Where) InAny(col string, vs []any) *Where {
	if len(vs) == 0 {
		return w
	}
	ph := make([]string, len(vs))
	for i, v := range vs {
		ph[i] = w.Arg(v)
	}
	w.write(` AND t.`, col, ` IN (`, strings.Join(ph, `, `), `)`)
	return w
}

/** 追加 AND t.col LIKE $n，自动补 % by:Leftyer dt:2024-08-06 */
func (w *Where) Like(col, v string) *Where {
	if v == `` {
		return w
	}
	w.write(` AND t.`, col, ` LIKE `, w.Arg(`%`+v+`%`))
	return w
}

/** 供 Group 内使用，追加 OR t.col LIKE $n by:Leftyer dt:2024-08-06 */
func (w *Where) OrLike(col, v string) *Where {
	if v == `` {
		return w
	}
	w.write(` OR t.`, col, ` LIKE `, w.Arg(`%`+v+`%`))
	return w
}

/** 以 (1=0 ... ) 承载多字段模糊 OR；组内无条件时不写入任何片段 by:Leftyer dt:2024-08-06 */
func (w *Where) Group(fn func(g *Where)) *Where {
	inner := &Where{sb: &strings.Builder{}, args: w.args}
	fn(inner)
	w.args = inner.args
	if inner.sb.Len() == 0 {
		return w
	}
	w.write(` AND (1=0 `, inner.sb.String(), ` ) `)
	return w
}

/** 追加 AND t.col BETWEEN $n AND $n，单端为空时退化为 >= 或 <= by:Leftyer dt:2024-08-06 */
func (w *Where) Between(col, from, to string) *Where {
	switch {
	case from != `` && to != ``:
		w.write(` AND t.`, col, ` BETWEEN `, w.Arg(from), ` AND `, w.Arg(to))
	case from != ``:
		w.write(` AND t.`, col, ` >= `, w.Arg(from))
	case to != ``:
		w.write(` AND t.`, col, ` <= `, w.Arg(to))
	}
	return w
}

/** 拼公共条件：id / idIn / ctime 区间，返回占位参数 by:Leftyer dt:2024-08-06 */
func BuildWhere(id string, idIn []string, beginCTime string, endCTime string, sb *strings.Builder) []any {
	w := NewWhere(sb).Str(`id`, id).In(`id`, idIn).Between(`ctime`, beginCTime, endCTime)
	return w.args
}

/**##################################### 内部辅助 开始 ##################################### by:Leftyer dt:2024-08-06 */

/** 默认 FROM..WHERE 骨架，自带软删条件 by:Leftyer dt:2024-08-06 */
func getDefaultSql(tb string) string { return ` ` + tb + ` AS t WHERE ` + isdeletedWhere }

/** 仅允许合法列标识符，防止 ORDER BY 注入 by:Leftyer dt:2024-08-06 */
var sortFieldRegex = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

/** 由 DTO.SortField 与 SortType 生成 ORDER BY；SortField 支持逗号分隔多列，默认 ctime 倒序 by:Leftyer dt:2024-08-06 */
func getOrderBySql(dto any) string {
	defaultOrder := ` ORDER BY ctime DESC `
	rv := indirectValue(reflect.ValueOf(dto))
	if rv.Kind() != reflect.Struct {
		return defaultOrder
	}
	var sortField, sortDir string
	if f := rv.FieldByName(`SortField`); f.IsValid() && f.Kind() == reflect.String {
		sortField = f.String()
	}
	if f := rv.FieldByName(`SortType`); f.IsValid() && f.Kind() == reflect.String {
		sortDir = strings.ToLower(f.String())
	}
	if sortField == `` {
		return defaultOrder
	}
	dir := `DESC`
	if sortDir == `asc` {
		dir = `ASC`
	}
	fields := strings.Split(sortField, `,`)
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

/** 反射取 DTO 的 Page_Index 与 Page_Size，非整型字段按默认值处理而不是 panic by:Leftyer dt:2026-12-20 */
func getPaginationParams(dto any) (int, int) {
	rv := indirectValue(reflect.ValueOf(dto))
	if rv.Kind() != reflect.Struct {
		return 0, 0
	}
	pi, ps := rv.FieldByName(`Page_Index`), rv.FieldByName(`Page_Size`)
	if !pi.IsValid() || !ps.IsValid() {
		return 0, 0
	}
	return intFieldOf(pi), intFieldOf(ps)
}

/** 整型字段取值：Kind 不符返回 0，避免 Int() 对非整型 panic 掉整个进程 by:Leftyer dt:2026-12-20 */
func intFieldOf(v reflect.Value) int {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return int(v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return int(v.Uint())
	}
	return 0
}

/** 解引用到非指针值；nil 指针返回零值，调用方按 Kind 判断 by:Leftyer dt:2024-08-06 */
func indirectValue(rv reflect.Value) reflect.Value {
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return reflect.Value{}
		}
		rv = rv.Elem()
	}
	return rv
}

/** 把带 db 标签的字段摊平成扫描目标 by:Leftyer dt:2024-08-06 */
func expandStructAllFields[T any](model *T) []any {
	fields := dbFields(reflect.TypeFor[T]())
	rv := reflect.ValueOf(model).Elem()
	dest := make([]any, 0, len(fields))
	slots := make([]nullStringSlot, len(fields))
	for i, f := range fields {
		fv := rv.FieldByIndex(f.path)
		if fv.Kind() == reflect.String {
			slots[i] = nullStringSlot{dst: fv}
			dest = append(dest, &slots[i])
			continue
		}
		dest = append(dest, fv.Addr().Interface())
	}
	return dest
}

/** 把 NULL / []byte / string 都收进字符串字段，避免可空列打断整表扫描 by:Leftyer dt:2024-08-06 */
type nullStringSlot struct {
	dst reflect.Value
}

/** 实现 sql.Scanner；NULL 落为空串，与仓储层"空值即空串"的既有约定一致 by:Leftyer dt:2024-08-06 */
func (s *nullStringSlot) Scan(value any) error {
	switch v := value.(type) {
	case nil:
		s.dst.SetString(``)
	case string:
		s.dst.SetString(v)
	case []byte:
		s.dst.SetString(string(v))
	default:
		return fmt.Errorf(`无法把 %T 写入字符串字段`, value)
	}
	return nil
}

/** 一个带 db 标签的字段：列名 + 索引路径 by:Leftyer dt:2024-08-06 */
type dbField struct {
	tag  string
	path []int
}

/** 按类型缓存字段索引路径，避免每行扫描都重新解析结构体标签 by:Leftyer dt:2024-08-06 */
var dbFieldCache sync.Map

/** 取类型对应的 db 字段表，首次解析后常驻缓存 by:Leftyer dt:2024-08-06 */
func dbFields(typ reflect.Type) []dbField {
	if cached, ok := dbFieldCache.Load(typ); ok {
		return cached.([]dbField)
	}
	var fields []dbField
	collectDBFields(typ, nil, &fields)
	dbFieldCache.Store(typ, fields)
	return fields
}

/** 递归展开内嵌结构体，拼出到叶子字段的索引路径 by:Leftyer dt:2024-08-06 */
func collectDBFields(typ reflect.Type, prefix []int, out *[]dbField) {
	for i := range typ.NumField() {
		field := typ.Field(i)
		path := append(slices.Clone(prefix), i)
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			collectDBFields(field.Type, path, out)
			continue
		}
		tag := field.Tag.Get(`db`)
		tag, _, _ = strings.Cut(tag, `,`)
		if tag != `` && tag != `-` {
			*out = append(*out, dbField{tag: tag, path: path})
		}
	}
}

/** 按 db tag 遍历字段并回调 by:Leftyer dt:2024-08-06 */
func walkDBFields(value reflect.Value, fn func(string, reflect.Value)) {
	for _, f := range dbFields(value.Type()) {
		fn(f.tag, value.FieldByIndex(f.path))
	}
}

/** 反射写 BaseEntity 的导出字段，字段缺失或不可写时跳过 by:Leftyer dt:2024-08-06 */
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

/** 取内嵌 BaseEntity 字段，缺失即非法实体 by:Leftyer dt:2024-08-06 */
func baseEntity(rv reflect.Value) (reflect.Value, error) {
	base := rv.FieldByName(`BaseEntity`)
	if !base.IsValid() {
		return base, ErrEntityBase
	}
	for _, name := range []string{`Id`, `CTime`, `UTime`, `IsDeleted`} {
		if !base.FieldByName(name).IsValid() {
			return base, ErrEntityBase
		}
	}
	return base, nil
}

/** 收集可插字段：先固定 id/ctime/utime/isdeleted，再按 db 标签取业务字段 by:Leftyer dt:2024-08-06 */
func (b *BaseRepository[T, DTO]) expandFieldsForInsert(model *T) ([]string, []any, error) {
	rv := reflect.ValueOf(model).Elem()
	base, err := baseEntity(rv)
	if err != nil {
		return nil, nil, err
	}
	idField, ctimeField := base.FieldByName(`Id`), base.FieldByName(`CTime`)
	utimeField, deletedField := base.FieldByName(`UTime`), base.FieldByName(`IsDeleted`)

	fields := []string{`id`, ColCTime, colUTime, colIsDeleted}
	values := []any{
		idField.String(), ctimeField.String(), utimeField.String(), deletedField.Int(),
	}

	walkDBFields(rv, func(tag string, value reflect.Value) {
		switch tag {
		case `id`, ColCTime, colUTime, colIsDeleted:
			return
		}
		fields = append(fields, tag)
		values = append(values, value.Interface())
	})

	return fields, values, nil
}

/** 收集 SET 片段：跳过 id/ctime/isdeleted，utime 由 Edit 刷新 by:Leftyer dt:2024-08-06 */
func (b *BaseRepository[T, DTO]) expandFieldsForUpdate(model *T) ([]string, []any, error) {
	rv := reflect.ValueOf(model).Elem()
	if _, err := baseEntity(rv); err != nil {
		return nil, nil, err
	}

	sets, values := []string{}, []any{}
	walkDBFields(rv, func(tag string, value reflect.Value) {
		switch tag {
		case `id`, ColCTime, colIsDeleted:
			return
		}
		sets = append(sets, tag+` = $`+strconv.Itoa(len(values)+1))
		values = append(values, value.Interface())
	})

	return sets, values, nil
}

/**##################################### 内部辅助 结束 ##################################### by:Leftyer dt:2024-08-06 */

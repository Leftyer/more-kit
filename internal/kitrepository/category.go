/** category.go 动态分类数据仓储（Excel/CSV/JSON 导入导出 + 懒建表） by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/Leftyer/more-kit/internal/kitdb"
	"github.com/Leftyer/more-kit/internal/kitencoding"
	"github.com/Leftyer/more-kit/internal/kitutility"
	"github.com/xuri/excelize/v2"
)

/** 导出模板用的列定义，与前端列配置一致 by:Leftyer dt:2024-08-06 */
type ColumnMeta struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Type  string `json:"type"`
	Width int    `json:"width,omitempty"`
}

/** 标签到导出列的有序映射：键为库列名，Titles 为界面显示名 by:Leftyer dt:2024-08-06 */
var CategoryColumnMap = map[string][]ColumnMeta{}

/** 保护 CategoryColumnMap 的并发读写 by:Leftyer dt:2024-08-06 */
var categoryColumnMu sync.RWMutex

/** 整体替换导出列定义，持写锁；读取统一走 CategoryColumns 的读锁 by:Leftyer dt:2024-08-06 */
func SetCategoryColumns(m map[string][]ColumnMeta) {
	categoryColumnMu.Lock()
	defer categoryColumnMu.Unlock()
	clear(CategoryColumnMap)
	maps.Copy(CategoryColumnMap, m)
}

/** 读取某类数据表的导出列定义，持读锁 by:Leftyer dt:2024-08-06 */
func CategoryColumns(tag string) []ColumnMeta {
	categoryColumnMu.RLock()
	defer categoryColumnMu.RUnlock()
	return CategoryColumnMap[tag]
}

/** ===================== 导出辅助（Excel/CSV/JSON/SQL 骨架） ===================== by:Leftyer dt:2026-12-23 */

/** 取该 tag 前两个字符串列作为关键字检索列 by:Leftyer dt:2024-08-06 */
func categoryKeywordColumns(tag string) []string {
	categoryColumnMu.RLock()
	defer categoryColumnMu.RUnlock()
	columns := CategoryColumnMap[tag]
	keys := make([]string, 0, 2)
	for _, column := range columns {
		if column.Type != colTypeString || column.Key == `` {
			continue
		}
		keys = append(keys, column.Key)
		if len(keys) == 2 {
			break
		}
	}
	return keys
}

/** 动态表分页上限，直接引用仓储层 MaxPageSize，防止宿主传超大 pageSize 拖垮单查询 by:Leftyer dt:2026-12-22 */
const categoryMaxPageSize = MaxPageSize

/** 动态表分页查询：按 tag 隔离表、按工区与关键字过滤，返回行映射与总数 by:Leftyer dt:2024-08-06 */
func GetCategoryDataList(ctx context.Context, tag string, page, pageSize int, keyword, workspace string) kitutility.APIResult {
	if !identifierPattern.MatchString(tag) {
		return kitutility.APIResult{Code: 0, Message: `无效的数据表名`}
	}
	if fail, ok := categoryReady(); !ok {
		return fail
	}
	where := `WHERE isdeleted = 0`
	args := make([]any, 0, 3)
	if workspace != `` {
		args = append(args, workspace)
		where += fmt.Sprintf(` AND workspace = $%d`, len(args))
	}
	if keyword != `` {
		if keys := categoryKeywordColumns(tag); len(keys) > 0 {
			ors := make([]string, 0, len(keys))
			for _, key := range keys {
				if !identifierPattern.MatchString(key) {
					continue
				}
				args = append(args, `%`+keyword+`%`)
				ors = append(ors, fmt.Sprintf(`LOWER(%s) LIKE LOWER($%d)`, quoteIdent(key), len(args)))
			}
			if len(ors) > 0 {
				where += ` AND (` + strings.Join(ors, ` OR `) + `)`
			}
		}
	}
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 8 /** 默认第 1 页、每页 8 条 by:Leftyer dt:2026-12-23 */
	}
	if pageSize > categoryMaxPageSize {
		pageSize = categoryMaxPageSize
	}

	var total int64
	if err := DBManager.QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s %s`, tag, where), args...).Scan(&total); err != nil {
		return kitutility.APIResult{Code: 0, Message: dbFailMessage(err)}
	}

	columns, err := DBManager.GetTableColumns(ctx, tag)
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: dbFailMessage(err)}
	}
	names := make([]string, len(columns))
	for i, column := range columns {
		names[i] = column.Name
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf(`SELECT * FROM %s %s ORDER BY ctime DESC, id DESC LIMIT $%d OFFSET $%d`, tag, where, len(args)+1, len(args)+2)
	rows, err := DBManager.Query(ctx, query, append(args, pageSize, offset)...)
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: dbFailMessage(err)}
	}
	defer func() { _ = rows.Close() }()

	list := make([]map[string]any, 0)
	for rows.Next() {
		values := make([]any, len(names))
		dest := make([]any, len(values))
		for i := range values {
			dest[i] = &values[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return kitutility.APIResult{Code: 0, Message: dbFailMessage(err)}
		}
		row := make(map[string]any, len(names))
		for i, name := range names {
			row[name] = values[i]
		}
		list = append(list, row)
	}
	if err := rows.Err(); err != nil {
		return kitutility.APIResult{Code: 0, Message: dbFailMessage(err)}
	}
	return kitutility.OK(`ok`, map[string]any{`list`: list, `total`: total})
}

/** ==================== 通用新增 ==================== by:Leftyer dt:2026-12-23 */
/** 建表幂等 + 工区隔离 + 按字段排序的位置参数 INSERT by:Leftyer dt:2024-08-06 */
func AddCategoryData(ctx context.Context, tag string, data map[string]any, workspace string) kitutility.APIResult {
	if fail, ok := categoryReady(); !ok {
		return fail
	}
	return addCategoryDataWithDB(ctx, DBManager, tag, data, workspace)
}

/** 复用同一写入路径，允许调用方传入事务句柄 by:Leftyer dt:2024-08-06 */
func addCategoryDataWithDB(ctx context.Context, db kitdb.DBer, tag string, data map[string]any, workspace string) kitutility.APIResult {
	if db == nil {
		return kitutility.APIResult{Code: 0, Message: `数据库未初始化`}
	}
	if data == nil {
		data = make(map[string]any)
	}
	row := stripCategoryReserved(data)
	row[`workspace`] = workspace
	if err := ensureDataKeys(row); err != nil {
		return kitutility.APIResult{Code: 0, Message: err.Error()}
	}
	if err := ensureCategoryTableWithDB(ctx, db, tag, row); err != nil {
		return kitutility.APIResult{Code: 0, Message: `初始化数据表失败：` + err.Error()}
	}
	now := time.Now().Format(TimeLayout)
	row[`id`] = uuid.NewV7().String()
	row[ColCTime] = now
	row[colUTime] = now
	row[colIsDeleted] = 0
	fields, values := kitdb.SortedValues(row)
	_, err := db.Exec(ctx, fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)`, tag, joinIdents(fields), kitdb.Placeholders(len(values))), values...)
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: dbFailMessage(err)}
	}
	return kitutility.OK(`新增成功`, nil)
}

/** 导入：读文件、解析行，再逐行复用 AddCategoryData 落库 by:Leftyer dt:2024-08-06 */
func ImportCategoryData(ctx context.Context, tag, filePath, workspace string) kitutility.APIResult {
	if fail, ok := categoryReady(); !ok {
		return fail
	}
	info, err := os.Stat(filePath)
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: `读取导入文件失败：` + err.Error()}
	}
	if info.Size() > categoryImportMaxBytes {
		return kitutility.APIResult{Code: 0, Message: fmt.Sprintf(`导入文件不能超过 %d MB`, categoryImportMaxBytes>>20)}
	}
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: `读取导入文件失败：` + err.Error()}
	}
	rows, err := parseCategoryRows(tag, filePath, raw)
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: `解析导入文件失败：` + err.Error()}
	}
	err = kitdb.Transact(ctx, DBManager, func(tx kitdb.DBer) error {
		for i, row := range rows {
			if result := addCategoryDataWithDB(ctx, tx, tag, row, workspace); result.Code != 1 {
				return fmt.Errorf(`第 %d 行导入失败：%s`, i+2, result.Message)
			}
		}
		return nil
	})
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: dbFailMessage(err)}
	}
	return kitutility.OK(fmt.Sprintf(`导入成功，共 %d 条`, len(rows)), nil)
}

/** 按扩展名分流（.json/.csv/.xlsx），CSV 自动识别 UTF-8 或 GBK by:Leftyer dt:2024-08-06 */
func parseCategoryRows(tag, filePath string, raw []byte) ([]map[string]any, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case `.json`:
		var payload struct {
			Columns []struct {
				Key   string `json:"key"`
				Title string `json:"title"`
			} `json:"columns"`
			Rows []map[string]any `json:"rows"`
		}
		if err := json.Unmarshal(raw, &payload); err == nil && payload.Rows != nil {
			return normalizeCategoryRows(tag, payload.Rows)
		}
		var rows []map[string]any
		if err := json.Unmarshal(raw, &rows); err != nil {
			return nil, err
		}
		return normalizeCategoryRows(tag, rows)
	case `.csv`:
		content, derr := kitencoding.DecodeText(raw)
		if derr != nil {
			return nil, derr
		}
		records, err := csv.NewReader(strings.NewReader(content)).ReadAll()
		if err != nil {
			return nil, err
		}
		return recordsToRows(tag, records)
	case `.xlsx`, `.xls`:
		file, err := excelize.OpenReader(bytes.NewReader(raw))
		if err != nil {
			return nil, err
		}
		defer func() { _ = file.Close() }()
		sheets := file.GetSheetList()
		if len(sheets) == 0 {
			return nil, fmt.Errorf(`excel 没有工作表`)
		}
		records, err := file.GetRows(sheets[0])
		if err != nil {
			return nil, err
		}
		return recordsToRows(tag, records)
	default:
		return nil, fmt.Errorf(`仅支持 .xlsx、.csv、.json 文件`)
	}
}

/** 表头经 categoryColumnKey 映射为库列名，空表头跳过 by:Leftyer dt:2024-08-06 */
func recordsToRows(tag string, records [][]string) ([]map[string]any, error) {
	if len(records) < 2 {
		return nil, fmt.Errorf(`导入文件必须包含表头和数据`)
	}
	keys := make([]string, len(records[0]))
	for i, header := range records[0] {
		keys[i] = strings.TrimSpace(strings.TrimPrefix(header, "\uFEFF"))
		if keys[i] == `` {
			return nil, fmt.Errorf(`第 %d 列表头不能为空`, i+1)
		}
		if key, ok := categoryColumnKey(tag, keys[i]); ok {
			keys[i] = key
		} else {
			return nil, fmt.Errorf(`第 %d 列“%s”与当前模板不匹配`, i+1, keys[i])
		}
	}
	rows := make([]map[string]any, 0, len(records)-1)
	for _, record := range records[1:] {
		row := make(map[string]any, len(keys))
		for i, key := range keys {
			if i < len(record) && key != `` {
				row[key] = record[i]
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

/** 去掉保留列与 remark，并把界面标题映射回库列名 by:Leftyer dt:2024-08-06 */
func normalizeCategoryRows(tag string, rows []map[string]any) ([]map[string]any, error) {
	result := make([]map[string]any, 0, len(rows))
	for i, source := range rows {
		row := make(map[string]any, len(source))
		for key, value := range source {
			if _, reserved := categoryReservedColumns[strings.ToLower(key)]; reserved || strings.EqualFold(key, `remark`) {
				continue
			}
			normalized, ok := categoryColumnKey(tag, strings.TrimSpace(strings.TrimPrefix(key, "\uFEFF")))
			if !ok {
				return nil, fmt.Errorf(`第 %d 行字段“%s”与当前模板不匹配`, i+2, key)
			}
			row[normalized] = value
		}
		result = append(result, row)
	}
	return result, nil
}

/** 库列名或界面标题统一解析成 CategoryColumnMap 里的键 by:Leftyer dt:2024-08-06 */
func categoryColumnKey(tag, name string) (string, bool) {
	for _, column := range CategoryColumns(tag) {
		if column.Key == name || column.Title == name {
			return column.Key, true
		}
	}
	return ``, false
}

/** 建表前校验表名与列名标识符 by:Leftyer dt:2024-08-06 */
var identifierPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

/** 动态标识符一律加双引号：PostgreSQL 未加引号会把驼峰列名折成小写，与建表时的原始大小写错位 by:Leftyer dt:2026-12-20 */
func quoteIdent(name string) string { return `"` + name + `"` }

/** 标识符列表拼成列清单，逐项加引号 by:Leftyer dt:2026-12-20 */
func joinIdents(names []string) string {
	items := make([]string, len(names))
	for i, name := range names {
		items[i] = quoteIdent(name)
	}
	return strings.Join(items, `,`)
}

/** 动态表操作失败统一出口：细节只进日志，回给前端一律通用文案，避免把 SQL 与库结构带回浏览器 by:Leftyer dt:2026-12-20 */
func dbFailMessage(err error) string {
	Logger(`[Category][ERROR] : %v`, err)
	return `操作失败，请稍后重试`
}

/** 分片删除时记录已被并发改动的哨兵，事务内直接回滚 by:Leftyer dt:2026-12-20 */
var errCategoryRecordsChanged = errors.New(`记录已被改动`)

/** 动态表入口的统一前置：未初始化数据库时直接拒绝，避免 nil 句柄沿用成 panic by:Leftyer dt:2026-12-20 */
func categoryReady() (kitutility.APIResult, bool) {
	if DBManager == nil {
		return kitutility.APIResult{Code: 0, Message: `数据库未初始化`}, false
	}
	return kitutility.APIResult{}, true
}

/** 每个 key 都会拼进列名（INSERT 列表 / SET 子句），必须在这里拦住非标识符 by:Leftyer dt:2024-08-06 */
func ensureDataKeys(data map[string]any) error {
	for key := range data {
		if !identifierPattern.MatchString(key) {
			return fmt.Errorf(`无效的字段名：%s`, key)
		}
	}
	return nil
}

/** 建表与补列走传入句柄，供事务内复用 by:Leftyer dt:2024-08-06 */
func ensureCategoryTableWithDB(ctx context.Context, db kitdb.DBer, tag string, data map[string]any) error {
	if !identifierPattern.MatchString(tag) {
		return fmt.Errorf(`无效的数据表名`)
	}

	definitions := []string{`"id" TEXT PRIMARY KEY`, fmt.Sprintf(`"%s" TEXT`, ColCTime), fmt.Sprintf(`"%s" TEXT`, colUTime), fmt.Sprintf(`"%s" INTEGER DEFAULT 0`, colIsDeleted), `"remark" TEXT`, `"workspace" TEXT`}
	known := map[string]struct{}{`id`: {}, ColCTime: {}, colUTime: {}, colIsDeleted: {}, `remark`: {}, `workspace`: {}}
	for _, column := range CategoryColumns(tag) {
		key := strings.ToLower(column.Key)
		if _, defined := known[key]; identifierPattern.MatchString(column.Key) && !defined {
			definitions = append(definitions, fmt.Sprintf(`"%s" %s`, column.Key, kitdb.ColumnTypeOfMeta(column.Type)))
			known[key] = struct{}{}
		}
	}
	for name, value := range data {
		lower := strings.ToLower(name)
		if _, defined := known[lower]; identifierPattern.MatchString(name) && !defined {
			definitions = append(definitions, fmt.Sprintf(`"%s" %s`, name, kitdb.ColumnTypeOfValue(value)))
			known[lower] = struct{}{}
		}
	}
	if _, err := db.Exec(ctx, fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (%s)`, tag, strings.Join(definitions, `, `))); err != nil {
		return fmt.Errorf(`创建动态数据表 %s: %w`, tag, err)
	}

	columns, err := db.GetTableColumns(ctx, tag)
	if err != nil {
		return fmt.Errorf(`读取动态数据表 %s 的列定义: %w`, tag, err)
	}
	existing := make(map[string]struct{}, len(columns))
	for _, column := range columns {
		existing[strings.ToLower(column.Name)] = struct{}{}
	}
	for name, value := range data {
		lower := strings.ToLower(name)
		if _, exist := existing[lower]; !identifierPattern.MatchString(name) || exist {
			continue
		}
		if _, err := db.Exec(ctx, fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, tag, quoteIdent(name), kitdb.ColumnTypeOfValue(value))); err != nil {
			return fmt.Errorf(`动态数据表 %s 追加列 %s: %w`, tag, name, err)
		}
		existing[lower] = struct{}{}
	}
	return nil
}

/** 动态表由仓储自己维护的列，宿主整行回传时不能进 SET 子句 by:Leftyer dt:2024-08-06 */
var categoryReservedColumns = map[string]struct{}{`id`: {}, ColCTime: {}, colUTime: {}, colIsDeleted: {}, `workspace`: {}}

/** 导入文件体积上限，避免一次把超大文件整读进内存 by:Leftyer dt:2024-08-06 */
const categoryImportMaxBytes = 32 << 20

/** 复制一份并剔掉保留列，防止宿主回传整行把 id/ctime/isdeleted 一起写进 SET by:Leftyer dt:2024-08-06 */
func stripCategoryReserved(data map[string]any) map[string]any {
	clean := make(map[string]any, len(data))
	for key, value := range data {
		if _, reserved := categoryReservedColumns[strings.ToLower(key)]; reserved {
			continue
		}
		clean[key] = value
	}
	return clean
}

/** ==================== 通用编辑 ==================== by:Leftyer dt:2026-12-23 */
/** 编辑分类数据：拼 SET 片段、刷新 utime、按工作空间限定范围，未命中行必须报错而不是假成功 by:Leftyer dt:2024-08-06 */
func EditCategoryData(ctx context.Context, tag, id string, data map[string]any, workspace string) kitutility.APIResult {
	if fail, ok := categoryReady(); !ok {
		return fail
	}
	if !identifierPattern.MatchString(tag) {
		return kitutility.APIResult{Code: 0, Message: `无效的数据表名`}
	}
	if id == `` {
		return kitutility.APIResult{Code: 0, Message: `ID 不能为空`}
	}
	if err := ensureDataKeys(data); err != nil {
		return kitutility.APIResult{Code: 0, Message: dbFailMessage(err)}
	}
	data = stripCategoryReserved(data)
	if len(data) == 0 {
		return kitutility.APIResult{Code: 0, Message: `没有可更新的字段`}
	}
	now := time.Now().Format(TimeLayout)
	fields, values := kitdb.SortedValues(data)
	sets := make([]string, len(fields))
	for i, field := range fields {
		sets[i] = fmt.Sprintf(`%s = $%d`, quoteIdent(field), i+1)
	}
	sets = append(sets, fmt.Sprintf(`utime = $%d`, len(values)+1))
	values = append(values, now, id)
	where := `id = $` + fmt.Sprint(len(values)) + ` AND isdeleted = 0`
	if workspace != `` {
		values = append(values, workspace)
		where += fmt.Sprintf(` AND workspace = $%d`, len(values))
	}
	query := fmt.Sprintf(`UPDATE %s SET %s WHERE %s`, tag, strings.Join(sets, `,`), where)
	result, err := DBManager.Exec(ctx, query, values...)
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: dbFailMessage(err)}
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: dbFailMessage(err)}
	}
	if affected == 0 {
		return kitutility.APIResult{Code: 0, Message: `当前记录不存在或已删除，请刷新列表后重试`}
	}
	return kitutility.OK(`编辑成功`, nil)
}

/** ==================== 通用删除（逻辑删除） ==================== by:Leftyer dt:2026-12-23 */
/** 软删除，按工作空间限定范围，UPDATE 前先校验可见记录数 by:Leftyer dt:2024-08-06 */
func RemoveCategoryData(ctx context.Context, tag string, ids []string, workspace string) kitutility.APIResult {
	if fail, ok := categoryReady(); !ok {
		return fail
	}
	if !identifierPattern.MatchString(tag) {
		return kitutility.APIResult{Code: 0, Message: `无效的数据表名`}
	}
	if len(ids) == 0 {
		return kitutility.APIResult{Code: 0, Message: `ID 列表不能为空`}
	}
	uniq := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == `` {
			return kitutility.APIResult{Code: 0, Message: `ID 不能为空`}
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		uniq = append(uniq, id)
	}
	ids = uniq

	now := time.Now().Format(TimeLayout)
	/** 分片同事务：SQLite 绑定变量上限 999，一次性 IN 全部 id 会在批量删时直接报错，中途失败还要整体回滚 by:Leftyer dt:2026-12-20 */
	err := kitdb.Transact(ctx, DBManager, func(tx kitdb.DBer) error {
		for start := 0; start < len(ids); start += batchRemoveChunk {
			chunk := ids[start:min(start+batchRemoveChunk, len(ids))]
			chunkIDs := make([]string, len(chunk))
			checkValues := make([]any, 0, len(chunk)+1)
			for i, id := range chunk {
				chunkIDs[i] = fmt.Sprintf(`$%d`, i+1)
				checkValues = append(checkValues, id)
			}
			chunkScope := ``
			if workspace != `` {
				checkValues = append(checkValues, workspace)
				chunkScope = fmt.Sprintf(` AND workspace = $%d`, len(checkValues))
			}
			checkQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE id IN (%s) AND isdeleted = 0%s`, tag, strings.Join(chunkIDs, `,`), chunkScope)
			var visible int64
			if err := tx.QueryRow(ctx, checkQuery, checkValues...).Scan(&visible); err != nil {
				return fmt.Errorf(`校验待删记录 %s: %w`, tag, err)
			}
			if visible != int64(len(chunk)) {
				return errCategoryRecordsChanged
			}
			updateIDs := make([]string, len(chunk))
			updateValues := make([]any, 0, len(chunk)+2)
			updateValues = append(updateValues, now)
			for i, id := range chunk {
				updateIDs[i] = fmt.Sprintf(`$%d`, i+2)
				updateValues = append(updateValues, id)
			}
			updateScope := ``
			if workspace != `` {
				updateValues = append(updateValues, workspace)
				updateScope = fmt.Sprintf(` AND workspace = $%d`, len(updateValues))
			}
			query := fmt.Sprintf(`UPDATE %s SET isdeleted = 1, utime = $1 WHERE id IN (%s) AND isdeleted = 0%s`, tag, strings.Join(updateIDs, `,`), updateScope)
			result, err := tx.Exec(ctx, query, updateValues...)
			if err != nil {
				return fmt.Errorf(`软删除 %s 表记录: %w`, tag, err)
			}
			affected, err := result.RowsAffected()
			if err != nil {
				return fmt.Errorf(`读取 %s 表删除结果: %w`, tag, err)
			}
			if affected != int64(len(chunk)) {
				return errCategoryRecordsChanged
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, errCategoryRecordsChanged) {
			return kitutility.APIResult{Code: 0, Message: `当前记录不存在或已删除，请刷新列表后重试`}
		}
		return kitutility.APIResult{Code: 0, Message: dbFailMessage(err)}
	}
	return kitutility.OK(`删除成功`, nil)
}

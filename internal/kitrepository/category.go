/* kitRepositoryCategory.go Dynamic Category Data Repository (Excel/CSV/JSON import-export + lazy table
   bootstrap) by:Leftyer dt:2026-10-14 */

package kitrepository

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"uuid"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitencoding"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
	"github.com/xuri/excelize/v2"
)

/* ColumnMeta mirrors UI column definition for export templates by:Leftyer dt:2026-10-14 */
type ColumnMeta struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Type  string `json:"type"`
	Width int    `json:"width,omitempty"`
}

/*
CategoryColumnMap: tag -> ordered export columns. Keys are db column names, Titles are UI labels.
*/
var CategoryColumnMap = map[string][]ColumnMeta{}

/* categoryColumnMu 保护 CategoryColumnMap 的并发读写 */
var categoryColumnMu sync.RWMutex

/* RegisterCategoryColumns 注册或覆盖某类数据表的导出列定义（启动期调用）；列名非法时丢弃该列 by:Leftyer dt:2026-12-03 */
func RegisterCategoryColumns(tag string, columns []ColumnMeta) {
	if tag == "" {
		return
	}
	valid := make([]ColumnMeta, 0, len(columns))
	for _, column := range columns {
		if column.Key != "" && !identifierPattern.MatchString(column.Key) {
			Logger("[CategoryColumns] 忽略非法列名 %q (tag=%s)", column.Key, tag)
			continue
		}
		valid = append(valid, column)
	}
	categoryColumnMu.Lock()
	defer categoryColumnMu.Unlock()
	CategoryColumnMap[tag] = valid
}

/* SetCategoryColumns 整体替换导出列定义，持写锁与注册路径共用同一把锁 by:Leftyer dt:2026-12-03 */
func SetCategoryColumns(m map[string][]ColumnMeta) {
	categoryColumnMu.Lock()
	defer categoryColumnMu.Unlock()
	clear(CategoryColumnMap)
	maps.Copy(CategoryColumnMap, m)
}

/* CategoryColumns 读取某类数据表的导出列定义，持读锁 by:Leftyer dt:2026-12-03 */
func CategoryColumns(tag string) []ColumnMeta {
	categoryColumnMu.RLock()
	defer categoryColumnMu.RUnlock()
	return CategoryColumnMap[tag]
}

/* ===================== Export helpers (Excel/CSV/JSON/SQL skeleton) ===================== */

/** categoryKeywordColumns 取该 tag 前两个字符串列作为关键字检索列 */
func categoryKeywordColumns(tag string) []string {
	categoryColumnMu.RLock()
	defer categoryColumnMu.RUnlock()
	columns := CategoryColumnMap[tag]
	keys := make([]string, 0, 2)
	for _, column := range columns {
		if column.Type != colTypeString || column.Key == "" {
			continue
		}
		keys = append(keys, column.Key)
		if len(keys) == 2 {
			break
		}
	}
	return keys
}

/** 动态表分页查询：按 tag 隔离表、按工区与关键字过滤，返回行映射与总数 by:Leftyer dt:2026-10-14 */
func GetCategoryDataList(
	ctx context.Context, tag string, page, pageSize int, keyword, workspace string,
) kitutility.APIResult {
	if !identifierPattern.MatchString(tag) {
		return kitutility.APIResult{Code: 0, Message: "无效的数据表名"}
	}
	where := "WHERE isdeleted = 0"
	args := make([]any, 0, 3)
	if workspace != "" {
		args = append(args, workspace)
		where += fmt.Sprintf(" AND workspace = $%d", len(args))
	}
	if keyword != "" {
		if keys := categoryKeywordColumns(tag); len(keys) > 0 {
			ors := make([]string, 0, len(keys))
			for _, key := range keys {
				args = append(args, "%"+keyword+"%")
				ors = append(ors, fmt.Sprintf("LOWER(%s) LIKE LOWER($%d)", key, len(args)))
			}
			where += " AND (" + strings.Join(ors, " OR ") + ")"
		}
	}
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 8 /* default page=1, size=8 */
	}

	var total int64
	if err := DBManager.QueryRow(
		ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s %s", tag, where), args...,
	).Scan(&total); err != nil {
		return kitutility.APIResult{Code: 0, Message: err.Error()}
	}

	columns, err := DBManager.GetTableColumns(ctx, tag)
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: err.Error()}
	}
	names := make([]string, len(columns))
	for i, column := range columns {
		names[i] = column.Name
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf(
		"SELECT * FROM %s %s ORDER BY ctime DESC LIMIT $%d OFFSET $%d",
		tag, where, len(args)+1, len(args)+2,
	)
	rows, err := DBManager.Query(ctx, query, append(args, pageSize, offset)...)
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: err.Error()}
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
			return kitutility.APIResult{Code: 0, Message: err.Error()}
		}
		row := make(map[string]any, len(names))
		for i, name := range names {
			row[name] = values[i]
		}
		list = append(list, row)
	}
	if err := rows.Err(); err != nil {
		return kitutility.APIResult{Code: 0, Message: err.Error()}
	}
	return kitutility.APIResult{Code: 1, Message: "ok", Data: map[string]any{"list": list, "total": total}}
}

/* ==================== 通用新增 ==================== */
/* * AddCategoryData: 建表幂等 + 工区隔离 + 按字段排序的位置参数 INSERT
   by:Leftyer dt:2026-10-14 */
func AddCategoryData(ctx context.Context, tag string, data map[string]any, workspace string) kitutility.APIResult {
	return addCategoryDataWithDB(ctx, DBManager, tag, data, workspace)
}

/* addCategoryDataWithDB: 复用同一写入路径，允许调用方传入事务句柄 */
func addCategoryDataWithDB(
	ctx context.Context, db kitdb.DBer, tag string, data map[string]any, workspace string,
) kitutility.APIResult {
	if data == nil {
		data = make(map[string]any)
	}
	/* 工区隔离：写入工区标识（空串表示数据中心全局数据），同时触发旧表补建
	   workspace 列 */
	data["workspace"] = workspace
	if err := ensureDataKeys(data); err != nil {
		return kitutility.APIResult{Code: 0, Message: err.Error()}
	}
	if err := ensureCategoryTableWithDB(ctx, db, tag, data); err != nil {
		return kitutility.APIResult{Code: 0, Message: "初始化数据表失败：" + err.Error()}
	}
	now := time.Now().Format(timeLayout)
	data["id"] = uuid.NewV7().String()
	data[colCTime] = now
	data[colUTime] = now
	data[colIsDeleted] = 0
	fields, values := kitdb.SortedValues(data)
	_, err := db.Exec(
		ctx,
		fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", tag, strings.Join(fields, ","), kitdb.Placeholders(len(values))),
		values...,
	)
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: err.Error()}
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功"}
}

/** ImportCategoryData: read file -> parse rows -> replay AddCategoryData row by row by:Leftyer dt:2026-10-14 */
func ImportCategoryData(ctx context.Context, tag, filePath, workspace string) kitutility.APIResult {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: "读取导入文件失败：" + err.Error()}
	}
	rows, err := parseCategoryRows(tag, filePath, raw)
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: "解析导入文件失败：" + err.Error()}
	}
	err = kitdb.Transact(ctx, DBManager, func(tx kitdb.DBer) error {
		for i, row := range rows {
			if result := addCategoryDataWithDB(ctx, tx, tag, row, workspace); result.Code != 1 {
				return fmt.Errorf("第 %d 行导入失败：%s", i+2, result.Message)
			}
		}
		return nil
	})
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: err.Error()}
	}
	return kitutility.APIResult{Code: 1, Message: fmt.Sprintf("导入成功，共 %d 条", len(rows))}
}

/** parseCategoryRows: dispatch by ext (.json/.csv/.xlsx); auto-detect UTF-8/GBK for CSV by:Leftyer dt:2026-10-14 */
func parseCategoryRows(tag, filePath string, raw []byte) ([]map[string]any, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".json":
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
	case ".csv":
		/* Auto-detect encoding: UTF-8 (with/without BOM) or GBK to avoid mojibake; see kitencoding.DecodeText */
		content, derr := kitencoding.DecodeText(raw)
		if derr != nil {
			return nil, derr
		}
		records, err := csv.NewReader(strings.NewReader(content)).ReadAll()
		if err != nil {
			return nil, err
		}
		return recordsToRows(tag, records)
	case ".xlsx", ".xls":
		file, err := excelize.OpenReader(bytes.NewReader(raw))
		if err != nil {
			return nil, err
		}
		defer func() { _ = file.Close() }()
		sheets := file.GetSheetList()
		if len(sheets) == 0 {
			return nil, fmt.Errorf("excel 没有工作表")
		}
		records, err := file.GetRows(sheets[0])
		if err != nil {
			return nil, err
		}
		return recordsToRows(tag, records)
	default:
		return nil, fmt.Errorf("仅支持 .xlsx、.csv、.json 文件")
	}
}

/** recordsToRows: header row -> db keys via categoryColumnKey, skip empty headers by:Leftyer dt:2026-10-14 */
func recordsToRows(tag string, records [][]string) ([]map[string]any, error) {
	if len(records) < 2 {
		return nil, fmt.Errorf("导入文件必须包含表头和数据")
	}
	keys := make([]string, len(records[0]))
	for i, header := range records[0] {
		keys[i] = strings.TrimSpace(strings.TrimPrefix(header, "\uFEFF"))
		if keys[i] == "" {
			return nil, fmt.Errorf("第 %d 列表头不能为空", i+1)
		}
		if key, ok := categoryColumnKey(tag, keys[i]); ok {
			keys[i] = key
		} else {
			return nil, fmt.Errorf("第 %d 列“%s”与当前模板不匹配", i+1, keys[i])
		}
	}
	rows := make([]map[string]any, 0, len(records)-1)
	for _, record := range records[1:] {
		row := make(map[string]any, len(keys))
		for i, key := range keys {
			if i < len(record) && key != "" {
				row[key] = record[i]
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

/** normalizeCategoryRows: strip id/ctime/utime/isdeleted/remark, remap UI-title -> db-key by:Leftyer dt:2026-10-14 */
func normalizeCategoryRows(tag string, rows []map[string]any) ([]map[string]any, error) {
	result := make([]map[string]any, 0, len(rows))
	for i, source := range rows {
		row := make(map[string]any, len(source))
		for key, value := range source {
			if key == "id" || key == colCTime || key == colUTime || key == colIsDeleted || key == "remark" {
				continue
			}
			normalized, ok := categoryColumnKey(tag, strings.TrimSpace(strings.TrimPrefix(key, "\uFEFF")))
			if !ok {
				return nil, fmt.Errorf("第 %d 行字段“%s”与当前模板不匹配", i+2, key)
			}
			row[normalized] = value
		}
		result = append(result, row)
	}
	return result, nil
}

/** categoryColumnKey: resolve either db-key or UI-title against CategoryColumnMap by:Leftyer dt:2026-10-14 */
func categoryColumnKey(tag, name string) (string, bool) {
	for _, column := range CategoryColumns(tag) {
		if column.Key == name || column.Title == name {
			return column.Key, true
		}
	}
	return "", false
}

/* identifierPattern: sanitize table/column identifiers before DDL by:Leftyer dt:2026-10-14 */
var identifierPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

/* ensureDataKeys: 每个 key 都会拼进列名（INSERT 列表 / SET 子句），必须在这里拦住非标识符 */
func ensureDataKeys(data map[string]any) error {
	for key := range data {
		if !identifierPattern.MatchString(key) {
			return fmt.Errorf("无效的字段名：%s", key)
		}
	}
	return nil
}

/* ensureCategoryTableWithDB: 建表与补列走传入句柄，供事务内复用 */
func ensureCategoryTableWithDB(ctx context.Context, db kitdb.DBer, tag string, data map[string]any) error {
	if !identifierPattern.MatchString(tag) {
		return fmt.Errorf("无效的数据表名")
	}

	definitions := []string{
		`"id" TEXT PRIMARY KEY`, fmt.Sprintf(`"%s" TEXT`, colCTime), fmt.Sprintf(`"%s" TEXT`, colUTime),
		fmt.Sprintf(`"%s" INTEGER DEFAULT 0`, colIsDeleted), `"remark" TEXT`, `"workspace" TEXT`,
	}
	known := map[string]bool{
		"id": true, colCTime: true, colUTime: true, colIsDeleted: true, "remark": true, "workspace": true,
	}
	for _, column := range CategoryColumnMap[tag] {
		if identifierPattern.MatchString(column.Key) && !known[column.Key] {
			definitions = append(definitions, fmt.Sprintf(`"%s" %s`, column.Key, kitdb.ColumnType(column.Type)))
			known[column.Key] = true
		}
	}
	for name, value := range data {
		if identifierPattern.MatchString(name) && !known[name] {
			definitions = append(definitions, fmt.Sprintf(`"%s" %s`, name, kitdb.ColumnType(value)))
			known[name] = true
		}
	}
	if _, err := db.Exec(
		ctx, fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (%s)", tag, strings.Join(definitions, ", ")),
	); err != nil {
		return fmt.Errorf("创建动态数据表 %s: %w", tag, err)
	}

	columns, err := db.GetTableColumns(ctx, tag)
	if err != nil {
		return fmt.Errorf("读取动态数据表 %s 的列定义: %w", tag, err)
	}
	existing := make(map[string]bool, len(columns))
	for _, column := range columns {
		existing[strings.ToLower(column.Name)] = true
	}
	for name, value := range data {
		if !identifierPattern.MatchString(name) || existing[strings.ToLower(name)] {
			continue
		}
		if _, err := db.Exec(
			ctx, fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", tag, name, kitdb.ColumnType(value)),
		); err != nil {
			return fmt.Errorf("动态数据表 %s 追加列 %s: %w", tag, name, err)
		}
		existing[strings.ToLower(name)] = true
	}
	return nil
}

/* ==================== 通用编辑 ==================== */
/** EditCategoryData: build SET fragments, bump utime, scope by workspace by:Leftyer dt:2026-10-14 */
func EditCategoryData(ctx context.Context, tag, id string, data map[string]any, workspace string) kitutility.APIResult {
	if !identifierPattern.MatchString(tag) {
		return kitutility.APIResult{Code: 0, Message: "无效的数据表名"}
	}
	if err := ensureDataKeys(data); err != nil {
		return kitutility.APIResult{Code: 0, Message: err.Error()}
	}
	now := time.Now().Format(timeLayout)
	fields, values := kitdb.SortedValues(data)
	sets := make([]string, len(fields))
	for i, field := range fields {
		sets[i] = fmt.Sprintf("%s = $%d", field, i+1)
	}
	sets = append(sets, fmt.Sprintf("utime = $%d", len(values)+1))
	values = append(values, now, id)
	where := "id = $" + fmt.Sprint(len(values))
	if workspace != "" {
		values = append(values, workspace)
		where += fmt.Sprintf(" AND workspace = $%d", len(values))
	}
	query := fmt.Sprintf("UPDATE %s SET %s WHERE %s", tag, strings.Join(sets, ","), where)
	if _, err := DBManager.Exec(ctx, query, values...); err != nil {
		return kitutility.APIResult{Code: 0, Message: err.Error()}
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功"}
}

/* ==================== 通用删除（逻辑删除） ==================== */
/* * RemoveCategoryData: soft-delete with workspace scope, validate visible count before UPDATE by:Leftyer
   dt:2026-10-14 */
func RemoveCategoryData(ctx context.Context, tag string, ids []string, workspace string) kitutility.APIResult {
	if !identifierPattern.MatchString(tag) {
		return kitutility.APIResult{Code: 0, Message: "无效的数据表名"}
	}
	if len(ids) == 0 {
		return kitutility.APIResult{Code: 0, Message: "ID 列表不能为空"}
	}

	now := time.Now().Format(timeLayout)
	values := make([]any, 0, len(ids)+1)
	placeholders := make([]string, len(ids))
	for i, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			return kitutility.APIResult{Code: 0, Message: "ID 不能为空"}
		}
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		values = append(values, id)
	}
	scopeWhere := ""
	if workspace != "" {
		values = append(values, workspace)
		scopeWhere = fmt.Sprintf(" AND workspace = $%d", len(values))
	}

	var visible int64
	checkQuery := fmt.Sprintf(
		"SELECT COUNT(*) FROM %s WHERE id IN (%s) AND isdeleted = 0%s", tag, strings.Join(placeholders, ","),
		scopeWhere,
	)
	if err := DBManager.QueryRow(ctx, checkQuery, values...).Scan(&visible); err != nil {
		return kitutility.APIResult{Code: 0, Message: err.Error()}
	}
	if visible != int64(len(ids)) {
		return kitutility.APIResult{Code: 0, Message: "当前记录不存在或已删除，请刷新列表后重试"}
	}

	utimePlaceholder := fmt.Sprintf("$%d", len(values)+1)
	query := fmt.Sprintf(
		"UPDATE %s SET isdeleted = 1, utime = %s WHERE id IN (%s) AND isdeleted = 0%s", tag, utimePlaceholder,
		strings.Join(placeholders, ","), scopeWhere,
	)
	result, err := DBManager.Exec(ctx, query, append(values, now)...)
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: err.Error()}
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return kitutility.APIResult{Code: 0, Message: err.Error()}
	}
	if affected != int64(len(ids)) {
		return kitutility.APIResult{Code: 0, Message: "删除未生效，请刷新列表后重试"}
	}
	return kitutility.APIResult{Code: 1, Message: "删除成功"}
}

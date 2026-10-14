/* kitRepositoryCategory.go 通用分类数据仓储 */

package kitRepository

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"uuid"

	"gitee.com/Leftyer/more-kit/internal/kitDB"
	"gitee.com/Leftyer/more-kit/internal/kitEncoding"
	"gitee.com/Leftyer/more-kit/internal/kitUtility"
	"github.com/xuri/excelize/v2"
)

type ColumnMeta struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Type  string `json:"type"`
	Width int    `json:"width,omitempty"`
}

var CategoryColumnMap = map[string][]ColumnMeta{
	"gdfCore_well_name": {
		{Key: "well_name", Title: "井名称", Type: "string", Width: 160},
		{Key: "well_code", Title: "井编号", Type: "string", Width: 120},
		{Key: "ctime", Title: "创建时间", Type: "date", Width: 170},
	},
	"gdfCore_well_position": {
		{Key: "well_name", Title: "井名称", Type: "string", Width: 160},
		{Key: "well_code", Title: "井编号", Type: "string", Width: 120},
		{Key: "lng", Title: "经度", Type: "number"},
		{Key: "lat", Title: "纬度", Type: "number"},
		{Key: "alt", Title: "海拔", Type: "number"},
	},
	"gdfCore_well_deviation": {
		{Key: "measure_depth", Title: "测深", Type: "number"},
		{Key: "inclination", Title: "井斜角", Type: "number"},
		{Key: "azimuth", Title: "方位角", Type: "number"},
	},
	"gdfCore_well_curve": {
		{Key: "curve_name", Title: "曲线名", Type: "string"},
		{Key: "depth_top", Title: "顶深", Type: "number"},
		{Key: "depth_bottom", Title: "底深", Type: "number"},
	},
}

/* ===================== 导出功能（Excel/CSV/JSON/SQL） ===================== */

/** 导出列定义 */

func GetCategoryDataList(ctx context.Context, tag string, page, pageSize int, keyword, workspace string) kitUtility.APIResult {
	where := "WHERE isdeleted = 0"
	args := make([]any, 0, 3)
	if workspace != "" {
		args = append(args, workspace)
		where += fmt.Sprintf(" AND workspace = $%d", len(args))
	}
	if keyword != "" {
		args = append(args, "%"+keyword+"%", "%"+keyword+"%")
		where += fmt.Sprintf(" AND (LOWER(well_name) LIKE LOWER($%d) OR LOWER(well_code) LIKE LOWER($%d))", len(args)-1, len(args))
	}
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 8
	}

	var total int64
	if err := DBManager.QueryRow(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s %s", tag, where), args...).Scan(&total); err != nil {
		return kitUtility.APIResult{Code: 0, Message: err.Error()}
	}

	columns, err := DBManager.GetTableColumns(ctx, tag)
	if err != nil {
		return kitUtility.APIResult{Code: 0, Message: err.Error()}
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
		return kitUtility.APIResult{Code: 0, Message: err.Error()}
	}
	defer rows.Close()

	list := make([]map[string]any, 0)
	for rows.Next() {
		values := make([]any, len(names))
		dest := make([]any, len(values))
		for i := range values {
			dest[i] = &values[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return kitUtility.APIResult{Code: 0, Message: err.Error()}
		}
		row := make(map[string]any, len(names))
		for i, name := range names {
			row[name] = values[i]
		}
		list = append(list, row)
	}
	if err := rows.Err(); err != nil {
		return kitUtility.APIResult{Code: 0, Message: err.Error()}
	}
	return kitUtility.APIResult{Code: 1, Message: "ok", Data: map[string]any{"list": list, "total": total}}
}

// ==========================
// 通用新增
// ==========================
func AddCategoryData(ctx context.Context, tag string, data map[string]any, workspace string) kitUtility.APIResult {
	if data == nil {
		data = make(map[string]any)
	}
	/* 工区隔离：写入工区标识（空串表示数据中心全局数据），同时触发旧表补建 workspace 列 */
	data["workspace"] = workspace
	if err := ensureCategoryTable(ctx, tag, data); err != nil {
		return kitUtility.APIResult{Code: 0, Message: "初始化数据表失败：" + err.Error()}
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	data["id"] = uuid.NewV7().String()
	data["ctime"] = now
	data["utime"] = now
	data["isdeleted"] = 0
	fields, values := kitDB.SortedValues(data)
	_, err := DBManager.Exec(ctx, fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", tag, strings.Join(fields, ","), kitDB.Placeholders(len(values))), values...)
	if err != nil {
		return kitUtility.APIResult{Code: 0, Message: err.Error()}
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功"}
}

func ImportCategoryData(ctx context.Context, tag, filePath, workspace string) kitUtility.APIResult {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return kitUtility.APIResult{Code: 0, Message: "读取导入文件失败：" + err.Error()}
	}
	rows, err := parseCategoryRows(tag, filePath, raw)
	if err != nil {
		return kitUtility.APIResult{Code: 0, Message: "解析导入文件失败：" + err.Error()}
	}
	for i, row := range rows {
		if result := AddCategoryData(ctx, tag, row, workspace); result.Code != 1 {
			return kitUtility.APIResult{Code: 0, Message: fmt.Sprintf("第 %d 行导入失败：%s", i+2, result.Message)}
		}
	}
	return kitUtility.APIResult{Code: 1, Message: fmt.Sprintf("导入成功，共 %d 条", len(rows))}
}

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
		/* 自动识别编码：UTF-8（含/不含 BOM）或 GBK，避免中文乱码 */
		content, derr := kitEncoding.DecodeText(raw)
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
		defer file.Close()
		sheets := file.GetSheetList()
		if len(sheets) == 0 {
			return nil, fmt.Errorf("Excel 没有工作表")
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

func normalizeCategoryRows(tag string, rows []map[string]any) ([]map[string]any, error) {
	result := make([]map[string]any, 0, len(rows))
	for i, source := range rows {
		row := make(map[string]any, len(source))
		for key, value := range source {
			if key == "id" || key == "ctime" || key == "utime" || key == "isdeleted" || key == "remark" {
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

func categoryColumnKey(tag, name string) (string, bool) {
	for _, column := range CategoryColumnMap[tag] {
		if column.Key == name || column.Title == name {
			return column.Key, true
		}
	}
	return "", false
}

var identifierPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func ensureCategoryTable(ctx context.Context, tag string, data map[string]any) error {
	if !identifierPattern.MatchString(tag) {
		return fmt.Errorf("无效的数据表名")
	}

	definitions := []string{
		`"id" TEXT PRIMARY KEY`,
		`"ctime" TEXT`,
		`"utime" TEXT`,
		`"isdeleted" INTEGER DEFAULT 0`,
		`"remark" TEXT`,
		`"workspace" TEXT`,
	}
	known := map[string]bool{"id": true, "ctime": true, "utime": true, "isdeleted": true, "remark": true, "workspace": true}
	for _, column := range CategoryColumnMap[tag] {
		if identifierPattern.MatchString(column.Key) && !known[column.Key] {
			definitions = append(definitions, fmt.Sprintf(`"%s" %s`, column.Key, kitDB.ColumnType(column.Type)))
			known[column.Key] = true
		}
	}
	for name, value := range data {
		if identifierPattern.MatchString(name) && !known[name] {
			definitions = append(definitions, fmt.Sprintf(`"%s" %s`, name, kitDB.ColumnType(value)))
			known[name] = true
		}
	}
	if _, err := DBManager.Exec(ctx, fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (%s)", tag, strings.Join(definitions, ", "))); err != nil {
		return err
	}

	columns, err := DBManager.GetTableColumns(ctx, tag)
	if err != nil {
		return err
	}
	existing := make(map[string]bool, len(columns))
	for _, column := range columns {
		existing[strings.ToLower(column.Name)] = true
	}
	for name, value := range data {
		if !identifierPattern.MatchString(name) || existing[strings.ToLower(name)] {
			continue
		}
		if _, err := DBManager.Exec(ctx, fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", tag, name, kitDB.ColumnType(value))); err != nil {
			return err
		}
		existing[strings.ToLower(name)] = true
	}
	return nil
}

// ==========================
// 通用编辑
// ==========================
func EditCategoryData(ctx context.Context, tag, id string, data map[string]any, workspace string) kitUtility.APIResult {
	now := time.Now().Format("2006-01-02 15:04:05")
	fields, values := kitDB.SortedValues(data)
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
		return kitUtility.APIResult{Code: 0, Message: err.Error()}
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功"}
}

// ==========================
// 通用删除（逻辑删除）
// ==========================
func RemoveCategoryData(ctx context.Context, tag string, ids []string, workspace string) kitUtility.APIResult {
	if len(ids) == 0 {
		return kitUtility.APIResult{Code: 0, Message: "ID 列表不能为空"}
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	values := make([]any, 0, len(ids)+1)
	placeholders := make([]string, len(ids))
	for i, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			return kitUtility.APIResult{Code: 0, Message: "ID 不能为空"}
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
	checkQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id IN (%s) AND isdeleted = 0%s", tag, strings.Join(placeholders, ","), scopeWhere)
	if err := DBManager.QueryRow(ctx, checkQuery, values...).Scan(&visible); err != nil {
		return kitUtility.APIResult{Code: 0, Message: err.Error()}
	}
	if visible != int64(len(ids)) {
		return kitUtility.APIResult{Code: 0, Message: "当前记录不存在或已删除，请刷新列表后重试"}
	}

	utimePlaceholder := fmt.Sprintf("$%d", len(values)+1)
	query := fmt.Sprintf("UPDATE %s SET isdeleted = 1, utime = %s WHERE id IN (%s) AND isdeleted = 0%s", tag, utimePlaceholder, strings.Join(placeholders, ","), scopeWhere)
	result, err := DBManager.Exec(ctx, query, append(values, now)...)
	if err != nil {
		return kitUtility.APIResult{Code: 0, Message: err.Error()}
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return kitUtility.APIResult{Code: 0, Message: err.Error()}
	}
	if affected != int64(len(ids)) {
		return kitUtility.APIResult{Code: 0, Message: "删除未生效，请刷新列表后重试"}
	}
	return kitUtility.APIResult{Code: 1, Message: "删除成功"}
}

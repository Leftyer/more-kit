/** morekit_Device_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"runtime"
	"slices"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** 断言 GOOS 时用的平台名 by:Leftyer dt:2024-08-06 */
const deviceOSWindows = `windows`

/** TestUnit-DeviceGetInfo by:Leftyer dt:2024-08-06 */
func TestDeviceGetInfo(t *testing.T) {
	fmt.Println(`========== DeviceGetInfo Begin ==========`)
	info := morekit.DeviceGetInfo()
	if info == nil || info.HostID == `` {
		t.Fatal(`DeviceGetInfo returned nil or empty HostID`)
	}
	fmt.Println(`DeviceGetInfo:=>` + fmt.Sprintf(`%+v`, info))
	fmt.Println(`========== DeviceGetInfo End ==========`)
}

/** TestBenchmark-DeviceGetInfo by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetInfo(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetInfo Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetInfo()
	}
	fmt.Println(`========== BenchmarkDeviceGetInfo End ==========`)
}

/** TestUnit-DeviceGetId by:Leftyer dt:2024-08-06 */
func TestDeviceGetId(t *testing.T) {
	fmt.Println(`========== DeviceGetId Begin ==========`)
	id := morekit.DeviceGetId()
	if id == `` {
		t.Fatal(`DeviceGetId returned empty`)
	}
	fmt.Println(`DeviceGetId:=>`, id)
	fmt.Println(`========== DeviceGetId End ==========`)
}

/** TestBenchmark-DeviceGetId by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetId(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetId Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetId()
	}
	fmt.Println(`========== BenchmarkDeviceGetId End ==========`)
}

/** TestUnit-DeviceGetName by:Leftyer dt:2024-08-06 */
func TestDeviceGetName(t *testing.T) {
	fmt.Println(`========== DeviceGetName Begin ==========`)
	name := morekit.DeviceGetName()
	if name == `` {
		t.Fatal(`DeviceGetName returned empty`)
	}
	fmt.Println(`DeviceGetName:=>`, name)
	fmt.Println(`========== DeviceGetName End ==========`)
}

/** TestBenchmark-DeviceGetName by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetName(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetName Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetName()
	}
	fmt.Println(`========== BenchmarkDeviceGetName End ==========`)
}

/** TestUnit-DeviceGetBootTime by:Leftyer dt:2024-08-06 */
func TestDeviceGetBootTime(t *testing.T) {
	fmt.Println(`========== DeviceGetBootTime Begin ==========`)
	bt := morekit.DeviceGetBootTime()
	if bt == `` {
		t.Fatal(`DeviceGetBootTime returned empty`)
	}
	fmt.Println(`DeviceGetBootTime:=>`, bt)
	fmt.Println(`========== DeviceGetBootTime End ==========`)
}

/** TestBenchmark-DeviceGetBootTime by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetBootTime(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetBootTime Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetBootTime()
	}
	fmt.Println(`========== BenchmarkDeviceGetBootTime End ==========`)
}

/** TestUnit-DeviceGetBIOSUUID by:Leftyer dt:2024-08-06 */
func TestDeviceGetBIOSUUID(t *testing.T) {
	fmt.Println(`========== DeviceGetBIOSUUID Begin ==========`)
	uuid := morekit.DeviceGetBIOSUUID()
	if uuid == `` {
		t.Fatal(`DeviceGetBIOSUUID returned empty`)
	}
	fmt.Println(`DeviceGetBIOSUUID:=>`, uuid)
	fmt.Println(`========== DeviceGetBIOSUUID End ==========`)
}

/** TestBenchmark-DeviceGetBIOSUUID by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetBIOSUUID(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetBIOSUUID Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetBIOSUUID()
	}
	fmt.Println(`========== BenchmarkDeviceGetBIOSUUID End ==========`)
}

/** TestUnit-DeviceGetCPUName by:Leftyer dt:2024-08-06 */
func TestDeviceGetCPUName(t *testing.T) {
	fmt.Println(`========== DeviceGetCPUName Begin ==========`)
	name := morekit.DeviceGetCPUName()
	if name == `` {
		t.Fatal(`DeviceGetCPUName returned empty`)
	}
	fmt.Println(`DeviceGetCPUName:=>`, name)
	fmt.Println(`========== DeviceGetCPUName End ==========`)
}

/** TestBenchmark-DeviceGetCPUName by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetCPUName(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetCPUName Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetCPUName()
	}
	fmt.Println(`========== BenchmarkDeviceGetCPUName End ==========`)
}

/** TestUnit-DeviceGetCPUCores by:Leftyer dt:2024-08-06 */
func TestDeviceGetCPUCores(t *testing.T) {
	fmt.Println(`========== DeviceGetCPUCores Begin ==========`)
	cores := morekit.DeviceGetCPUCores()
	if cores == 0 {
		t.Fatal(`DeviceGetCPUCores returned 0`)
	}
	fmt.Println(`DeviceGetCPUCores:=>`, cores)
	fmt.Println(`========== DeviceGetCPUCores End ==========`)
}

/** TestBenchmark-DeviceGetCPUCores by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetCPUCores(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetCPUCores Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetCPUCores()
	}
	fmt.Println(`========== BenchmarkDeviceGetCPUCores End ==========`)
}

/** TestUnit-DeviceGetMemoryGB by:Leftyer dt:2024-08-06 */
func TestDeviceGetMemoryGB(t *testing.T) {
	fmt.Println(`========== DeviceGetMemoryGB Begin ==========`)
	gb := morekit.DeviceGetMemoryGB()
	if gb == 0 {
		t.Fatal(`DeviceGetMemoryGB returned 0`)
	}
	fmt.Println(`DeviceGetMemoryGB:=>` + fmt.Sprintf(`%.2f`, gb) + ` GB`)
	fmt.Println(`========== DeviceGetMemoryGB End ==========`)
}

/** TestBenchmark-DeviceGetMemoryGB by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetMemoryGB(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetMemoryGB Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetMemoryGB()
	}
	fmt.Println(`========== BenchmarkDeviceGetMemoryGB End ==========`)
}

/** TestUnit-DeviceGetDiskTotalGB by:Leftyer dt:2024-08-06 */
func TestDeviceGetDiskTotalGB(t *testing.T) {
	fmt.Println(`========== DeviceGetDiskTotalGB Begin ==========`)
	gb := morekit.DeviceGetDiskTotalGB()
	if gb == 0 {
		t.Fatal(`DeviceGetDiskTotalGB returned 0`)
	}
	fmt.Println(`DeviceGetDiskTotalGB:=>` + fmt.Sprintf(`%.2f`, gb) + ` GB`)
	fmt.Println(`========== DeviceGetDiskTotalGB End ==========`)
}

/** TestBenchmark-DeviceGetDiskTotalGB by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetDiskTotalGB(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetDiskTotalGB Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetDiskTotalGB()
	}
	fmt.Println(`========== BenchmarkDeviceGetDiskTotalGB End ==========`)
}

/** TestUnit-DeviceGetIPList by:Leftyer dt:2024-08-06 */
func TestDeviceGetIPList(t *testing.T) {
	fmt.Println(`========== DeviceGetIPList Begin ==========`)
	list := morekit.DeviceGetIPList()
	if len(list) == 0 {
		t.Fatal(`DeviceGetIPList returned empty`)
	}
	fmt.Println(`DeviceGetIPList:=>`, list)
	fmt.Println(`========== DeviceGetIPList End ==========`)
}

/** TestBenchmark-DeviceGetIPList by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetIPList(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetIPList Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetIPList()
	}
	fmt.Println(`========== BenchmarkDeviceGetIPList End ==========`)
}

/** TestUnit-DeviceGetMACList by:Leftyer dt:2024-08-06 */
func TestDeviceGetMACList(t *testing.T) {
	fmt.Println(`========== DeviceGetMACList Begin ==========`)
	list := morekit.DeviceGetMACList()
	if len(list) == 0 {
		t.Fatal(`DeviceGetMACList returned empty`)
	}
	fmt.Println(`DeviceGetMACList:=>`, list)
	fmt.Println(`========== DeviceGetMACList End ==========`)
}

/** TestBenchmark-DeviceGetMACList by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetMACList(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetMACList Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetMACList()
	}
	fmt.Println(`========== BenchmarkDeviceGetMACList End ==========`)
}

/** TestUnit-DeviceGetDefaultIP by:Leftyer dt:2024-08-06 */
func TestDeviceGetDefaultIP(t *testing.T) {
	fmt.Println(`========== DeviceGetDefaultIP Begin ==========`)
	ip := morekit.DeviceGetDefaultIP()
	if ip == `` {
		t.Fatal(`DeviceGetDefaultIP returned empty`)
	}
	fmt.Println(`DeviceGetDefaultIP:=>`, ip)
	fmt.Println(`========== DeviceGetDefaultIP End ==========`)
}

/** TestBenchmark-DeviceGetDefaultIP by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetDefaultIP(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetDefaultIP Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetDefaultIP()
	}
	fmt.Println(`========== BenchmarkDeviceGetDefaultIP End ==========`)
}

/** TestUnit-ProcessStart by:Leftyer dt:2024-08-06 */
func TestProcessStart(t *testing.T) {
	fmt.Println(`========== ProcessStart Begin ==========`)
	var exePath string
	var args []string
	switch runtime.GOOS {
	case deviceOSWindows:
		exePath = `C:\Windows\System32\timeout.exe`
		args = []string{`/t`, `1`}
	default:
		exePath = `/bin/sleep`
		args = []string{`1`}
	}
	if err := morekit.ProcessStart(exePath, args, ``); err != nil {
		t.Fatalf(`ProcessStart failed: %v`, err)
	}
	fmt.Println(`ProcessStart:=>OK`)
	fmt.Println(`========== ProcessStart End ==========`)
}

/** TestBenchmark-ProcessStart by:Leftyer dt:2024-08-06 */
func BenchmarkProcessStart(b *testing.B) {
	fmt.Println(`========== BenchmarkProcessStart Begin ==========`)
	var exePath string
	switch runtime.GOOS {
	case deviceOSWindows:
		exePath = `C:\Windows\System32\timeout.exe`
	default:
		exePath = `/bin/sleep`
	}
	for b.Loop() {
		_ = morekit.ProcessStart(exePath, []string{`0`}, ``)
	}
	fmt.Println(`========== BenchmarkProcessStart End ==========`)
}

/** memorySnapshotDB 以共享内存 SQLite 验证公共快照接口 by:Leftyer dt:2024-08-06 */
type memorySnapshotDB struct {
	db *sql.DB
}

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) Raw() any { return m.db }

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) GetTableNames(ctx context.Context) ([]string, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table';`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) GetTableColumns(ctx context.Context, table string) ([]kitdb.ColumnInfo, error) {
	return nil, fmt.Errorf(`快照测试不需要读取表字段`)
}

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) Exec(ctx context.Context, query string, args ...any) (kitdb.DBResult, error) {
	return m.db.ExecContext(ctx, query, args...)
}

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) Query(ctx context.Context, query string, args ...any) (kitdb.Rows, error) {
	return m.db.QueryContext(ctx, query, args...)
}

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) QueryRow(ctx context.Context, query string, args ...any) kitdb.Row {
	return m.db.QueryRowContext(ctx, query, args...)
}

/** by:Leftyer dt:2024-08-06 */
func (m *memorySnapshotDB) Close() error { return m.db.Close() }

/** TestSnapshotSQLiteStore 覆盖默认表、缺失键、UPSERT 往返和空快照语义 by:Leftyer dt:2024-08-06 */
func TestSnapshotSQLiteStore(t *testing.T) {
	rawDB, err := sql.Open(`sqlite3`, `file:snapshot_test?mode=memory&cache=shared`)
	if err != nil {
		t.Fatalf(`打开内存 SQLite 失败：%v`, err)
	}
	rawDB.SetMaxOpenConns(1)
	if err := rawDB.Ping(); err != nil {
		_ = rawDB.Close()
		skipIfNoCGO(t, err)
		t.Fatalf(`连接内存 SQLite 失败：%v`, err)
	}
	db := &memorySnapshotDB{db: rawDB}
	t.Cleanup(func() { _ = db.Close() })

	store, err := morekit.NewSQLiteSnapshotStore(db, ``)
	if err != nil {
		t.Fatalf(`初始化快照存储失败：%v`, err)
	}
	tables, err := db.GetTableNames(context.Background())
	if err != nil {
		t.Fatalf(`读取快照表失败：%v`, err)
	}
	if !slices.Contains(tables, `state_snapshots`) {
		t.Fatalf(`空表名未使用默认表：%v`, tables)
	}

	missing, err := store.Load(`missing`)
	if err != nil || missing != nil {
		t.Fatalf(`不存在的 key 应返回 nil：value=%v err=%v`, missing, err)
	}
	empty, err := morekit.SnapshotLoadOrEmpty(store, `missing`)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf(`LoadOrEmpty 应返回非 nil 空切片：value=%v err=%v`, empty, err)
	}

	if err := store.Save(`queue`, []byte(`first`)); err != nil {
		t.Fatalf(`首次保存失败：%v`, err)
	}
	if err := store.Save(`queue`, []byte(`second`)); err != nil {
		t.Fatalf(`UPSERT 保存失败：%v`, err)
	}
	loaded, err := store.Load(`queue`)
	if err != nil || !bytes.Equal(loaded, []byte(`second`)) {
		t.Fatalf(`Save→Load 往返不一致：value=%q err=%v`, loaded, err)
	}
}

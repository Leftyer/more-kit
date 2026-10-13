/*
 * morekit.go Kit-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package morekit

import (
	"mime/multipart"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitDB"
	"gitee.com/Leftyer/more-kit/internal/kitDate"
	"gitee.com/Leftyer/more-kit/internal/kitDevice"
	"gitee.com/Leftyer/more-kit/internal/kitEncoding"
	"gitee.com/Leftyer/more-kit/internal/kitEncryption"
	"gitee.com/Leftyer/more-kit/internal/kitExcel"
	"gitee.com/Leftyer/more-kit/internal/kitFile"
	"gitee.com/Leftyer/more-kit/internal/kitGRPC"
	"gitee.com/Leftyer/more-kit/internal/kitMapper"
	"gitee.com/Leftyer/more-kit/internal/kitNetwork"
	"gitee.com/Leftyer/more-kit/internal/kitRepository"
	"gitee.com/Leftyer/more-kit/internal/kitTemplate"
	"gitee.com/Leftyer/more-kit/internal/kitUtility"
	"github.com/shirou/gopsutil/host"
	excelize "github.com/xuri/excelize/v2"
	"google.golang.org/grpc"
)

type (
	/* Entity-APIResult by:Leftyer dt:2025-11-01 */
	APIResult = kitUtility.APIResult

	/* Entity-BaseIdEntity by:Leftyer dt:2025-11-01 */
	BaseIdEntity = kitUtility.BaseIdEntity

	/* Entity-BasePageEntity by:Leftyer dt:2025-11-01 */
	BasePageEntity = kitUtility.BasePageEntity

	/* Entity-BaseEntity by:Leftyer dt:2025-11-01 */
	BaseEntity = kitUtility.BaseEntity

	/* Entity-PageResult by:Leftyer dt:2025-11-01 */
	PageResult[T any] = kitUtility.PageResult[T]
)

/*---------------  Device Area ---------------*/

/* Device-GetInfo by:Leftyer dt:2025-11-01 */
func DeviceGetInfo() *host.InfoStat {
	return kitDevice.GetDeviceInfo()
}

/* Device-GetId by:Leftyer dt:2025-11-01 */
func DeviceGetId() string {
	return kitDevice.GetDeviceId()
}

/* Device-GetName by:Leftyer dt:2025-11-01 */
func DeviceGetName() string {
	return kitDevice.GetDeviceName()
}

/* Device-GetBootTime by:Leftyer dt:2025-11-01 */
func DeviceGetBootTime() string {
	return kitDevice.GetBootTime().Format("2006-01-02 15:04:05")
}

/* Device-GetBIOSUUID by:Leftyer dt:2025-11-01 */
func DeviceGetBIOSUUID() string {
	return kitDevice.GetBIOSUUID()
}

/* Device-GetCPUName by:Leftyer dt:2025-11-01 */
func DeviceGetCPUName() string {
	return kitDevice.GetCPUName()
}

/* Device-GetCPUCores by:Leftyer dt:2025-11-01 */
func DeviceGetCPUCores() int {
	return kitDevice.GetCPUCores()
}

/* Device-GetMemoryGB by:Leftyer dt:2025-11-01 */
func DeviceGetMemoryGB() float64 {
	return kitDevice.GetMemoryGB()
}

/* Device-GetDiskTotalGB by:Leftyer dt:2025-11-01 */
func DeviceGetDiskTotalGB() float64 {
	return kitDevice.GetDiskTotalGB()
}

/* Device-GetIPList by:Leftyer dt:2025-11-01 */
func DeviceGetIPList() []string {
	return kitDevice.GetIPList()
}

/* Device-GetMACList by:Leftyer dt:2025-11-01 */
func DeviceGetMACList() []string {
	return kitDevice.GetMACList()
}

/* Device-GetDefaultIP by:Leftyer dt:2025-11-01 */
func DeviceGetDefaultIP() string {
	return kitDevice.GetDefaultIP()
}

/* Process-Start by:Leftyer dt:2025-11-01 */
func ProcessStart(exePath string, args []string, workDir string) error {
	return kitDevice.StartProcess(exePath, args, workDir)
}

/*---------------  File Area ---------------*/

type (
	/* File-Config by:Leftyer dt:2025-11-01 */
	FileConfig = kitFile.FileConfig
	/* File-UploadResult by:Leftyer dt:2025-11-01 */
	UploadResult = kitFile.UploadResult
)

/* File-IsExist by:Leftyer dt:2025-11-01 */
func FileIsExist(path string) bool {
	return kitFile.IsFileExist(path)
}

/* File-Copy by:Leftyer dt:2025-11-01 */
func FileCopy(src, dst string) error {
	return kitFile.CopyFile(src, dst)
}

/* File-Read by:Leftyer dt:2025-11-01 */
func FileRead(filePath string) (string, error) {
	return kitFile.ReadFile(filePath)
}

/* File-ReadLarge by:Leftyer dt:2026-08-07 */
func FileReadLarge(path string) (string, error) {
	return kitFile.ReadLargeFile(path)
}

/* File-Write by:Leftyer dt:2025-11-01 */
func FileWrite(filePath string, content string, isAppend bool) error {
	return kitFile.WriteFile(filePath, content, isAppend)
}

/* File-ReadJson by:Leftyer dt:2025-11-01 */
func FileReadJson[T any](path string) (*T, error) {
	return kitFile.ReadJSON[T](path)
}

/* File-WriteJson by:Leftyer dt:2025-11-01 */
func FileWriteJson[T any](path string, obj T) error {
	return kitFile.WriteJSON(path, obj)
}

/* File-ReadGob by:Leftyer dt:2025-11-01 */
func FileReadGob[T any](path string) (*T, error) {
	return kitFile.ReadGob[T](path)
}

/* File-WriteGob by:Leftyer dt:2025-11-01 */
func FileWriteGob[T any](path string, v T) error {
	return kitFile.WriteGob(path, v)
}

/* Folder-IsExist by:Leftyer dt:2025-11-01 */
func FolderIsExist(path string, isClear int) bool {
	return kitFile.IsFolderExist(path, isClear)
}

/* Folder-Copy by:Leftyer dt:2025-11-01 */
func FolderCopy(src, dst string) error {
	return kitFile.CopyFolder(src, dst)
}

/* Folder-Clear by:Leftyer dt:2025-11-01 */
func FolderClear(path string) error {
	return kitFile.ClearFolder(path)
}

/* File-Upload by:Leftyer dt:2025-11-01 */
func FileUpload(subDir string, file *multipart.FileHeader) (*kitFile.UploadResult, error) {
	cfg := kitFile.FileConfig{
		UploadRoot: "./wwwroot/Uploads",
	}
	return kitFile.UploadFile(cfg, subDir, file)
}

/* File-UploadWithConfig by:Leftyer dt:2025-11-01 */
func FileUploadWithConfig(cfg kitFile.FileConfig, subDir string, file *multipart.FileHeader) (*kitFile.UploadResult, error) {
	return kitFile.UploadFile(cfg, subDir, file)
}

/* File-BuildFileName by:Leftyer dt:2025-11-01 */
func BuildFileName(ext string) string {
	return kitFile.BuildFileName(ext)
}

/* File-SafeName by:Leftyer dt:2026-09-21 */
func FileSafeName(name string) string {
	return kitFile.SafeFileName(name)
}

/* File-CopyBuffered by:Leftyer dt:2026-10-13 1MB缓冲流式复制 */
func FileCopyBuffered(src, dst string) error {
	return kitFile.CopyFileBuffered(src, dst)
}

/* File-Logger by:Leftyer dt:2026-10-13 创建追加写日志函数 */
func FileLogger(logPath string) func(format string, args ...any) {
	return kitFile.FileLogger(logPath)
}

/*---------------  Json Area ---------------*/

/* Json-Read by:Leftyer dt:2025-11-01 */
func JsonRead[T any](path string) (*T, error) {
	return kitFile.ReadJSON[T](path)
}

/* Json-Write by:Leftyer dt:2025-11-01 */
func JsonWrite[T any](path string, obj T) error {
	return kitFile.WriteJSON(path, obj)
}

/*---------------  Gob Area ---------------*/

/* Gob-Read by:Leftyer dt:2025-11-01 */
func GobRead[T any](path string) (*T, error) {
	return kitFile.ReadGob[T](path)
}

/* Gob-Write by:Leftyer dt:2025-11-01 */
func GobWrite[T any](path string, obj T) error {
	return kitFile.WriteGob(path, obj)
}

/*---------------  Date Area ---------------*/

/* Date-FormatDay by:Leftyer dt:2025-11-01 */
func DateFormatDay(d string) string {
	return kitDate.DateFormatDay(d)
}

/*---------------  Utility Area ---------------*/

/* AppData-Path by:Leftyer dt:2025-11-01 */
func AppDataPath(appName string) (string, error) {
	return kitUtility.AppDataPath(appName)
}

/* Version-Compare by:Leftyer dt:2026-09-21 */
func VersionCompare(cur, latest string) int {
	return kitUtility.CompareVersion(cur, latest)
}

/* Utility-ToString by:Leftyer dt:2026-10-13 任意值转字符串 */
func ToString(v any) string {
	return kitUtility.ToString(v)
}

/* Utility-SqlQuote by:Leftyer dt:2026-10-13 SQL 值转义加引号 */
func SqlQuote(v any) string {
	return kitUtility.SqlQuote(v)
}

/*---------------  Database Area ---------------*/

/* DataBase-type-difine by:Leftyer dt:2025-11-01 */
const (
	DBTypePostgreSQL = kitDB.DBTypePostgreSQL
	DBTypeSQLite     = kitDB.DBTypeSQLite
)

type (
	/* Database-DBConfig by:Leftyer dt:2025-11-19 */
	DBConfig = kitDB.DBConfig
	/* Database-DBer by:Leftyer dt:2025-11-19 */
	DBer = kitDB.DBer
)

/* Database-Core by:Leftyer dt:2025-11-01 */
func DBCore(acfg DBConfig) (DBer, error) {
	return kitDB.DBCore(acfg)
}

/* Database-LogSql by:Leftyer dt:2026-09-21 */
func DBLogSql(sql string, args ...any) string {
	return kitDB.LogSql(sql, args...)
}

/* Database-Placeholders by:Leftyer dt:2026-10-13 生成 $1,$2,... 占位符 */
func DBPlaceholders(n int) string {
	return kitDB.Placeholders(n)
}

/* Database-SortedValues by:Leftyer dt:2026-10-13 按键排序返回字段名与值 */
func DBSortedValues(data map[string]any) ([]string, []any) {
	return kitDB.SortedValues(data)
}

/* Database-ColumnType by:Leftyer dt:2026-10-13 按 Go 值推断 SQL 列类型 */
func DBColumnType(value any) string {
	return kitDB.ColumnType(value)
}

/*---------------  Repository Area ---------------*/

type (
	/* Repository-IBaseRepository by:Leftyer dt:2026-10-13 */
	IBaseRepository[T any, DTO any] = kitRepository.IBaseRepository[T, DTO]
	/* Repository-BaseRepository by:Leftyer dt:2026-10-13 */
	BaseRepository[T any, DTO any] = kitRepository.BaseRepository[T, DTO]
	/* Repository-WhereBuilder by:Leftyer dt:2026-10-13 */
	WhereBuilder[DTO any] = kitRepository.WhereBuilder[DTO]
)

var (
	/* Repository-ErrRecordNotFound by:Leftyer dt:2026-10-13 */
	ErrRecordNotFound = kitRepository.ErrRecordNotFound
	/* Repository-ErrEmptyList by:Leftyer dt:2026-10-13 */
	ErrEmptyList = kitRepository.ErrEmptyList
	/* Repository-ErrInvalidID by:Leftyer dt:2026-10-13 */
	ErrInvalidID = kitRepository.ErrInvalidID
	/* Repository-ErrEntityBase by:Leftyer dt:2026-10-13 */
	ErrEntityBase = kitRepository.ErrEntityBase
	/* Repository-ErrSqlEmpty by:Leftyer dt:2026-10-13 */
	ErrSqlEmpty = kitRepository.ErrSqlEmpty
)

/* Repository-BaseRepo by:Leftyer dt:2026-10-13 */
func BaseRepo[T any, DTO any](db DBer, tableName string, builder WhereBuilder[DTO]) *BaseRepository[T, DTO] {
	return kitRepository.BaseRepo[T, DTO](db, tableName, builder)
}

/* Repository-SetLogger by:Leftyer dt:2026-10-13 自定义仓储错误日志输出 */
func RepositorySetLogger(fn func(format string, args ...any)) {
	kitRepository.Logger = fn
}

/* Repository-BuildWhere by:Leftyer dt:2026-10-13 通用查询条件拼接：id / idIn / ctime 区间 */
func BuildWhere(id string, idIn []string, beginCTime string, endCTime string, sb *strings.Builder) []any {
	return kitRepository.BuildWhere(id, idIn, beginCTime, endCTime, sb)
}

/*---------------  Template Area ---------------*/

/* Template-TmplConfig by:Leftyer dt:2025-11-19 */
type TmplConfig = kitTemplate.TmplConfig

/* Template-TplLoad by:Leftyer dt:2025-11-01 */
func TplLoad(cfg TmplConfig) error {
	return kitTemplate.LoadTpl(cfg)
}

/*---------------  Network Area ---------------*/

/* Network-IsPortActivate by:Leftyer dt:2025-11-21 */
func NetworkIsPortActivate(port int) bool {
	return kitNetwork.IsPortActivate(port)
}

/* Network-GetFreePort by:Leftyer dt:2025-11-21 */
func NetworkGetFreePort() int {
	return kitNetwork.GetFreePort()
}

/*---------------  Encryption Area ---------------*/

/* Encryption-Md5 by:Leftyer dt:2025-11-01 */
func EncMd5(plaintext string) string {
	return kitEncryption.Md5Str(plaintext)
}

/* Encryption-Sha1 by:Leftyer dt:2025-11-01 */
func EncSha1(plaintext string) string {
	return kitEncryption.Sha1Str(plaintext)
}

/* Encryption-Sha256 by:Leftyer dt:2025-11-01 */
func EncSha256(plaintext string) string {
	return kitEncryption.Sha256Str(plaintext)
}

/* Encryption-Sha512 by:Leftyer dt:2025-11-01 */
func EncSha512(plaintext string) string {
	return kitEncryption.Sha512Str(plaintext)
}

/* Encryption-HmacSha256 by:Leftyer dt:2025-11-01 */
func EncHmacSha256(plaintext, key string) string {
	return kitEncryption.HmacSha256Str(plaintext, key)
}

/* Encryption-HmacSha512 by:Leftyer dt:2025-11-01 */
func EncHmacSha512(plaintext, key string) string {
	return kitEncryption.HmacSha512Str(plaintext, key)
}

/* Encryption-AesGcmEncrypt by:Leftyer dt:2025-11-01 */
func EncAesGcmEncrypt(plaintext, key string) (string, error) {
	return kitEncryption.AesGcmEncrypt(plaintext, key)
}

/* Encryption-AesGcmDecrypt by:Leftyer dt:2025-11-01 */
func EncAesGcmDecrypt(ciphertext, key string) (string, error) {
	return kitEncryption.AesGcmDecrypt(ciphertext, key)
}

/* Encryption-AesCbcEncrypt by:Leftyer dt:2025-11-01 */
func EncAesCbcEncrypt(plaintext, key string) (string, error) {
	return kitEncryption.AesCbcEncrypt(plaintext, key)
}

/* Encryption-AesCbcDecrypt by:Leftyer dt:2025-11-01 */
func EncAesCbcDecrypt(ciphertext, key string) (string, error) {
	return kitEncryption.AesCbcDecrypt(ciphertext, key)
}

/* Encryption-DesEncrypt by:Leftyer dt:2025-11-01 */
func EncDesEncrypt(plaintext, key string) (string, error) {
	return kitEncryption.DesEncrypt(plaintext, key)
}

/* Encryption-DesDecrypt by:Leftyer dt:2025-11-01 */
func EncDesDecrypt(ciphertext, key string) (string, error) {
	return kitEncryption.DesDecrypt(ciphertext, key)
}

/* Encryption-Base64Encode by:Leftyer dt:2025-11-01 */
func EncBase64Encode(plaintext string) string {
	return kitEncryption.Base64Encode(plaintext)
}

/* Encryption-Base64Decode by:Leftyer dt:2025-11-01 */
func EncBase64Decode(ciphertext string) (string, error) {
	return kitEncryption.Base64Decode(ciphertext)
}

/* Encryption-Base64UrlEncode by:Leftyer dt:2025-11-01 */
func EncBase64URLEncode(plaintext string) string {
	return kitEncryption.Base64URLEncode(plaintext)
}

/* Encryption-Base64UrlDecode by:Leftyer dt:2025-11-01 */
func EncBase64URLDecode(ciphertext string) (string, error) {
	return kitEncryption.Base64URLDecode(ciphertext)
}

/* Encryption-RsaGenerateKey by:Leftyer dt:2025-11-01 */
func EncRsaGenerateKey(bits int) (priKey, pubKey string, err error) {
	return kitEncryption.RsaGenerateKey(bits)
}

/* Encryption-RsaEncrypt by:Leftyer dt:2025-11-01 */
func EncRsaEncrypt(plaintext, pubKey string) (string, error) {
	return kitEncryption.RsaEncrypt(plaintext, pubKey)
}

/* Encryption-RsaDecrypt by:Leftyer dt:2025-11-01 */
func EncRsaDecrypt(ciphertext, priKey string) (string, error) {
	return kitEncryption.RsaDecrypt(ciphertext, priKey)
}

/* Encryption-RsaSign by:Leftyer dt:2025-11-01 */
func EncRsaSign(data, priKey string) (string, error) {
	return kitEncryption.RsaSign(data, priKey)
}

/* Encryption-RsaVerify by:Leftyer dt:2025-11-01 */
func EncRsaVerify(data, sign, pubKey string) error {
	return kitEncryption.RsaVerify(data, sign, pubKey)
}

/* Encryption-UrlEncode by:Leftyer dt:2025-11-01 */
func EncUrlEncode(plaintext string) string {
	return kitEncryption.UrlEncode(plaintext)
}

/* Encryption-UrlDecode by:Leftyer dt:2025-11-01 */
func EncUrlDecode(ciphertext string) (string, error) {
	return kitEncryption.UrlDecode(ciphertext)
}

/* Encryption-Argon2idHash by:Leftyer dt:2025-11-01 */
func EncArgon2idHash(password string) (string, error) {
	return kitEncryption.Argon2idHash(password)
}

/* Encryption-Argon2idVerify by:Leftyer dt:2025-11-01 */
func EncArgon2idVerify(password, encodedHash string) (bool, error) {
	return kitEncryption.Argon2idVerify(password, encodedHash)
}

/* Encryption-BcryptHash by:Leftyer dt:2025-11-01 */
func EncBcryptHash(password string) (string, error) {
	return kitEncryption.BcryptHash(password)
}

/* Encryption-BcryptVerify by:Leftyer dt:2025-11-01 */
func EncBcryptVerify(password, hash string) bool {
	return kitEncryption.BcryptVerify(password, hash)
}

/*---------------  Encoding Area ---------------*/

/* Encoding-DecodeText by:Leftyer dt:2026-09-21 */
func DecodeText(raw []byte) (string, error) {
	return kitEncoding.DecodeText(raw)
}

/* Encoding-EncodeGBK by:Leftyer dt:2026-09-21 */
func EncodeGBK(s string) ([]byte, error) {
	return kitEncoding.EncodeGBK(s)
}

/*---------------  Mapper Area ---------------*/
/** MapperSingle 单对象转换 by:Leftyer dt:2026-08-06 */
func MapperSingle[Src any, Dst any](src Src) Dst {
	return kitMapper.MapperSingle[Src, Dst](src)
}

/** MapperBatch 切片批量转换 by:Leftyer dt:2026-08-06 */
func MapperBatch[Src any, Dst any](src []Src) []Dst {
	return kitMapper.MapperBatch[Src, Dst](src)
}

/*---------------  Excel Area ---------------*/

/* Excel-NewFile by:Leftyer dt:2026-10-13 创建 Excel 并写入表头 */
func ExcelNewFile(sheet string, header []any) *excelize.File {
	return kitExcel.NewFile(sheet, header)
}

/* Excel-SetColWidth by:Leftyer dt:2026-10-13 设置指定列宽 */
func ExcelSetColWidth(f *excelize.File, sheet string, col, width int) {
	kitExcel.SetColWidth(f, sheet, col, width)
}

/* Excel-SetRow by:Leftyer dt:2026-10-13 写入数据行 */
func ExcelSetRow(f *excelize.File, sheet string, row int, vals []any) error {
	return kitExcel.SetRow(f, sheet, row, vals)
}

/* Excel-WriteBytes by:Leftyer dt:2026-10-13 将工作簿序列化为字节 */
func ExcelWriteBytes(f *excelize.File) ([]byte, error) {
	return kitExcel.WriteBytes(f)
}

/* Excel-Build by:Leftyer dt:2026-10-13 根据表头/行/列宽生成 xlsx */
func ExcelBuild(sheet string, header []any, rows [][]any, widths []int) ([]byte, error) {
	return kitExcel.Build(sheet, header, rows, widths)
}

/*---------------  GRPC Area ---------------*/

/* GRPC-CallOptions by:Leftyer dt:2026-10-13 带消息大小限制的调用选项 */
func GrpcCallOptions(maxMsgSize int) []grpc.CallOption {
	return kitGRPC.CallOptions(maxMsgSize)
}

/* GRPC-NewClient by:Leftyer dt:2026-10-13 带大小限制拦截器的 insecure 客户端连接 */
func GrpcNewClient(target string, maxMsgSize int) (*grpc.ClientConn, error) {
	return kitGRPC.NewClient(target, maxMsgSize)
}

/* GRPC-NewServer by:Leftyer dt:2026-10-13 带默认拦截器扩展点的服务端 */
func GrpcNewServer() *grpc.Server {
	return kitGRPC.NewServer()
}

/* morekit.go Kit-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package morekit

import (
	"context"
	"database/sql"
	"encoding/base64"
	"fmt"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"
	"uuid"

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
	"github.com/jackc/pgx/v5/pgxpool"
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

/* Database-Placeholders by:Leftyer dt:2026-10-13 */
func DBPlaceholders(n int) string {
	return kitDB.Placeholders(n)
}

/* Database-SortedValues by:Leftyer dt:2026-10-13 */
func DBSortedValues(data map[string]any) ([]string, []any) {
	return kitDB.SortedValues(data)
}

/* Database-ColumnType by:Leftyer dt:2026-10-13 */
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
	return kitRepository.BaseRepo[T](db, tableName, builder)
}

/* Repository-SetLogger by:Leftyer dt:2026-10-13 */
func RepositorySetLogger(fn func(format string, args ...any)) {
	kitRepository.Logger = fn
}

/* Repository-BuildWhere by:Leftyer dt:2026-10-13 */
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

/* Excel-NewFile by:Leftyer dt:2026-10-13 */
func ExcelNewFile(sheet string, header []any) *excelize.File {
	return kitExcel.NewFile(sheet, header)
}

/* Excel-SetColWidth by:Leftyer dt:2026-10-13 */
func ExcelSetColWidth(f *excelize.File, sheet string, col, width int) {
	kitExcel.SetColWidth(f, sheet, col, width)
}

/* Excel-SetRow by:Leftyer dt:2026-10-13 */
func ExcelSetRow(f *excelize.File, sheet string, row int, vals []any) error {
	return kitExcel.SetRow(f, sheet, row, vals)
}

/* Excel-WriteBytes by:Leftyer dt:2026-10-13 */
func ExcelWriteBytes(f *excelize.File) ([]byte, error) {
	return kitExcel.WriteBytes(f)
}

/* Excel-Build by:Leftyer dt:2026-10-13 */
func ExcelBuild(sheet string, header []any, rows [][]any, widths []int) ([]byte, error) {
	return kitExcel.Build(sheet, header, rows, widths)
}

/*---------------  GRPC Area ---------------*/

/* GRPC-CallOptions by:Leftyer dt:2026-10-13 */
func GrpcCallOptions(maxMsgSize int) []grpc.CallOption {
	return kitGRPC.CallOptions(maxMsgSize)
}

/* GRPC-NewClient by:Leftyer dt:2026-10-13 */
func GrpcNewClient(target string, maxMsgSize int) (*grpc.ClientConn, error) {
	return kitGRPC.NewClient(target, maxMsgSize)
}

/* GRPC-NewServer by:Leftyer dt:2026-10-13 */
func GrpcNewServer() *grpc.Server {
	return kitGRPC.NewServer()
}

/*---------------  Manager / Model Area ---------------*/

/* SetDBManager 注入 sqlite */
func SetDBManager(db DBer) { kitRepository.SetDBManager(db) }

/* SetPGDBManager 注入 postgresql */
func SetPGDBManager(db DBer) { kitRepository.SetPGDBManager(db) }

/* SetCurrentUserInfo 设置当前登录用户信息 */
func SetCurrentUserInfo(u *SysUserQuery) { CurrentUserInfo = u }

/* GetCurrentUserInfo 获取当前登录用户信息 */
func GetCurrentUserInfo() *SysUserQuery { return CurrentUserInfo }

/* ColumnMeta 通用分类数据列定义 */
type ColumnMeta = kitRepository.ColumnMeta

/* SetCategoryColumnMap 注入通用分类列配置 */
func SetCategoryColumnMap(m map[string][]ColumnMeta) { kitRepository.CategoryColumnMap = m }

/*---------------  Sys 数据模型 ---------------*/

type (
	SysAction           = kitRepository.SysAction
	SysActionDto        = kitRepository.SysActionDto
	SysActionQuery      = kitRepository.SysActionQuery
	SysCategory         = kitRepository.SysCategory
	SysCategoryDto      = kitRepository.SysCategoryDto
	SysCategoryQuery    = kitRepository.SysCategoryQuery
	SysDict             = kitRepository.SysDict
	SysDictDto          = kitRepository.SysDictDto
	SysDictQuery        = kitRepository.SysDictQuery
	SysLog              = kitRepository.SysLog
	SysLogDto           = kitRepository.SysLogDto
	SysLogQuery         = kitRepository.SysLogQuery
	SysOrg              = kitRepository.SysOrg
	SysOrgDto           = kitRepository.SysOrgDto
	SysOrgQuery         = kitRepository.SysOrgQuery
	SysRole             = kitRepository.SysRole
	SysRoleDto          = kitRepository.SysRoleDto
	SysRoleQuery        = kitRepository.SysRoleQuery
	SysRolePermis       = kitRepository.SysRolePermis
	SysRolePermisDto    = kitRepository.SysRolePermisDto
	SysRolePermisQuery  = kitRepository.SysRolePermisQuery
	SysUser             = kitRepository.SysUser
	SysUserDto          = kitRepository.SysUserDto
	SysUserQuery        = kitRepository.SysUserQuery
	SysUserOrgRole      = kitRepository.SysUserOrgRole
	SysUserOrgRoleDto   = kitRepository.SysUserOrgRoleDto
	SysUserOrgRoleQuery = kitRepository.SysUserOrgRoleQuery
)

/*---------------  BizApproval 数据模型 ---------------*/

type (
	BizApproval              = kitRepository.BizApproval
	BizApprovalDto           = kitRepository.BizApprovalDto
	BizApprovalQuery         = kitRepository.BizApprovalQuery
	BizApprovalFlow          = kitRepository.BizApprovalFlow
	BizApprovalFlowDto       = kitRepository.BizApprovalFlowDto
	BizApprovalFlowQuery     = kitRepository.BizApprovalFlowQuery
	BizApprovalFlowNode      = kitRepository.BizApprovalFlowNode
	BizApprovalFlowNodeDto   = kitRepository.BizApprovalFlowNodeDto
	BizApprovalFlowNodeQuery = kitRepository.BizApprovalFlowNodeQuery
	BizApprovalRecord        = kitRepository.BizApprovalRecord
	BizApprovalRecordDto     = kitRepository.BizApprovalRecordDto
	BizApprovalRecordQuery   = kitRepository.BizApprovalRecordQuery
	BizApprovalTask          = kitRepository.BizApprovalTask
	BizApprovalTaskDto       = kitRepository.BizApprovalTaskDto
	BizApprovalTaskQuery     = kitRepository.BizApprovalTaskQuery
)

/* managerConfig.go 管理器运行配置（由宿主应用注入） */

/* 运行配置 */
var (
	CachePath      string
	Version        = "v1.0.0"
	IsOnline       = false
	EnableShare    = true
	EnableApproval = false
)

/* Logger 管理器日志输出，默认标准库 log */
var Logger = log.Printf

/* SetCachePath 设置缓存目录 */
func SetCachePath(p string) { CachePath = p }

/* SetVersion 设置应用版本 */
func SetVersion(v string) { Version = v }

/* SetIsOnline 设置在线状态 */
func SetIsOnline(b bool) { IsOnline = b }

/* SetFeatureFlags 设置功能开关 */
func SetFeatureFlags(share, approval bool) { EnableShare, EnableApproval = share, approval }

/* SetManagerLogger 自定义管理器日志输出 */
func SetManagerLogger(fn func(format string, args ...any)) { Logger = fn }

/* managerVersion.go 版本升级 */

/* CheckLatestVersion 检查最新版本 */
func CheckLatestVersion(ctx context.Context, currentVersion string) (latestVersion string, hasUpdate bool, err error) {
	if !IsOnline {
		return "", false, fmt.Errorf("离线")
	}
	sysDictRepo := kitRepository.SysDictRepo(kitRepository.PGDBManager)
	dto := kitRepository.SysDictDto{Dickey: "LASTESTVERSION"}

	config, err := sysDictRepo.GetSingle(ctx, dto)
	if err != nil {
		Logger(fmt.Sprintf("[CheckLatestVersion] 配置查询失败: %v", err))
		return "", false, err
	}

	latestVersion = config.DicVal
	hasUpdate = kitUtility.CompareVersion(currentVersion, latestVersion) < 0

	return latestVersion, hasUpdate, nil
}

/* manager.go 基础通用管理器 */

/** 当前登录用户信息 */
var CurrentUserInfo *kitRepository.SysUserQuery

/** 全局服务 */
type GlobalService struct{}

/** 创建全局服务实例 */
func ManGlobalService() *GlobalService {
	return &GlobalService{}
}

/** 获取缓存目录 */
func (s *GlobalService) GetCachePath(ctx context.Context) kitUtility.APIResult {
	return kitUtility.APIResult{Code: 1, Message: "获取成功", Data: CachePath}
}

/** 获取系统信息 */
func (s *GlobalService) GetSysInfo(ctx context.Context) kitUtility.APIResult {
	if !IsOnline {
		return kitUtility.APIResult{Code: 0, Message: "离线"}
	}
	dict, err := kitRepository.SysDictRepo(kitRepository.PGDBManager).GetSingle(ctx, kitRepository.SysDictDto{Dickey: "PRODUCTNAME"})
	if err != nil {
		Logger(fmt.Sprintf("[GetSysInfo] 配置查询失败: %v", err))
		return fail("获取系统信息失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "获取成功", Data: map[string]any{"currentVersion": Version, "productName": dict.DicVal}}
}

/** 获取功能开关配置 */
func (s *GlobalService) GetFeatureFlags(ctx context.Context) kitUtility.APIResult {
	return kitUtility.APIResult{Code: 1, Message: "获取成功", Data: map[string]any{
		"enableShare":    EnableShare,
		"enableApproval": EnableApproval,
	}}
}

/** 检查最新版本 */
func (s *GlobalService) CheckLatestVersion(ctx context.Context) kitUtility.APIResult {
	latestVersion, hasUpdate, err := CheckLatestVersion(ctx, Version)
	if err != nil {
		return fail("检查新版本失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "检查成功", Data: map[string]any{"currentVersion": Version, "latestVersion": latestVersion, "hasUpdate": hasUpdate}}
}

/** 同步用户信息 */
func (s *GlobalService) SyncCurrentUserInfo(ctx context.Context, model kitRepository.SysUserQuery) kitUtility.APIResult {
	if model.Id == "" {
		return kitUtility.APIResult{Code: 0, Message: "同步失败"}
	}
	dto := kitMapper.MapperSingle[kitRepository.SysUserQuery, kitRepository.SysUserDto](model)
	user, err := kitRepository.SysUserRepo(kitRepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		user = kitMapper.MapperSingle[kitRepository.SysUserDto, *kitRepository.SysUser](dto)
	}
	result := kitMapper.MapperSingle[*kitRepository.SysUser, kitRepository.SysUserQuery](user)
	result.Roles, result.Orgs, result.RoleNames, result.OrgNames = getUserRelevantInfo(ctx, user.Id)
	result.OrgList = getOrgListByUserId(ctx, user.Id)
	CurrentUserInfo = &result
	return kitUtility.APIResult{Code: 1, Message: "同步成功", Data: result}
}

/** 快捷返回错误 */
func fail(message string) kitUtility.APIResult {
	return kitUtility.APIResult{Code: 0, Message: message}
}

/** 记录操作日志-调试 */
func LogDebug(ctx context.Context, msg string, logType int, title ...string) {
	Log(ctx, msg, 1, logType, title...)
}

/** 记录操作日志-信息 */
func LogInfo(ctx context.Context, msg string, logType int, title ...string) {
	Log(ctx, msg, 2, logType, title...)
}

/** 记录操作日志-警告 */
func LogWarn(ctx context.Context, msg string, logType int, title ...string) {
	Log(ctx, msg, 3, logType, title...)
}

/** 记录操作日志-错误 */
func LogError(ctx context.Context, msg string, logType int, title ...string) {
	Log(ctx, msg, 4, logType, title...)
}

/** 记录操作日志 */
func Log(ctx context.Context, msg string, logLevel int, logType int, title ...string) {
	if msg == "" {
		return
	}
	t := msg
	if len(title) > 0 && title[0] != "" {
		t = title[0]
	} else if len(msg) > 32 {
		t = msg[:32]
	}
	lv, lt := logLevel, logType
	if lv == 0 {
		lv = 1
	}
	if lt == 0 {
		lt = 1
	}
	ManSysLogService().AddSysLog(ctx, kitRepository.SysLogDto{LogTitle: t, LogLevel: lv, LogType: lt, LogDescription: msg})
}

/** 是否管理员 */
func isRoot(ctx context.Context, roleIds []string) bool {
	if len(roleIds) <= 0 {
		return false
	}
	list, err := kitRepository.SysRoleRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysRoleDto{IdIn: roleIds})
	if err != nil {
		Logger(fmt.Sprintf("[isRoot] 查角色失败: %v", err))
		return false
	}
	adminCodes := map[string]bool{"super_admin": true, "admin": true, "root": true}
	for _, r := range list {
		if adminCodes[r.RoleCode] {
			return true
		}
	}
	return false
}

/** 列表查询（workspace 非空时按工区隔离） */
func (s *GlobalService) GetList(ctx context.Context, tag string, page, pageSize int, keyword, workspace string) kitUtility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	return kitRepository.GetCategoryDataList(ctx, tag, page, pageSize, keyword, workspace)
}

/** 新增（workspace 记录所属工区） */
func (s *GlobalService) Add(ctx context.Context, tag string, data map[string]any, workspace string) kitUtility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if len(data) == 0 {
		return fail("数据不能为空")
	}
	return kitRepository.AddCategoryData(ctx, tag, data, workspace)
}

func (s *GlobalService) Import(ctx context.Context, tag, filePath, workspace string) kitUtility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if filePath == "" {
		return fail("导入文件不能为空")
	}
	return kitRepository.ImportCategoryData(ctx, tag, filePath, workspace)
}

/** 编辑（workspace 非空时仅允许修改本工区数据） */
func (s *GlobalService) Edit(ctx context.Context, tag, id string, data map[string]any, workspace string) kitUtility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if id == "" {
		return fail("ID 不能为空")
	}
	if len(data) == 0 {
		return fail("数据不能为空")
	}
	return kitRepository.EditCategoryData(ctx, tag, id, data, workspace)
}

/** 删除（支持单个 / 批量，workspace 非空时仅允许删除本工区数据） */
func (s *GlobalService) Remove(ctx context.Context, tag string, ids []string, workspace string) kitUtility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if len(ids) == 0 {
		return fail("ID 列表不能为空")
	}
	return kitRepository.RemoveCategoryData(ctx, tag, ids, workspace)
}

/** 获取列配置（给前端动态渲染表格） */
func (s *GlobalService) GetColumns(ctx context.Context, tag string) kitUtility.APIResult {
	cols, ok := kitRepository.CategoryColumnMap[tag]
	if !ok {
		return fail("未知的 category tag")
	}
	return kitUtility.APIResult{
		Code: 1, Message: "ok",
		Data: map[string]any{"columns": cols},
	}
}

// ==========================
// 通用 CRUD 泛型
// ==========================

/** 通用单条查询；T=实体 D=DTO Q=查询；post 可选结果后处理 */
func crudGetSingle[T any, D any, Q any](ctx context.Context, repo kitRepository.IBaseRepository[T, D], query Q, name string, post ...func([]*D)) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[Q, D](query)
	model, err := repo.GetSingle(ctx, dto)
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该" + name)
		}
		return fail("查询" + name + "失败：" + err.Error())
	}
	result := kitMapper.MapperSingle[*T, *D](model)
	for _, fn := range post {
		fn([]*D{result})
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: result}
}

/** 通用列表查询；sortField/sortType 为空则按仓储默认排序；post 可选结果后处理 */
func crudGetList[T any, D any, Q any](ctx context.Context, repo kitRepository.IBaseRepository[T, D], query Q, name, sortField, sortType string, post ...func([]*D)) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[Q, D](query)
	if sortField != "" {
		setSort(&dto, sortField, sortType)
	}
	list, err := repo.GetList(ctx, dto)
	if err != nil {
		return fail("获取" + name + "列表失败：" + err.Error())
	}
	result := kitMapper.MapperBatch[*T, *D](list)
	for _, fn := range post {
		fn(result)
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: result}
}

/** 通用计数 */
func crudGetCount[T any, D any, Q any](ctx context.Context, repo kitRepository.IBaseRepository[T, D], query Q, name string) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[Q, D](query)
	total, err := repo.GetCount(ctx, dto)
	if err != nil {
		return fail("统计" + name + "数量失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: total}
}

/** 通用分页查询；post 可选结果后处理 */
func crudGetPage[T any, D any, Q any](ctx context.Context, repo kitRepository.IBaseRepository[T, D], query Q, name string, post ...func([]*D)) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[Q, D](query)
	pageRes, err := repo.GetPage(ctx, dto)
	if err != nil {
		return fail("分页查询" + name + "失败：" + err.Error())
	}
	result := kitUtility.PageResult[D]{List: kitMapper.MapperBatch[*T, *D](pageRes.List), Total: pageRes.Total}
	for _, fn := range post {
		fn(result.List)
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: result}
}

/** 通用删除（软删除） */
func crudRemove[T any, D any](ctx context.Context, repo kitRepository.IBaseRepository[T, D], id, name string) kitUtility.APIResult {
	if id == "" {
		return fail(name + "ID不能为空")
	}
	if err := repo.Remove(ctx, id); err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该" + name)
		}
		return fail("删除" + name + "失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "删除成功"}
}

/** 通用批量删除（软删除） */
func crudBatchRemove[T any, D any](ctx context.Context, repo kitRepository.IBaseRepository[T, D], ids []string, name string) kitUtility.APIResult {
	if len(ids) == 0 {
		return fail(name + "ID列表不能为空")
	}
	if err := repo.BatchRemove(ctx, ids); err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到符合条件的" + name)
		}
		if err == kitRepository.ErrEmptyList {
			return fail("ID列表为空")
		}
		return fail("批量删除" + name + "失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "批量删除成功"}
}

/** 反射设置排序字段（DTO 未定义该字段则忽略） */
func setSort(dto any, field, typ string) {
	rv := reflect.ValueOf(dto).Elem()
	if f := rv.FieldByName("SortField"); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
		f.SetString(field)
	}
	if f := rv.FieldByName("SortType"); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
		f.SetString(typ)
	}
}

/* managerPublic.go 公开助手（供宿主应用委托调用） */

/* Fail 快捷失败返回 */
func Fail(message string) kitUtility.APIResult { return fail(message) }

/* CrudGetSingle 通用单条查询 */
func CrudGetSingle[T any, D any, Q any](ctx context.Context, repo kitRepository.IBaseRepository[T, D], query Q, name string, post ...func([]*D)) kitUtility.APIResult {
	return crudGetSingle(ctx, repo, query, name, post...)
}

/* CrudGetList 通用列表查询 */
func CrudGetList[T any, D any, Q any](ctx context.Context, repo kitRepository.IBaseRepository[T, D], query Q, name, sortField, sortType string, post ...func([]*D)) kitUtility.APIResult {
	return crudGetList(ctx, repo, query, name, sortField, sortType, post...)
}

/* CrudGetCount 通用计数 */
func CrudGetCount[T any, D any, Q any](ctx context.Context, repo kitRepository.IBaseRepository[T, D], query Q, name string) kitUtility.APIResult {
	return crudGetCount(ctx, repo, query, name)
}

/* CrudGetPage 通用分页查询 */
func CrudGetPage[T any, D any, Q any](ctx context.Context, repo kitRepository.IBaseRepository[T, D], query Q, name string, post ...func([]*D)) kitUtility.APIResult {
	return crudGetPage(ctx, repo, query, name, post...)
}

/* CrudRemove 通用删除 */
func CrudRemove[T any, D any](ctx context.Context, repo kitRepository.IBaseRepository[T, D], id, name string) kitUtility.APIResult {
	return crudRemove(ctx, repo, id, name)
}

/* CrudBatchRemove 通用批量删除 */
func CrudBatchRemove[T any, D any](ctx context.Context, repo kitRepository.IBaseRepository[T, D], ids []string, name string) kitUtility.APIResult {
	return crudBatchRemove(ctx, repo, ids, name)
}

/* GetSysDictValue 按字典键读取字典值（供宿主应用引导阶段使用，需显式传入 db） */
func GetSysDictValue(ctx context.Context, db DBer, key string) (string, error) {
	config, err := kitRepository.SysDictRepo(db).GetSingle(ctx, kitRepository.SysDictDto{Dickey: key})
	if err != nil {
		return "", err
	}
	return config.DicVal, nil
}

/* GetSysCategoryListByType 按分类类型获取分类实体列表 */
func GetSysCategoryListByType(ctx context.Context, categoryType int) ([]SysCategory, error) {
	list, err := kitRepository.SysCategoryRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysCategoryDto{CategoryType: categoryType})
	if err != nil {
		return nil, err
	}
	out := make([]SysCategory, 0, len(list))
	for _, c := range list {
		if c != nil {
			out = append(out, *c)
		}
	}
	return out, nil
}

/* GetSysUserDtoMapByIds 按用户ID批量查询用户 DTO，返回 id -> dto 映射 */
func GetSysUserDtoMapByIds(ctx context.Context, ids []string) (map[string]SysUserDto, error) {
	users, err := kitRepository.SysUserRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysUserDto{IdIn: ids})
	if err != nil {
		return nil, err
	}
	m := make(map[string]SysUserDto, len(users))
	for _, u := range users {
		m[u.Id] = kitMapper.MapperSingle[*kitRepository.SysUser, kitRepository.SysUserDto](u)
	}
	return m, nil
}

/* manager_Sys.go 系统管理器 */

/** 系统服务 */
type SysService struct{}

/** 创建系统服务实例 */
func ManSysService() *SysService {
	return &SysService{}
}

/** 登录 */
func (s *SysService) LoginAsync(ctx context.Context, query kitRepository.SysUserQuery) kitUtility.APIResult {
	if query.AccountNo == "" && query.Phone == "" && query.WkNo == "" {
		return fail("账号不能为空")
	}
	if query.AccountPwd == "" {
		return fail("密码不能为空")
	}

	dto := kitMapper.MapperSingle[kitRepository.SysUserQuery, kitRepository.SysUserDto](query)
	user, err := kitRepository.SysUserRepo(kitRepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("账号或密码错误")
		}
		return fail("登录失败：" + err.Error())
	}
	if !kitEncryption.BcryptVerify(query.AccountPwd, user.AccountPwd) {
		return fail("账号或密码错误")
	}
	if user.IsActive != 1 {
		return fail("账号已被禁用")
	}

	kitRepository.CleanSysUserPwd(user)
	result := kitMapper.MapperSingle[*kitRepository.SysUser, kitRepository.SysUserQuery](user)
	now := time.Now().Format("2006-01-02 15:04:05")
	result.LastLoginTime = now
	result.Roles, result.Orgs, result.RoleNames, result.OrgNames = getUserRelevantInfo(ctx, user.Id)
	result.OrgList = getOrgListByUserId(ctx, result.Id)
	CurrentUserInfo = &result

	LogInfo(ctx, fmt.Sprintf("⌈%s⌋登录成功-%s", result.AccountNo, result.LastLoginTime), 1, "登录日志")
	return kitUtility.APIResult{Code: 1, Message: "登录成功", Data: result}
}

/** 修改密码 */
func (s *SysService) UpPwd(ctx context.Context, userId, oldPwd, newPwd string) kitUtility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	if oldPwd == "" {
		return fail("原密码不能为空")
	}
	if newPwd == "" {
		return fail("新密码不能为空")
	}

	user, err := kitRepository.SysUserRepo(kitRepository.DBManager).GetSingle(ctx, kitRepository.SysUserDto{Id: userId})
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("用户不存在")
		}
		return fail("查询用户失败：" + err.Error())
	}
	if !kitEncryption.BcryptVerify(oldPwd, user.AccountPwd) {
		return fail("原密码错误")
	}
	hash, err := kitEncryption.BcryptHash(newPwd)
	if err != nil {
		return fail("密码加密失败：" + err.Error())
	}
	user.AccountPwd = hash
	if err := kitRepository.SysUserRepo(kitRepository.DBManager).Edit(ctx, user); err != nil {
		return fail("修改密码失败：" + err.Error())
	}

	LogInfo(ctx, fmt.Sprintf("⌈%s⌋修改密码成功", user.AccountNo), 2, "操作日志")
	return kitUtility.APIResult{Code: 1, Message: "密码修改成功"}
}

/** 修改头像 */
func (s *SysService) UpAvatar(ctx context.Context, userId string, fileData []byte, ext string) kitUtility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	if len(fileData) <= 0 {
		return fail("文件内容不能为空")
	}

	dir := filepath.Join(CachePath, "Avatar")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fail("创建目录失败：" + err.Error())
	}
	if ext != "" && ext[0] != '.' {
		ext = "." + ext
	}
	filename := userId + ext
	path := filepath.Join(dir, filename)

	if err := os.WriteFile(path, fileData, 0644); err != nil {
		return fail("保存头像失败：" + err.Error())
	}

	user, err := kitRepository.SysUserRepo(kitRepository.DBManager).GetSingle(ctx, kitRepository.SysUserDto{Id: userId})
	if err != nil {
		return fail("查询用户失败：" + err.Error())
	}
	user.Avatar = "/Avatar/" + filename
	if err := kitRepository.SysUserRepo(kitRepository.DBManager).Edit(ctx, user); err != nil {
		return fail("更新头像失败：" + err.Error())
	}

	LogInfo(ctx, fmt.Sprintf("⌈%s⌋修改头像成功", user.AccountNo), 2, "操作日志")
	return kitUtility.APIResult{Code: 1, Message: "头像修改成功", Data: user.Avatar}
}

/** 获取头像 */
func (s *SysService) GetAvatar(ctx context.Context, filename string) kitUtility.APIResult {
	if filename == "" || strings.Contains(filename, "..") {
		return fail("非法文件名")
	}
	data, err := os.ReadFile(filepath.Join(CachePath, "Avatar", filename))
	if err != nil {
		return fail("读取头像失败：" + err.Error())
	}
	ext := strings.ToLower(filepath.Ext(filename))
	mime := map[string]string{".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".gif": "image/gif", ".webp": "image/webp"}[ext]
	if mime == "" {
		mime = "application/octet-stream"
	}
	return kitUtility.APIResult{Code: 1, Data: fmt.Sprintf("data:%s;base64,%s", mime, base64.StdEncoding.EncodeToString(data))}
}

/** 获取用户关联的组织列表 */
func (s *SysService) GetUserOrgList(ctx context.Context, userId string) kitUtility.APIResult {
	result := getOrgListByUserId(ctx, userId)
	if len(result) == 0 {
		return fail("暂无数据")
	}
	return kitUtility.APIResult{Code: 1, Message: "用户组织获取成功", Data: result}
}

/** 获取用户关联的组织列表 */
func getOrgListByUserId(ctx context.Context, userId string) []kitRepository.SysOrgDto {
	list, err := kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil || len(list) == 0 {
		return nil
	}
	dtoList := kitMapper.MapperBatch[*kitRepository.SysUserOrgRole, *kitRepository.SysUserOrgRoleDto](list)
	kitRepository.SysUserOrgRoleEnrichInfo(ctx, dtoList)

	orgMap := make(map[string]kitRepository.SysOrgDto)
	for _, v := range dtoList {
		if v.OrgInfo.Id != "" {
			orgMap[v.OrgInfo.Id] = v.OrgInfo
		}
	}
	orgList := make([]kitRepository.SysOrgDto, 0, len(orgMap))
	for _, org := range orgMap {
		orgList = append(orgList, org)
	}
	return orgList
}

/** 获取用户关联的角色、组织列表 */
func getUserRelevantInfo(ctx context.Context, userId string) (roles, orgs, roleNames, orgNames []string) {
	list, err := kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil || len(list) == 0 {
		return
	}
	dtoList := kitMapper.MapperBatch[*kitRepository.SysUserOrgRole, *kitRepository.SysUserOrgRoleDto](list)
	kitRepository.SysUserOrgRoleEnrichInfo(ctx, dtoList)

	rm, om, rnm, onm := make(map[string]struct{}), make(map[string]struct{}), make(map[string]struct{}), make(map[string]struct{})
	for _, v := range dtoList {
		if v.RoleId != "" {
			rm[v.RoleId] = struct{}{}
		}
		if v.OrgId != "" {
			om[v.OrgId] = struct{}{}
		}
		if v.RoleInfo.RoleName != "" {
			rnm[v.RoleInfo.RoleName] = struct{}{}
		}
		if v.OrgInfo.OrgName != "" {
			onm[v.OrgInfo.OrgName] = struct{}{}
		}
	}
	toSlice := func(m map[string]struct{}) []string {
		s := make([]string, 0, len(m))
		for k := range m {
			s = append(s, k)
		}
		return s
	}
	roles = toSlice(rm)
	orgs = toSlice(om)
	roleNames = toSlice(rnm)
	orgNames = toSlice(onm)
	return
}

/** 根据角色ID列表获取菜单 */
func getMenuIdsByRoleIds(ctx context.Context, roleIds []string) []string {
	if len(roleIds) == 0 {
		return []string{}
	}
	perms, err := kitRepository.SysRolePermisRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysRolePermisDto{RoleIdIn: roleIds})
	if err != nil {
		Logger(fmt.Sprintf("[getMenuIdsByRoleIds] 查权限失败: %v", err))
		return []string{}
	}
	cats, _ := kitRepository.SysCategoryRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysCategoryDto{CategoryTypeIn: []int{2, 3}})

	seen := make(map[string]bool, len(perms)+len(cats))
	result := make([]string, 0, len(perms)+len(cats))
	appendId := func(id string) {
		if id != "" && !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}
	for _, p := range perms {
		appendId(p.MenuId)
	}
	for _, c := range cats {
		appendId(c.Id)
	}
	return result
}

/* manager_SysAction.go 系统管理器-操作/权限位 */

/** 操作/权限位服务 */
type SysActionService struct{}

/** 创建服务实例 */
func ManSysActionService() *SysActionService {
	return &SysActionService{}
}

/** 获取单条 */
func (s *SysActionService) GetSysActionSingle(ctx context.Context, query kitRepository.SysActionQuery) kitUtility.APIResult {
	return crudGetSingle(ctx, kitRepository.SysActionRepo(kitRepository.DBManager), query, "操作")
}

/** 获取全量列表 */
func (s *SysActionService) GetSysActionList(ctx context.Context, query kitRepository.SysActionQuery) kitUtility.APIResult {
	return crudGetList(ctx, kitRepository.SysActionRepo(kitRepository.DBManager), query, "操作", "sortorder", "asc")
}

/** 获取数量 */
func (s *SysActionService) GetSysActionCount(ctx context.Context, query kitRepository.SysActionQuery) kitUtility.APIResult {
	return crudGetCount(ctx, kitRepository.SysActionRepo(kitRepository.DBManager), query, "操作")
}

/** 分页查询 */
func (s *SysActionService) GetSysActionPage(ctx context.Context, query kitRepository.SysActionQuery) kitUtility.APIResult {
	return crudGetPage(ctx, kitRepository.SysActionRepo(kitRepository.DBManager), query, "操作")
}

/** 按资源类型+分组聚合返回 */
func (s *SysActionService) GetSysActionGrouped(ctx context.Context, query kitRepository.SysActionQuery) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[kitRepository.SysActionQuery, kitRepository.SysActionDto](query)
	dto.SortField = `grouptype,sortorder`
	dto.SortType = `asc`
	list, err := kitRepository.SysActionRepo(kitRepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail("获取操作列表失败：" + err.Error())
	}
	all := kitMapper.MapperBatch[*kitRepository.SysAction, kitRepository.SysActionDto](list)
	type groupItem struct {
		ResourceType int                          `json:"resourceType"`
		GroupType    int                          `json:"groupType"`
		Items        []kitRepository.SysActionDto `json:"items"`
	}
	groupMap := make(map[string]*groupItem)
	var groups []*groupItem
	for _, a := range all {
		key := fmt.Sprintf("%d_%d", a.ResourceType, a.GroupType)
		g, ok := groupMap[key]
		if !ok {
			g = &groupItem{ResourceType: a.ResourceType, GroupType: a.GroupType}
			groupMap[key] = g
			groups = append(groups, g)
		}
		g.Items = append(g.Items, a)
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: groups}
}

/** 新增 */
func (s *SysActionService) AddSysAction(ctx context.Context, dto kitRepository.SysActionDto) kitUtility.APIResult {
	if dto.ActCode == "" {
		return fail("操作编码不能为空")
	}
	if dto.ActName == "" {
		return fail("操作名称不能为空")
	}

	repo := kitRepository.SysActionRepo(kitRepository.DBManager)

	/** 检查同资源类型及同分组下编码是否重复 */
	if list, err := repo.GetList(ctx, kitRepository.SysActionDto{ActCode: dto.ActCode, ResourceType: dto.ResourceType, GroupType: dto.GroupType}); err == nil && len(list) > 0 {
		return fail("同资源类型及同分组下，操作编码已存在，不能重复添加")
	}

	/** 自动计算 bitFlag 和 sortOrder */
	dto.BitFlag, dto.SortOrder = 1, 1
	if list, err := repo.GetList(ctx, kitRepository.SysActionDto{GroupType: dto.GroupType, ResourceType: dto.ResourceType}); err == nil {
		for _, item := range list {
			dto.BitFlag = max(dto.BitFlag, item.BitFlag*2)
			dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
		}
	}

	act := kitMapper.MapperSingle[kitRepository.SysActionDto, *kitRepository.SysAction](dto)
	if err := repo.Add(ctx, act); err != nil {
		return fail("新增操作失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.SysAction, kitRepository.SysActionDto](act)}
}

/** 编辑 */
func (s *SysActionService) EditSysAction(ctx context.Context, dto kitRepository.SysActionDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("操作ID不能为空")
	}
	if dto.ActCode == "" {
		return fail("操作编码不能为空")
	}
	if dto.ActName == "" {
		return fail("操作名称不能为空")
	}

	repo := kitRepository.SysActionRepo(kitRepository.DBManager)

	/** 查询旧记录 */
	oldAct, err := repo.GetSingle(ctx, kitRepository.SysActionDto{Id: dto.Id})
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该操作")
		}
		return fail("查询操作失败：" + err.Error())
	}

	/** 补全零值字段 */
	if dto.ResourceType == 0 {
		dto.ResourceType = oldAct.ResourceType
	}
	if dto.GroupType == 0 {
		dto.GroupType = oldAct.GroupType
	}
	if dto.BitFlag == 0 {
		dto.BitFlag = oldAct.BitFlag
	}
	if dto.SortOrder == 0 {
		dto.SortOrder = oldAct.SortOrder
	}

	/** 检查编码重复 */
	if dto.ActCode != oldAct.ActCode || dto.ResourceType != oldAct.ResourceType || dto.GroupType != oldAct.GroupType {
		if list, err := repo.GetList(ctx, kitRepository.SysActionDto{ActCode: dto.ActCode, ResourceType: dto.ResourceType, GroupType: dto.GroupType}); err == nil && len(list) > 0 {
			return fail("同资源类型及同分组下，操作编码已存在，不能重复")
		}
	}

	act := kitMapper.MapperSingle[kitRepository.SysActionDto, *kitRepository.SysAction](dto)
	if err := repo.Edit(ctx, act); err != nil {
		return fail("编辑操作失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.SysAction, kitRepository.SysActionDto](act)}
}

/** 删除（软删除）*/
func (s *SysActionService) RemoveSysAction(ctx context.Context, id string) kitUtility.APIResult {
	return crudRemove(ctx, kitRepository.SysActionRepo(kitRepository.DBManager), id, "操作")
}

/** 批量删除（软删除）*/
func (s *SysActionService) BatchRemoveSysAction(ctx context.Context, ids []string) kitUtility.APIResult {
	return crudBatchRemove(ctx, kitRepository.SysActionRepo(kitRepository.DBManager), ids, "操作")
}

/* manager_SysCategory.go 系统管理器-分类 */

/** 分类服务 */
type SysCategoryService struct{}

/** 创建分类服务实例 */
func ManSysCategoryService() *SysCategoryService {
	return &SysCategoryService{}
}

/** 获取单条分类 */
func (s *SysCategoryService) GetSysCategorySingle(ctx context.Context, query kitRepository.SysCategoryQuery) kitUtility.APIResult {
	return crudGetSingle(ctx, kitRepository.SysCategoryRepo(kitRepository.DBManager), query, "分类")
}

/** 获取分类全量列表 */
func (s *SysCategoryService) GetSysCategoryList(ctx context.Context, query kitRepository.SysCategoryQuery) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[kitRepository.SysCategoryQuery, kitRepository.SysCategoryDto](query)
	dto.SortField = `categorytype,sortorder`
	dto.SortType = `asc`
	if len(query.Roles) > 0 && !isRoot(ctx, query.Roles) {
		dto.IdIn = getMenuIdsByRoleIds(ctx, query.Roles)
	}
	list, err := kitRepository.SysCategoryRepo(kitRepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail("获取分类列表失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: kitMapper.MapperBatch[*kitRepository.SysCategory, kitRepository.SysCategoryDto](list)}
}

/** 获取符合条件分类总数量 */
func (s *SysCategoryService) GetSysCategoryCount(ctx context.Context, query kitRepository.SysCategoryQuery) kitUtility.APIResult {
	return crudGetCount(ctx, kitRepository.SysCategoryRepo(kitRepository.DBManager), query, "分类")
}

/** 分页查询分类列表 */
func (s *SysCategoryService) GetSysCategoryPage(ctx context.Context, query kitRepository.SysCategoryQuery) kitUtility.APIResult {
	return crudGetPage(ctx, kitRepository.SysCategoryRepo(kitRepository.DBManager), query, "分类")
}

/** 新增分类 */
func (s *SysCategoryService) AddSysCategory(ctx context.Context, dto kitRepository.SysCategoryDto) kitUtility.APIResult {
	if dto.Title == "" {
		return fail("分类名称不能为空")
	}
	if dto.Icon == "" {
		return fail("分类图标不能为空")
	}
	if dto.Tag == "" {
		return fail("分类标识Tag不能为空")
	}
	if dto.SortOrder < 0 {
		return fail("排序号不能小于0")
	}

	repo := kitRepository.SysCategoryRepo(kitRepository.DBManager)

	/** 校验父级 */
	if dto.ParentId != "" {
		if _, err := repo.GetSingle(ctx, kitRepository.SysCategoryDto{Id: dto.ParentId}); err != nil {
			if err == kitRepository.ErrRecordNotFound {
				return fail("父级分类不存在")
			}
			return fail("查询父级分类失败：" + err.Error())
		}
	}

	/** 校验标识唯一性 */
	tagQuery := kitRepository.SysCategoryDto{Tag: dto.Tag}
	if dto.CategoryType > 0 {
		tagQuery.CategoryType = dto.CategoryType
	}
	if list, err := repo.GetList(ctx, tagQuery); err != nil {
		return fail("校验标识失败：" + err.Error())
	} else if len(list) > 0 {
		return fail("标识Tag已存在，请更换后重试")
	}

	cate := kitMapper.MapperSingle[kitRepository.SysCategoryDto, *kitRepository.SysCategory](dto)
	if err := repo.Add(ctx, cate); err != nil {
		return fail("新增分类失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.SysCategory, kitRepository.SysCategoryDto](cate)}
}

/** 编辑分类 */
func (s *SysCategoryService) EditSysCategory(ctx context.Context, dto kitRepository.SysCategoryDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("分类ID不能为空")
	}
	if dto.Title == "" {
		return fail("分类名称不能为空")
	}
	if dto.Icon == "" {
		return fail("分类图标不能为空")
	}
	if dto.Tag == "" {
		return fail("分类标识Tag不能为空")
	}
	if dto.SortOrder < 0 {
		return fail("排序号不能小于0")
	}

	repo := kitRepository.SysCategoryRepo(kitRepository.DBManager)

	/** 查询旧记录 */
	oldCate, err := repo.GetSingle(ctx, kitRepository.SysCategoryDto{Id: dto.Id})
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该分类")
		}
		return fail("查询分类失败：" + err.Error())
	}

	/** 校验循环引用 */
	if dto.ParentId != "" {
		if dto.ParentId == dto.Id {
			return fail("父级分类不能选择自己")
		}
		current := dto.ParentId
		for current != "" {
			parent, err := repo.GetSingle(ctx, kitRepository.SysCategoryDto{Id: current})
			if err != nil || parent == nil {
				break
			}
			if parent.ParentId == dto.Id {
				return fail("不能将父级设置为自己的子分类，避免循环引用")
			}
			current = parent.ParentId
		}
	}

	/** 校验标识唯一性 */
	if dto.Tag != oldCate.Tag || dto.CategoryType != oldCate.CategoryType {
		tagQuery := kitRepository.SysCategoryDto{Tag: dto.Tag}
		if dto.CategoryType > 0 {
			tagQuery.CategoryType = dto.CategoryType
		}
		if list, err := repo.GetList(ctx, tagQuery); err != nil {
			return fail("校验标识失败：" + err.Error())
		} else {
			for _, e := range list {
				if e.Id != dto.Id {
					return fail("标识Tag已存在，请更换后重试")
				}
			}
		}
	}

	cate := kitMapper.MapperSingle[kitRepository.SysCategoryDto, *kitRepository.SysCategory](dto)
	if err := repo.Edit(ctx, cate); err != nil {
		return fail("编辑分类失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.SysCategory, kitRepository.SysCategoryDto](cate)}
}

/** 删除分类（软删除）*/
func (s *SysCategoryService) RemoveSysCategory(ctx context.Context, id string) kitUtility.APIResult {
	if id == "" {
		return fail("分类ID不能为空")
	}
	repo := kitRepository.SysCategoryRepo(kitRepository.DBManager)
	if list, err := repo.GetList(ctx, kitRepository.SysCategoryDto{ParentId: id}); err != nil {
		return fail("检查子分类失败：" + err.Error())
	} else if len(list) > 0 {
		return fail("该分类下存在子分类，无法删除")
	}
	if err := repo.Remove(ctx, id); err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该分类")
		}
		return fail("删除分类失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "删除成功"}
}

/** 批量删除分类（软删除）*/
func (s *SysCategoryService) BatchRemoveSysCategory(ctx context.Context, ids []string) kitUtility.APIResult {
	if len(ids) <= 0 {
		return fail("分类ID列表不能为空")
	}
	repo := kitRepository.SysCategoryRepo(kitRepository.DBManager)
	for _, id := range ids {
		if list, err := repo.GetList(ctx, kitRepository.SysCategoryDto{ParentId: id}); err != nil {
			return fail("检查子分类失败：" + err.Error())
		} else if len(list) > 0 {
			return fail("分类 " + id + " 下存在子分类，无法删除")
		}
	}
	if err := repo.BatchRemove(ctx, ids); err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到符合条件的分类")
		}
		if err == kitRepository.ErrEmptyList {
			return fail("ID列表为空")
		}
		return fail("批量删除分类失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "批量删除成功"}
}

/* manager_SysDict.go 系统管理器-数据字典 */

/** 字典服务 */
type SysDictService struct{}

/** 创建服务实例 */
func ManSysDictService() *SysDictService {
	return &SysDictService{}
}

/** 获取单条 */
func (s *SysDictService) GetSysDictSingle(ctx context.Context, query kitRepository.SysDictQuery) kitUtility.APIResult {
	return crudGetSingle(ctx, kitRepository.SysDictRepo(kitRepository.DBManager), query, "字典")
}

/** 获取全量列表 */
func (s *SysDictService) GetSysDictList(ctx context.Context, query kitRepository.SysDictQuery) kitUtility.APIResult {
	return crudGetList(ctx, kitRepository.SysDictRepo(kitRepository.DBManager), query, "字典", "sortorder", "asc")
}

/** 获取数量 */
func (s *SysDictService) GetSysDictCount(ctx context.Context, query kitRepository.SysDictQuery) kitUtility.APIResult {
	return crudGetCount(ctx, kitRepository.SysDictRepo(kitRepository.DBManager), query, "字典")
}

/** 分页查询 */
func (s *SysDictService) GetSysDictPage(ctx context.Context, query kitRepository.SysDictQuery) kitUtility.APIResult {
	return crudGetPage(ctx, kitRepository.SysDictRepo(kitRepository.DBManager), query, "字典")
}

/** 新增 */
func (s *SysDictService) AddSysDict(ctx context.Context, dto kitRepository.SysDictDto) kitUtility.APIResult {
	if dto.Dickey == "" {
		return fail("字典键Dickey不能为空")
	}
	if dto.DicVal == "" {
		return fail("字典值DicVal不能为空")
	}

	repo := kitRepository.SysDictRepo(kitRepository.DBManager)

	/** 检查同类型下键是否重复 */
	if list, err := repo.GetList(ctx, kitRepository.SysDictDto{Dickey: dto.Dickey, DicType: dto.DicType}); err == nil && len(list) > 0 {
		return fail("同类型下字典键已存在，不能重复添加")
	}

	/** 自动计算排序号 */
	dto.SortOrder = 1
	if list, err := repo.GetList(ctx, kitRepository.SysDictDto{DicType: dto.DicType}); err == nil {
		for _, item := range list {
			dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
		}
	}

	dict := kitMapper.MapperSingle[kitRepository.SysDictDto, *kitRepository.SysDict](dto)
	if err := repo.Add(ctx, dict); err != nil {
		return fail("新增字典失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.SysDict, kitRepository.SysDictDto](dict)}
}

/** 编辑 */
func (s *SysDictService) EditSysDict(ctx context.Context, dto kitRepository.SysDictDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("字典ID不能为空")
	}
	if dto.Dickey == "" {
		return fail("字典键Dickey不能为空")
	}
	if dto.DicVal == "" {
		return fail("字典值DicVal不能为空")
	}

	repo := kitRepository.SysDictRepo(kitRepository.DBManager)

	/** 查询旧记录 */
	oldDict, err := repo.GetSingle(ctx, kitRepository.SysDictDto{Id: dto.Id})
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该字典")
		}
		return fail("查询字典失败：" + err.Error())
	}

	/** 补全零值字段 */
	if dto.DicType == 0 {
		dto.DicType = oldDict.DicType
	}
	if dto.SortOrder == 0 {
		dto.SortOrder = oldDict.SortOrder
	}

	/** 检查键重复 */
	if dto.Dickey != oldDict.Dickey || dto.DicType != oldDict.DicType {
		if list, err := repo.GetList(ctx, kitRepository.SysDictDto{Dickey: dto.Dickey, DicType: dto.DicType}); err == nil && len(list) > 0 {
			return fail("同类型下字典键已存在，不能重复")
		}
	}

	dict := kitMapper.MapperSingle[kitRepository.SysDictDto, *kitRepository.SysDict](dto)
	if err := repo.Edit(ctx, dict); err != nil {
		return fail("编辑字典失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.SysDict, kitRepository.SysDictDto](dict)}
}

/** 删除（软删除）*/
func (s *SysDictService) RemoveSysDict(ctx context.Context, id string) kitUtility.APIResult {
	return crudRemove(ctx, kitRepository.SysDictRepo(kitRepository.DBManager), id, "字典")
}

/** 批量删除（软删除）*/
func (s *SysDictService) BatchRemoveSysDict(ctx context.Context, ids []string) kitUtility.APIResult {
	return crudBatchRemove(ctx, kitRepository.SysDictRepo(kitRepository.DBManager), ids, "字典")
}

/* manager_SysLog.go 系统管理器-操作日志 */

/** 日志服务 */
type SysLogService struct{}

/** 创建日志服务实例 */
func ManSysLogService() *SysLogService {
	return &SysLogService{}
}

/** 获取单条 */
func (s *SysLogService) GetSysLogSingle(ctx context.Context, query kitRepository.SysLogQuery) kitUtility.APIResult {
	return crudGetSingle(ctx, kitRepository.SysLogRepo(kitRepository.DBManager), query, "日志",
		func(items []*kitRepository.SysLogDto) { kitRepository.SysLogEnrichInfo(ctx, items) })
}

/** 获取全量列表 */
func (s *SysLogService) GetSysLogList(ctx context.Context, query kitRepository.SysLogQuery) kitUtility.APIResult {
	return crudGetList(ctx, kitRepository.SysLogRepo(kitRepository.DBManager), query, "日志", "", "",
		func(items []*kitRepository.SysLogDto) { kitRepository.SysLogEnrichInfo(ctx, items) })
}

/** 获取数量 */
func (s *SysLogService) GetSysLogCount(ctx context.Context, query kitRepository.SysLogQuery) kitUtility.APIResult {
	return crudGetCount(ctx, kitRepository.SysLogRepo(kitRepository.DBManager), query, "日志")
}

/** 分页查询 */
func (s *SysLogService) GetSysLogPage(ctx context.Context, query kitRepository.SysLogQuery) kitUtility.APIResult {
	return crudGetPage(ctx, kitRepository.SysLogRepo(kitRepository.DBManager), query, "日志",
		func(items []*kitRepository.SysLogDto) { kitRepository.SysLogEnrichInfo(ctx, items) })
}

/** 新增 */
func (s *SysLogService) AddSysLog(ctx context.Context, dto kitRepository.SysLogDto) kitUtility.APIResult {
	if dto.LogTitle == "" {
		return fail("日志标题不能为空")
	}
	dto.Operator = CurrentUserInfo.Id
	log := kitMapper.MapperSingle[kitRepository.SysLogDto, *kitRepository.SysLog](dto)
	if err := kitRepository.SysLogRepo(kitRepository.DBManager).Add(ctx, log); err != nil {
		return fail("新增日志失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.SysLog, kitRepository.SysLogDto](log)}
}

/** 编辑 */
func (s *SysLogService) EditSysLog(ctx context.Context, dto kitRepository.SysLogDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("日志ID不能为空")
	}
	if _, err := kitRepository.SysLogRepo(kitRepository.DBManager).GetSingle(ctx, kitRepository.SysLogDto{Id: dto.Id}); err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该日志")
		}
		return fail("查询日志失败：" + err.Error())
	}
	updateLog := kitMapper.MapperSingle[kitRepository.SysLogDto, *kitRepository.SysLog](dto)
	if err := kitRepository.SysLogRepo(kitRepository.DBManager).Edit(ctx, updateLog); err != nil {
		return fail("编辑日志失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.SysLog, kitRepository.SysLogDto](updateLog)}
}

/** 删除（软删除）*/
func (s *SysLogService) RemoveSysLog(ctx context.Context, id string) kitUtility.APIResult {
	return crudRemove(ctx, kitRepository.SysLogRepo(kitRepository.DBManager), id, "日志")
}

/** 批量删除（软删除）*/
func (s *SysLogService) BatchRemoveSysLog(ctx context.Context, ids []string) kitUtility.APIResult {
	return crudBatchRemove(ctx, kitRepository.SysLogRepo(kitRepository.DBManager), ids, "日志")
}

/* manager_SysOrg.go 系统管理器-组织 */

/** 组织服务 */
type SysOrgService struct{}

/** 创建组织服务实例 */
func ManSysOrgService() *SysOrgService {
	return &SysOrgService{}
}

/** 获取单条 */
func (s *SysOrgService) GetSysOrgSingle(ctx context.Context, query kitRepository.SysOrgQuery) kitUtility.APIResult {
	return crudGetSingle(ctx, kitRepository.SysOrgRepo(kitRepository.DBManager), query, "组织")
}

/** 获取全量列表 */
func (s *SysOrgService) GetSysOrgList(ctx context.Context, query kitRepository.SysOrgQuery) kitUtility.APIResult {
	return crudGetList(ctx, kitRepository.SysOrgRepo(kitRepository.DBManager), query, "组织", "sortorder", "asc")
}

/** 获取数量 */
func (s *SysOrgService) GetSysOrgCount(ctx context.Context, query kitRepository.SysOrgQuery) kitUtility.APIResult {
	return crudGetCount(ctx, kitRepository.SysOrgRepo(kitRepository.DBManager), query, "组织")
}

/** 分页查询 */
func (s *SysOrgService) GetSysOrgPage(ctx context.Context, query kitRepository.SysOrgQuery) kitUtility.APIResult {
	return crudGetPage(ctx, kitRepository.SysOrgRepo(kitRepository.DBManager), query, "组织")
}

/** 新增 */
func (s *SysOrgService) AddSysOrg(ctx context.Context, dto kitRepository.SysOrgDto) kitUtility.APIResult {
	if dto.OrgCode == "" {
		return fail("组织编码不能为空")
	}
	if dto.OrgName == "" {
		return fail("组织名称不能为空")
	}
	if dto.SortOrder < 0 {
		return fail("排序号不能小于0")
	}

	repo := kitRepository.SysOrgRepo(kitRepository.DBManager)

	if list, err := repo.GetList(ctx, kitRepository.SysOrgDto{OrgCode: dto.OrgCode}); err == nil && len(list) > 0 {
		return fail("组织编码已存在，不能重复添加")
	}

	if dto.ParentId != "" {
		if _, err := repo.GetSingle(ctx, kitRepository.SysOrgDto{Id: dto.ParentId}); err != nil {
			if err == kitRepository.ErrRecordNotFound {
				return fail("父级组织不存在")
			}
			return fail("查询父级组织失败：" + err.Error())
		}
	}

	if dto.SortOrder == 0 {
		if list, err := repo.GetList(ctx, kitRepository.SysOrgDto{ParentId: dto.ParentId}); err == nil && len(list) > 0 {
			maxSort := 0
			for _, item := range list {
				if item.SortOrder > maxSort {
					maxSort = item.SortOrder
				}
			}
			dto.SortOrder = maxSort + 1
		}
	}

	org := kitMapper.MapperSingle[kitRepository.SysOrgDto, *kitRepository.SysOrg](dto)
	if err := repo.Add(ctx, org); err != nil {
		return fail("新增组织失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.SysOrg, kitRepository.SysOrgDto](org)}
}

/** 编辑 */
func (s *SysOrgService) EditSysOrg(ctx context.Context, dto kitRepository.SysOrgDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("组织ID不能为空")
	}
	if dto.OrgCode == "" {
		return fail("组织编码不能为空")
	}
	if dto.OrgName == "" {
		return fail("组织名称不能为空")
	}
	if dto.SortOrder < 0 {
		return fail("排序号不能小于0")
	}

	repo := kitRepository.SysOrgRepo(kitRepository.DBManager)

	oldOrg, err := repo.GetSingle(ctx, kitRepository.SysOrgDto{Id: dto.Id})
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该组织")
		}
		return fail("查询组织失败：" + err.Error())
	}

	if dto.ParentId != "" && dto.ParentId == dto.Id {
		return fail("父级组织不能选择自己")
	}

	if dto.ParentId != "" {
		current, err := repo.GetSingle(ctx, kitRepository.SysOrgDto{Id: dto.ParentId})
		if err != nil {
			if err == kitRepository.ErrRecordNotFound {
				return fail("父级组织不存在")
			}
			return fail("查询父级组织失败：" + err.Error())
		}
		visited := make(map[string]struct{})
		for current != nil && current.ParentId != "" {
			if current.ParentId == dto.Id {
				return fail("不能将父级设置为自己的子组织，避免循环引用")
			}
			if _, ok := visited[current.Id]; ok {
				break
			}
			visited[current.Id] = struct{}{}
			if next, err := repo.GetSingle(ctx, kitRepository.SysOrgDto{Id: current.ParentId}); err == nil {
				current = next
			} else {
				break
			}
		}
	}

	if dto.OrgCode != oldOrg.OrgCode {
		if existing, err := repo.GetList(ctx, kitRepository.SysOrgDto{OrgCode: dto.OrgCode}); err == nil && len(existing) > 0 {
			return fail("组织编码已存在，不能重复")
		}
	}

	updateOrg := kitMapper.MapperSingle[kitRepository.SysOrgDto, *kitRepository.SysOrg](dto)
	if err := repo.Edit(ctx, updateOrg); err != nil {
		return fail("编辑组织失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.SysOrg, kitRepository.SysOrgDto](updateOrg)}
}

/** 删除（软删除）*/
func (s *SysOrgService) RemoveSysOrg(ctx context.Context, id string) kitUtility.APIResult {
	if id == "" {
		return fail("组织ID不能为空")
	}
	repo := kitRepository.SysOrgRepo(kitRepository.DBManager)

	if children, err := repo.GetList(ctx, kitRepository.SysOrgDto{ParentId: id}); err != nil {
		return fail("检查子组织失败：" + err.Error())
	} else if len(children) > 0 {
		return fail("该组织下存在子组织，无法删除")
	}

	if err := repo.Remove(ctx, id); err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该组织")
		}
		return fail("删除组织失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "删除成功"}
}

/** 批量删除（软删除）*/
func (s *SysOrgService) BatchRemoveSysOrg(ctx context.Context, ids []string) kitUtility.APIResult {
	if len(ids) <= 0 {
		return fail("组织ID列表不能为空")
	}
	repo := kitRepository.SysOrgRepo(kitRepository.DBManager)
	for _, id := range ids {
		if children, err := repo.GetList(ctx, kitRepository.SysOrgDto{ParentId: id}); err != nil {
			return fail("检查子组织失败：" + err.Error())
		} else if len(children) > 0 {
			return fail("组织 " + id + " 下存在子组织，无法删除")
		}
	}
	if err := repo.BatchRemove(ctx, ids); err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到符合条件的组织")
		}
		if err == kitRepository.ErrEmptyList {
			return fail("ID列表为空")
		}
		return fail("批量删除组织失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "批量删除成功"}
}

/** 构建组织树 */
func GetDescendantOrgIds(ctx context.Context, rootOrgId string) ([]string, error) {
	var result []string
	queue := []string{rootOrgId}

	repo := kitRepository.SysOrgRepo(kitRepository.DBManager)
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		result = append(result, current)

		list, err := repo.GetList(ctx, kitRepository.SysOrgDto{ParentId: current})
		if err != nil {
			return nil, err
		}
		for _, org := range list {
			queue = append(queue, org.Id)
		}
	}
	return result, nil
}

/* manager_SysRole.go 系统管理器-角色 */

/** 角色服务 */
type SysRoleService struct{}

/** 创建角色服务实例 */
func ManSysRoleService() *SysRoleService {
	return &SysRoleService{}
}

/** 获取单条 */
func (s *SysRoleService) GetSysRoleSingle(ctx context.Context, query kitRepository.SysRoleQuery) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[kitRepository.SysRoleQuery, kitRepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	role, err := kitRepository.SysRoleRepo(kitRepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该角色")
		}
		return fail("查询角色失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: kitMapper.MapperSingle[*kitRepository.SysRole, kitRepository.SysRoleDto](role)}
}

/** 获取全量列表 */
func (s *SysRoleService) GetSysRoleList(ctx context.Context, query kitRepository.SysRoleQuery) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[kitRepository.SysRoleQuery, kitRepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	dto.SortField = `sortorder`
	dto.SortType = `asc`
	list, err := kitRepository.SysRoleRepo(kitRepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail("获取角色列表失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: kitMapper.MapperBatch[*kitRepository.SysRole, kitRepository.SysRoleDto](list)}
}

/** 获取数量 */
func (s *SysRoleService) GetSysRoleCount(ctx context.Context, query kitRepository.SysRoleQuery) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[kitRepository.SysRoleQuery, kitRepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	total, err := kitRepository.SysRoleRepo(kitRepository.DBManager).GetCount(ctx, dto)
	if err != nil {
		return fail("统计角色数量失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: total}
}

/** 分页查询 */
func (s *SysRoleService) GetSysRolePage(ctx context.Context, query kitRepository.SysRoleQuery) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[kitRepository.SysRoleQuery, kitRepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	pageRes, err := kitRepository.SysRoleRepo(kitRepository.DBManager).GetPage(ctx, dto)
	if err != nil {
		return fail("分页查询角色失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: kitUtility.PageResult[kitRepository.SysRoleDto]{List: kitMapper.MapperBatch[*kitRepository.SysRole, *kitRepository.SysRoleDto](pageRes.List), Total: pageRes.Total}}
}

/** 新增 */
func (s *SysRoleService) AddSysRole(ctx context.Context, dto kitRepository.SysRoleDto) kitUtility.APIResult {
	if dto.RoleCode == "" {
		return fail("角色编码不能为空")
	}
	if dto.RoleName == "" {
		return fail("角色名称不能为空")
	}

	repo := kitRepository.SysRoleRepo(kitRepository.DBManager)

	if list, err := repo.GetList(ctx, kitRepository.SysRoleDto{RoleCode: dto.RoleCode}); err == nil && len(list) > 0 {
		return fail("角色编码已存在，不能重复添加")
	}

	if list, err := repo.GetList(ctx, kitRepository.SysRoleDto{}); err == nil {
		maxSort := 0
		for _, item := range list {
			if item.SortOrder > maxSort {
				maxSort = item.SortOrder
			}
		}
		dto.SortOrder = maxSort + 1
	}

	role := kitMapper.MapperSingle[kitRepository.SysRoleDto, *kitRepository.SysRole](dto)
	if err := repo.Add(ctx, role); err != nil {
		return fail("新增角色失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.SysRole, kitRepository.SysRoleDto](role)}
}

/** 编辑 */
func (s *SysRoleService) EditSysRole(ctx context.Context, dto kitRepository.SysRoleDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("角色ID不能为空")
	}
	if dto.RoleCode == "" {
		return fail("角色编码不能为空")
	}
	if dto.RoleName == "" {
		return fail("角色名称不能为空")
	}

	repo := kitRepository.SysRoleRepo(kitRepository.DBManager)

	oldRole, err := repo.GetSingle(ctx, kitRepository.SysRoleDto{Id: dto.Id})
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该角色")
		}
		return fail("查询角色失败：" + err.Error())
	}

	if dto.RoleCode != oldRole.RoleCode {
		if list, err := repo.GetList(ctx, kitRepository.SysRoleDto{RoleCode: dto.RoleCode}); err == nil && len(list) > 0 {
			return fail("角色编码已存在，不能重复")
		}
	}

	if dto.SortOrder == 0 {
		dto.SortOrder = oldRole.SortOrder
	}

	updateRole := kitMapper.MapperSingle[kitRepository.SysRoleDto, *kitRepository.SysRole](dto)
	if err := repo.Edit(ctx, updateRole); err != nil {
		return fail("编辑角色失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.SysRole, kitRepository.SysRoleDto](updateRole)}
}

/** 删除（软删除）*/
func (s *SysRoleService) RemoveSysRole(ctx context.Context, id string) kitUtility.APIResult {
	if id == "" {
		return fail("角色ID不能为空")
	}
	if kitRepository.IgnoreRootsRole(id) {
		return fail("该角色为系统保留角色，禁止删除")
	}
	if err := kitRepository.SysRoleRepo(kitRepository.DBManager).Remove(ctx, id); err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该角色")
		}
		return fail("删除角色失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "删除成功"}
}

/** 批量删除（软删除）*/
func (s *SysRoleService) BatchRemoveSysRole(ctx context.Context, ids []string) kitUtility.APIResult {
	if len(ids) <= 0 {
		return fail("角色ID列表不能为空")
	}
	filtered := ids[:0]
	for _, id := range ids {
		if !kitRepository.IgnoreRootsRole(id) {
			filtered = append(filtered, id)
		}
	}
	if len(filtered) <= 0 {
		return fail("所选角色均为系统保留角色，禁止删除")
	}
	if err := kitRepository.SysRoleRepo(kitRepository.DBManager).BatchRemove(ctx, filtered); err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到符合条件的角色")
		}
		if err == kitRepository.ErrEmptyList {
			return fail("ID列表为空")
		}
		return fail("批量删除角色失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "批量删除成功"}
}

/* manager_SysRolePermis.go 系统管理器-角色权限关联 */

/** 角色权限关联服务 */
type SysRolePermisService struct{}

/** 创建服务实例 */
func ManSysRolePermisService() *SysRolePermisService {
	return &SysRolePermisService{}
}

/** 获取单条 */
func (s *SysRolePermisService) GetSysRolePermisSingle(ctx context.Context, query kitRepository.SysRolePermisQuery) kitUtility.APIResult {
	return crudGetSingle(ctx, kitRepository.SysRolePermisRepo(kitRepository.DBManager), query, "角色权限记录")
}

/** 获取全量列表 */
func (s *SysRolePermisService) GetSysRolePermisList(ctx context.Context, query kitRepository.SysRolePermisQuery) kitUtility.APIResult {
	return crudGetList(ctx, kitRepository.SysRolePermisRepo(kitRepository.DBManager), query, "角色权限记录", "", "")
}

/** 获取数量 */
func (s *SysRolePermisService) GetSysRolePermisCount(ctx context.Context, query kitRepository.SysRolePermisQuery) kitUtility.APIResult {
	return crudGetCount(ctx, kitRepository.SysRolePermisRepo(kitRepository.DBManager), query, "角色权限记录")
}

/** 分页查询 */
func (s *SysRolePermisService) GetSysRolePermisPage(ctx context.Context, query kitRepository.SysRolePermisQuery) kitUtility.APIResult {
	return crudGetPage(ctx, kitRepository.SysRolePermisRepo(kitRepository.DBManager), query, "角色权限记录")
}

/** 按角色ID聚合返回权限明细 */
func (s *SysRolePermisService) GetSysRolePermisByRole(ctx context.Context, roleId string) kitUtility.APIResult {
	if roleId == "" {
		return fail("角色ID不能为空")
	}
	list, err := kitRepository.SysRolePermisRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysRolePermisDto{RoleId: roleId, SortField: `resourcetype,ctime`, SortType: `asc`})
	if err != nil {
		return fail("查询角色权限失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: kitMapper.MapperBatch[*kitRepository.SysRolePermis, kitRepository.SysRolePermisDto](list)}
}

/** 新增 */
func (s *SysRolePermisService) AddSysRolePermis(ctx context.Context, dto kitRepository.SysRolePermisDto) kitUtility.APIResult {
	if dto.RoleId == "" {
		return fail("角色ID不能为空")
	}
	if dto.ActionId == "" && dto.MenuId == "" {
		return fail("操作ID与菜单ID至少填一项")
	}
	rp := kitMapper.MapperSingle[kitRepository.SysRolePermisDto, *kitRepository.SysRolePermis](dto)
	if err := kitRepository.SysRolePermisRepo(kitRepository.DBManager).Add(ctx, rp); err != nil {
		return fail("新增角色权限失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.SysRolePermis, kitRepository.SysRolePermisDto](rp)}
}

/** 批量新增 */
func (s *SysRolePermisService) BatchAddSysRolePermis(ctx context.Context, dtos []kitRepository.SysRolePermisDto) kitUtility.APIResult {
	if len(dtos) == 0 {
		return fail("权限数据不能为空")
	}
	entities := make([]*kitRepository.SysRolePermis, 0, len(dtos))
	for _, d := range dtos {
		if d.RoleId == "" {
			return fail("存在角色ID为空的记录")
		}
		entities = append(entities, kitMapper.MapperSingle[kitRepository.SysRolePermisDto, *kitRepository.SysRolePermis](d))
	}
	repo := kitRepository.SysRolePermisRepo(kitRepository.DBManager)
	for _, e := range entities {
		if err := repo.Add(ctx, e); err != nil {
			return fail("批量新增失败：" + err.Error())
		}
	}
	return kitUtility.APIResult{Code: 1, Message: "批量新增成功"}
}

/** 编辑 */
func (s *SysRolePermisService) EditSysRolePermis(ctx context.Context, dto kitRepository.SysRolePermisDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("记录ID不能为空")
	}
	if _, err := kitRepository.SysRolePermisRepo(kitRepository.DBManager).GetSingle(ctx, kitRepository.SysRolePermisDto{Id: dto.Id}); err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该记录")
		}
		return fail("查询失败：" + err.Error())
	}
	updateRp := kitMapper.MapperSingle[kitRepository.SysRolePermisDto, *kitRepository.SysRolePermis](dto)
	if err := kitRepository.SysRolePermisRepo(kitRepository.DBManager).Edit(ctx, updateRp); err != nil {
		return fail("编辑失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.SysRolePermis, kitRepository.SysRolePermisDto](updateRp)}
}

/** 删除（软删除）*/
func (s *SysRolePermisService) RemoveSysRolePermis(ctx context.Context, id string) kitUtility.APIResult {
	return crudRemove(ctx, kitRepository.SysRolePermisRepo(kitRepository.DBManager), id, "角色权限记录")
}

/** 按角色ID清除权限 */
func (s *SysRolePermisService) ClearByRole(ctx context.Context, roleId string) kitUtility.APIResult {
	if roleId == "" {
		return fail("角色ID不能为空")
	}
	list, err := kitRepository.SysRolePermisRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysRolePermisDto{RoleId: roleId})
	if err != nil {
		return fail("查询角色权限失败：" + err.Error())
	}
	repo := kitRepository.SysRolePermisRepo(kitRepository.DBManager)
	for _, rp := range list {
		if err := repo.Remove(ctx, rp.Id); err != nil {
			return fail("清除失败：" + err.Error())
		}
	}
	return kitUtility.APIResult{Code: 1, Message: "清除成功"}
}

/** 批量删除（软删除）*/
func (s *SysRolePermisService) BatchRemoveSysRolePermis(ctx context.Context, ids []string) kitUtility.APIResult {
	return crudBatchRemove(ctx, kitRepository.SysRolePermisRepo(kitRepository.DBManager), ids, "角色权限记录")
}

/* manager_SysUser.go 系统管理器-用户 */

/** 账户服务 */
type SysUserService struct{}

/** 创建账户服务实例 */
func ManSysUserService() *SysUserService {
	return &SysUserService{}
}

/** 获取单条 */
func (s *SysUserService) GetSysUserSingle(ctx context.Context, query kitRepository.SysUserQuery) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[kitRepository.SysUserQuery, kitRepository.SysUserDto](query)
	dto.IgnoreRoot = true
	user, err := kitRepository.SysUserRepo(kitRepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该用户")
		}
		return fail("查询用户失败：" + err.Error())
	}
	kitRepository.CleanSysUserPwd(user)
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: kitMapper.MapperSingle[*kitRepository.SysUser, kitRepository.SysUserDto](user)}
}

/** 获取全量列表 */
func (s *SysUserService) GetSysUserList(ctx context.Context, query kitRepository.SysUserQuery) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[kitRepository.SysUserQuery, kitRepository.SysUserDto](query)
	dto.IgnoreRoot = true
	list, err := kitRepository.SysUserRepo(kitRepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail("获取用户列表失败：" + err.Error())
	}
	for _, user := range list {
		kitRepository.CleanSysUserPwd(user)
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: kitMapper.MapperBatch[*kitRepository.SysUser, kitRepository.SysUserDto](list)}
}

/** 获取数量 */
func (s *SysUserService) GetSysUserCount(ctx context.Context, query kitRepository.SysUserQuery) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[kitRepository.SysUserQuery, kitRepository.SysUserDto](query)
	dto.IgnoreRoot = true
	total, err := kitRepository.SysUserRepo(kitRepository.DBManager).GetCount(ctx, dto)
	if err != nil {
		return fail("统计用户数量失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: total}
}

/** 分页查询 */
func (s *SysUserService) GetSysUserPage(ctx context.Context, query kitRepository.SysUserQuery) kitUtility.APIResult {
	dto := kitMapper.MapperSingle[kitRepository.SysUserQuery, kitRepository.SysUserDto](query)
	dto.IgnoreRoot = true
	pageRes, err := kitRepository.SysUserRepo(kitRepository.DBManager).GetPage(ctx, dto)
	if err != nil {
		return fail("分页查询用户失败：" + err.Error())
	}
	for _, user := range pageRes.List {
		kitRepository.CleanSysUserPwd(user)
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: kitUtility.PageResult[kitRepository.SysUserDto]{List: kitMapper.MapperBatch[*kitRepository.SysUser, *kitRepository.SysUserDto](pageRes.List), Total: pageRes.Total}}
}

/** 新增 */
func (s *SysUserService) AddSysUser(ctx context.Context, dto kitRepository.SysUserDto) kitUtility.APIResult {
	if dto.AccountNo == "" {
		return fail("账号不能为空")
	}
	if dto.Phone == "" {
		return fail("手机号不能为空")
	}
	if dto.AccountPwd == "" {
		return fail("密码不能为空")
	}

	user := kitMapper.MapperSingle[kitRepository.SysUserDto, *kitRepository.SysUser](dto)
	hashPwd, err := kitEncryption.BcryptHash(user.AccountPwd)
	if err != nil {
		return fail("密码加密失败：" + err.Error())
	}
	user.AccountPwd = hashPwd

	if err := kitRepository.SysUserRepo(kitRepository.DBManager).Add(ctx, user); err != nil {
		return fail("新增用户失败：" + err.Error())
	}
	kitRepository.CleanSysUserPwd(user)
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.SysUser, kitRepository.SysUserDto](user)}
}

/** 编辑 */
func (s *SysUserService) EditSysUser(ctx context.Context, dto kitRepository.SysUserDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("用户ID不能为空")
	}
	if dto.AccountNo == "" {
		return fail("账号不能为空")
	}

	oldUser, err := kitRepository.SysUserRepo(kitRepository.DBManager).GetSingle(ctx, kitRepository.SysUserDto{Id: dto.Id})
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该用户")
		}
		return fail("查询用户失败：" + err.Error())
	}

	updateUser := kitMapper.MapperSingle[kitRepository.SysUserDto, *kitRepository.SysUser](dto)
	if dto.AccountPwd != "" {
		hashPwd, err := kitEncryption.BcryptHash(dto.AccountPwd)
		if err != nil {
			return fail("密码加密失败：" + err.Error())
		}
		updateUser.AccountPwd = hashPwd
	} else {
		updateUser.AccountPwd = oldUser.AccountPwd
	}

	if err := kitRepository.SysUserRepo(kitRepository.DBManager).Edit(ctx, updateUser); err != nil {
		return fail("编辑用户失败：" + err.Error())
	}
	kitRepository.CleanSysUserPwd(updateUser)
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.SysUser, kitRepository.SysUserDto](updateUser)}
}

/** 删除（软删除）*/
func (s *SysUserService) RemoveSysUser(ctx context.Context, id string) kitUtility.APIResult {
	if id == "" {
		return fail("用户ID不能为空")
	}
	if kitRepository.IgnoreRootsUser(id) {
		return fail("该用户为系统保留用户，禁止删除")
	}
	if err := kitRepository.SysUserRepo(kitRepository.DBManager).Remove(ctx, id); err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该用户")
		}
		return fail("删除用户失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "删除成功"}
}

/** 批量删除（软删除）*/
func (s *SysUserService) BatchRemoveSysUser(ctx context.Context, ids []string) kitUtility.APIResult {
	if len(ids) <= 0 {
		return fail("用户ID列表不能为空")
	}
	filtered := ids[:0]
	for _, id := range ids {
		if !kitRepository.IgnoreRootsUser(id) {
			filtered = append(filtered, id)
		}
	}
	if len(filtered) <= 0 {
		return fail("所选用户均为系统保留用户，禁止删除")
	}
	if err := kitRepository.SysUserRepo(kitRepository.DBManager).BatchRemove(ctx, filtered); err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到符合条件的用户")
		}
		if err == kitRepository.ErrEmptyList {
			return fail("ID列表为空")
		}
		return fail("批量删除用户失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "批量删除成功"}
}

/* manager_SysUserOrgRole.go 系统管理器-用户组织角色关联 */

/** 用户-组织-角色关联服务 */
type SysUserOrgRoleService struct{}

/** 创建服务实例 */
func ManSysUserOrgRoleService() *SysUserOrgRoleService {
	return &SysUserOrgRoleService{}
}

/** 获取单条 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleSingle(ctx context.Context, query kitRepository.SysUserOrgRoleQuery) kitUtility.APIResult {
	return crudGetSingle(ctx, kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager), query, "关联记录")
}

/** 获取全量列表 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleList(ctx context.Context, query kitRepository.SysUserOrgRoleQuery) kitUtility.APIResult {
	return crudGetList(ctx, kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager), query, "关联记录", "", "")
}

/** 获取数量 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleCount(ctx context.Context, query kitRepository.SysUserOrgRoleQuery) kitUtility.APIResult {
	return crudGetCount(ctx, kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager), query, "关联记录")
}

/** 分页查询 */
func (s *SysUserOrgRoleService) GetSysUserOrgRolePage(ctx context.Context, query kitRepository.SysUserOrgRoleQuery) kitUtility.APIResult {
	return crudGetPage(ctx, kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager), query, "关联记录")
}

/** 按用户ID查其所有组织+角色关联 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleByUser(ctx context.Context, userId string) kitUtility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	list, err := kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysUserOrgRoleDto{UserId: userId, SortField: `ctime`, SortType: `desc`})
	if err != nil {
		return fail("查询用户关联失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: kitMapper.MapperBatch[*kitRepository.SysUserOrgRole, kitRepository.SysUserOrgRoleDto](list)}
}

/** 按组织ID查其下所有用户-角色关联 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleByOrg(ctx context.Context, orgId string) kitUtility.APIResult {
	if orgId == "" {
		return fail("组织ID不能为空")
	}
	list, err := kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysUserOrgRoleDto{OrgId: orgId, SortField: `ctime`, SortType: `desc`})
	if err != nil {
		return fail("查询组织关联失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: kitMapper.MapperBatch[*kitRepository.SysUserOrgRole, kitRepository.SysUserOrgRoleDto](list)}
}

/** 按角色ID查其下所有用户-组织关联 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleByRole(ctx context.Context, roleId string) kitUtility.APIResult {
	if roleId == "" {
		return fail("角色ID不能为空")
	}
	list, err := kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysUserOrgRoleDto{RoleId: roleId, SortField: `ctime`, SortType: `desc`})
	if err != nil {
		return fail("查询角色关联失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "查询成功", Data: kitMapper.MapperBatch[*kitRepository.SysUserOrgRole, kitRepository.SysUserOrgRoleDto](list)}
}

/** 新增 */
func (s *SysUserOrgRoleService) AddSysUserOrgRole(ctx context.Context, dto kitRepository.SysUserOrgRoleDto) kitUtility.APIResult {
	if dto.UserId == "" || dto.OrgId == "" || dto.RoleId == "" {
		return fail("用户ID、组织ID、角色ID均不能为空")
	}
	uor := kitMapper.MapperSingle[kitRepository.SysUserOrgRoleDto, *kitRepository.SysUserOrgRole](dto)
	if err := kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager).Add(ctx, uor); err != nil {
		return fail("新增关联失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.SysUserOrgRole, kitRepository.SysUserOrgRoleDto](uor)}
}

/** 批量新增 */
func (s *SysUserOrgRoleService) BatchAddSysUserOrgRole(ctx context.Context, dtos []kitRepository.SysUserOrgRoleDto) kitUtility.APIResult {
	if len(dtos) == 0 {
		return fail("关联数据不能为空")
	}
	repo := kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager)
	for _, d := range dtos {
		if d.UserId == "" || d.OrgId == "" || d.RoleId == "" {
			return fail("存在用户ID/组织ID/角色ID为空的记录")
		}
		uor := kitMapper.MapperSingle[kitRepository.SysUserOrgRoleDto, *kitRepository.SysUserOrgRole](d)
		if err := repo.Add(ctx, uor); err != nil {
			return fail("批量新增失败：" + err.Error())
		}
	}
	return kitUtility.APIResult{Code: 1, Message: "批量新增成功"}
}

/** 编辑 */
func (s *SysUserOrgRoleService) EditSysUserOrgRole(ctx context.Context, dto kitRepository.SysUserOrgRoleDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("记录ID不能为空")
	}
	if _, err := kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager).GetSingle(ctx, kitRepository.SysUserOrgRoleDto{Id: dto.Id}); err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该记录")
		}
		return fail("查询失败：" + err.Error())
	}
	updateUor := kitMapper.MapperSingle[kitRepository.SysUserOrgRoleDto, *kitRepository.SysUserOrgRole](dto)
	if err := kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager).Edit(ctx, updateUor); err != nil {
		return fail("编辑失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.SysUserOrgRole, kitRepository.SysUserOrgRoleDto](updateUor)}
}

/** 删除（软删除）*/
func (s *SysUserOrgRoleService) RemoveSysUserOrgRole(ctx context.Context, id string) kitUtility.APIResult {
	return crudRemove(ctx, kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager), id, "关联记录")
}

/** 按用户ID清除其所有关联 */
func (s *SysUserOrgRoleService) ClearByUser(ctx context.Context, userId string) kitUtility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	repo := kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager)
	list, err := repo.GetList(ctx, kitRepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil {
		return fail("查询用户关联失败：" + err.Error())
	}
	for _, uor := range list {
		if err := repo.Remove(ctx, uor.Id); err != nil {
			return fail("清除失败：" + err.Error())
		}
	}
	return kitUtility.APIResult{Code: 1, Message: "清除成功"}
}

/** 批量删除（软删除）*/
func (s *SysUserOrgRoleService) BatchRemoveSysUserOrgRole(ctx context.Context, ids []string) kitUtility.APIResult {
	return crudBatchRemove(ctx, kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager), ids, "关联记录")
}

/** 先清除该用户全部旧关联（软删）*/
func (s *SysUserOrgRoleService) BindUserOrgRoles(ctx context.Context, userId string, orgIds []string, roleIds []string) kitUtility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	if len(orgIds) == 0 {
		return fail("组织ID列表不能为空")
	}
	if len(roleIds) == 0 {
		return fail("角色ID列表不能为空")
	}

	repo := kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager)
	oldList, err := repo.GetList(ctx, kitRepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil {
		return fail("查询旧关联失败：" + err.Error())
	}

	existingSet := make(map[string]bool)
	for _, uor := range oldList {
		if uor.IsDeleted == 0 {
			existingSet[uor.OrgId+"|"+uor.RoleId] = true
		}
	}

	type pair struct{ orgId, roleId string }
	toInsert := make([]pair, 0, len(orgIds)*len(roleIds))
	seen := make(map[string]bool)
	for _, orgId := range orgIds {
		for _, roleId := range roleIds {
			key := orgId + "|" + roleId
			if seen[key] || existingSet[key] {
				continue
			}
			seen[key] = true
			toInsert = append(toInsert, pair{orgId: orgId, roleId: roleId})
		}
	}
	if len(toInsert) == 0 {
		return kitUtility.APIResult{Code: 1, Message: "绑定成功（无变更）"}
	}

	raw := kitRepository.DBManager.Raw()
	now := time.Now().Format("2006-01-02 15:04:05")

	if pool, ok := raw.(*pgxpool.Pool); ok {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return fail("开启事务失败：" + err.Error())
		}
		defer func() { _ = tx.Rollback(ctx) }()

		for _, uor := range oldList {
			if _, err := tx.Exec(ctx, `UPDATE sys_user_org_role SET isdeleted = 1, utime = $1 WHERE id = $2 AND isdeleted = 0`, now, uor.Id); err != nil {
				return fail("清除旧关联失败：" + err.Error())
			}
		}

		valueStrings := make([]string, 0, len(toInsert))
		args := make([]any, 0, len(toInsert)*6)
		argPos := 1
		for _, p := range toInsert {
			id := uuid.NewV7().String()
			valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d, 0, '', $%d, $%d, $%d)", argPos, argPos+1, argPos+2, argPos+3, argPos+4, argPos+5))
			args = append(args, id, now, now, userId, p.orgId, p.roleId)
			argPos += 6
		}
		insertSQL := fmt.Sprintf(`INSERT INTO sys_user_org_role (id, ctime, utime, isdeleted, remark, userid, orgid, roleid) VALUES %s`, strings.Join(valueStrings, ", "))
		if _, err := tx.Exec(ctx, insertSQL, args...); err != nil {
			return fail("写入关联失败：" + err.Error())
		}
		if err := tx.Commit(ctx); err != nil {
			return fail("提交事务失败：" + err.Error())
		}
		return kitUtility.APIResult{Code: 1, Message: "绑定成功"}
	}

	if db, ok := raw.(*sql.DB); ok {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fail("开启事务失败：" + err.Error())
		}
		defer func() { _ = tx.Rollback() }()

		for _, uor := range oldList {
			if _, err := tx.ExecContext(ctx, `UPDATE sys_user_org_role SET isdeleted = 1, utime = ? WHERE id = ? AND isdeleted = 0`, now, uor.Id); err != nil {
				return fail("清除旧关联失败：" + err.Error())
			}
		}

		valueStrings := make([]string, 0, len(toInsert))
		args := make([]any, 0, len(toInsert)*6)
		for _, p := range toInsert {
			id := uuid.NewV7().String()
			valueStrings = append(valueStrings, "(?, ?, ?, 0, '', ?, ?, ?)")
			args = append(args, id, now, now, userId, p.orgId, p.roleId)
		}
		insertSQL := fmt.Sprintf(`INSERT INTO sys_user_org_role (id, ctime, utime, isdeleted, remark, userid, orgid, roleid) VALUES %s`, strings.Join(valueStrings, ", "))
		if _, err := tx.ExecContext(ctx, insertSQL, args...); err != nil {
			return fail("写入关联失败：" + err.Error())
		}
		if err := tx.Commit(); err != nil {
			return fail("提交事务失败：" + err.Error())
		}
		return kitUtility.APIResult{Code: 1, Message: "绑定成功"}
	}

	return fail("不支持的数据库类型")
}

/* manager_BizApproval.go 审批信息管理器 */

/** 审批信息服务 */
type BizApprovalService struct{}

/** 创建服务实例 */
func ManBizApprovalService() *BizApprovalService {
	return &BizApprovalService{}
}

/** 获取单条 */
func (s *BizApprovalService) GetBizApprovalSingle(ctx context.Context, query kitRepository.BizApprovalQuery) kitUtility.APIResult {
	return crudGetSingle(ctx, kitRepository.BizApprovalRepo(kitRepository.DBManager), query, "审批信息",
		func(items []*kitRepository.BizApprovalDto) { kitRepository.BizApprovalEnrichInfo(ctx, items) })
}

/** 获取全量列表 */
func (s *BizApprovalService) GetBizApprovalList(ctx context.Context, query kitRepository.BizApprovalQuery) kitUtility.APIResult {
	return crudGetList(ctx, kitRepository.BizApprovalRepo(kitRepository.DBManager), query, "审批信息", "", "",
		func(items []*kitRepository.BizApprovalDto) { kitRepository.BizApprovalEnrichInfo(ctx, items) })
}

/** 获取数量 */
func (s *BizApprovalService) GetBizApprovalCount(ctx context.Context, query kitRepository.BizApprovalQuery) kitUtility.APIResult {
	return crudGetCount(ctx, kitRepository.BizApprovalRepo(kitRepository.DBManager), query, "审批信息")
}

/** 分页查询 */
func (s *BizApprovalService) GetBizApprovalPage(ctx context.Context, query kitRepository.BizApprovalQuery) kitUtility.APIResult {
	return crudGetPage(ctx, kitRepository.BizApprovalRepo(kitRepository.DBManager), query, "审批信息",
		func(items []*kitRepository.BizApprovalDto) { kitRepository.BizApprovalEnrichInfo(ctx, items) })
}

/** 新增 */
func (s *BizApprovalService) AddBizApproval(ctx context.Context, dto kitRepository.BizApprovalDto) kitUtility.APIResult {
	if dto.BizId == "" {
		return fail("业务ID不能为空")
	}
	if dto.FlowId == "" {
		return fail("审批链ID不能为空")
	}
	if dto.ApprovalType <= 0 {
		return fail("审批类型不能为空")
	}

	repo := kitRepository.BizApprovalRepo(kitRepository.DBManager)
	if list, err := repo.GetList(ctx, kitRepository.BizApprovalDto{BizId: dto.BizId, FlowId: dto.FlowId}); err == nil && len(list) > 0 {
		return fail("该业务下同一审批链已存在审批信息，不能重复添加")
	}

	approval := kitMapper.MapperSingle[kitRepository.BizApprovalDto, *kitRepository.BizApproval](dto)
	approval.Operator = CurrentUserInfo.Id
	if err := repo.Add(ctx, approval); err != nil {
		return fail("新增审批信息失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.BizApproval, kitRepository.BizApprovalDto](approval)}
}

/** 编辑 */
func (s *BizApprovalService) EditBizApproval(ctx context.Context, dto kitRepository.BizApprovalDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("审批信息ID不能为空")
	}

	repo := kitRepository.BizApprovalRepo(kitRepository.DBManager)
	oldApproval, err := repo.GetSingle(ctx, kitRepository.BizApprovalDto{Id: dto.Id})
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该审批信息")
		}
		return fail("查询审批信息失败：" + err.Error())
	}

	if dto.ApprovalType == 0 {
		dto.ApprovalType = oldApproval.ApprovalType
	}
	if dto.ApprovalStatus == 0 {
		dto.ApprovalStatus = oldApproval.ApprovalStatus
	}
	if dto.BizStatus == 0 {
		dto.BizStatus = oldApproval.BizStatus
	}
	if dto.BizResultStatus == 0 {
		dto.BizResultStatus = oldApproval.BizResultStatus
	}
	if dto.CurrentNodeId == "" {
		dto.CurrentNodeId = oldApproval.CurrentNodeId
	}
	if dto.Operator == "" {
		dto.Operator = oldApproval.Operator
	}

	if dto.BizId != oldApproval.BizId || dto.FlowId != oldApproval.FlowId {
		if list, err := repo.GetList(ctx, kitRepository.BizApprovalDto{BizId: dto.BizId, FlowId: dto.FlowId}); err == nil && len(list) > 0 {
			return fail("该业务下同一审批链已存在审批信息，不能重复添加")
		}
	}

	approval := kitMapper.MapperSingle[kitRepository.BizApprovalDto, *kitRepository.BizApproval](dto)
	if err := repo.Edit(ctx, approval); err != nil {
		return fail("编辑审批信息失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.BizApproval, kitRepository.BizApprovalDto](approval)}
}

/** 删除（软删除）*/
func (s *BizApprovalService) RemoveBizApproval(ctx context.Context, id string) kitUtility.APIResult {
	return crudRemove(ctx, kitRepository.BizApprovalRepo(kitRepository.DBManager), id, "审批信息")
}

/** 批量删除（软删除）*/
func (s *BizApprovalService) BatchRemoveBizApproval(ctx context.Context, ids []string) kitUtility.APIResult {
	return crudBatchRemove(ctx, kitRepository.BizApprovalRepo(kitRepository.DBManager), ids, "审批信息")
}

/* manager_BizApprovalFlow.go 审批链管理器 */

/** 审批链服务 */
type BizApprovalFlowService struct{}

/** 创建服务实例 */
func ManBizApprovalFlowService() *BizApprovalFlowService {
	return &BizApprovalFlowService{}
}

/** 获取单条 */
func (s *BizApprovalFlowService) GetBizApprovalFlowSingle(ctx context.Context, query kitRepository.BizApprovalFlowQuery) kitUtility.APIResult {
	return crudGetSingle(ctx, kitRepository.BizApprovalFlowRepo(kitRepository.DBManager), query, "审批链",
		func(items []*kitRepository.BizApprovalFlowDto) { kitRepository.BizApprovalFlowEnrichInfo(ctx, items) })
}

/** 获取全量列表 */
func (s *BizApprovalFlowService) GetBizApprovalFlowList(ctx context.Context, query kitRepository.BizApprovalFlowQuery) kitUtility.APIResult {
	return crudGetList(ctx, kitRepository.BizApprovalFlowRepo(kitRepository.DBManager), query, "审批链", "", "",
		func(items []*kitRepository.BizApprovalFlowDto) { kitRepository.BizApprovalFlowEnrichInfo(ctx, items) })
}

/** 获取数量 */
func (s *BizApprovalFlowService) GetBizApprovalFlowCount(ctx context.Context, query kitRepository.BizApprovalFlowQuery) kitUtility.APIResult {
	return crudGetCount(ctx, kitRepository.BizApprovalFlowRepo(kitRepository.DBManager), query, "审批链")
}

/** 分页查询 */
func (s *BizApprovalFlowService) GetBizApprovalFlowPage(ctx context.Context, query kitRepository.BizApprovalFlowQuery) kitUtility.APIResult {
	return crudGetPage(ctx, kitRepository.BizApprovalFlowRepo(kitRepository.DBManager), query, "审批链",
		func(items []*kitRepository.BizApprovalFlowDto) { kitRepository.BizApprovalFlowEnrichInfo(ctx, items) })
}

/** 新增 */
func (s *BizApprovalFlowService) AddBizApprovalFlow(ctx context.Context, dto kitRepository.BizApprovalFlowDto) kitUtility.APIResult {
	if dto.FlowName == "" {
		return fail("审批链名称不能为空")
	}
	if dto.OrgId == "" {
		return fail("组织ID不能为空")
	}
	if dto.BizType <= 0 {
		return fail("业务类型不能为空")
	}
	if dto.FlowType <= 0 {
		return fail("审批链类型不能为空")
	}

	repo := kitRepository.BizApprovalFlowRepo(kitRepository.DBManager)
	if list, err := repo.GetList(ctx, kitRepository.BizApprovalFlowDto{FlowName: dto.FlowName, OrgId: dto.OrgId}); err == nil && len(list) > 0 {
		return fail("该组织下已存在同名审批链，不能重复添加")
	}

	flow := kitMapper.MapperSingle[kitRepository.BizApprovalFlowDto, *kitRepository.BizApprovalFlow](dto)
	flow.Operator = CurrentUserInfo.Id
	if err := repo.Add(ctx, flow); err != nil {
		return fail("新增审批链失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.BizApprovalFlow, kitRepository.BizApprovalFlowDto](flow)}
}

/** 编辑 */
func (s *BizApprovalFlowService) EditBizApprovalFlow(ctx context.Context, dto kitRepository.BizApprovalFlowDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("审批链ID不能为空")
	}
	if dto.FlowName == "" {
		return fail("审批链名称不能为空")
	}

	repo := kitRepository.BizApprovalFlowRepo(kitRepository.DBManager)
	oldFlow, err := repo.GetSingle(ctx, kitRepository.BizApprovalFlowDto{Id: dto.Id})
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该审批链")
		}
		return fail("查询审批链失败：" + err.Error())
	}

	if dto.OrgId == "" {
		dto.OrgId = oldFlow.OrgId
	}
	if dto.BizType == 0 {
		dto.BizType = oldFlow.BizType
	}
	if dto.FlowType == 0 {
		dto.FlowType = oldFlow.FlowType
	}
	if dto.Operator == "" {
		dto.Operator = oldFlow.Operator
	}

	if dto.FlowName != oldFlow.FlowName || dto.OrgId != oldFlow.OrgId {
		if list, err := repo.GetList(ctx, kitRepository.BizApprovalFlowDto{FlowName: dto.FlowName, OrgId: dto.OrgId}); err == nil && len(list) > 0 {
			return fail("该组织下已存在同名审批链，不能重复")
		}
	}

	flow := kitMapper.MapperSingle[kitRepository.BizApprovalFlowDto, *kitRepository.BizApprovalFlow](dto)
	if err := repo.Edit(ctx, flow); err != nil {
		return fail("编辑审批链失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.BizApprovalFlow, kitRepository.BizApprovalFlowDto](flow)}
}

/** 删除（软删除）*/
func (s *BizApprovalFlowService) RemoveBizApprovalFlow(ctx context.Context, id string) kitUtility.APIResult {
	return crudRemove(ctx, kitRepository.BizApprovalFlowRepo(kitRepository.DBManager), id, "审批链")
}

/** 批量删除（软删除）*/
func (s *BizApprovalFlowService) BatchRemoveBizApprovalFlow(ctx context.Context, ids []string) kitUtility.APIResult {
	return crudBatchRemove(ctx, kitRepository.BizApprovalFlowRepo(kitRepository.DBManager), ids, "审批链")
}

/** 保存审批链及其节点（新增/编辑通用，节点整体替换） */
func (s *BizApprovalFlowService) SaveApprovalFlow(ctx context.Context, flow kitRepository.BizApprovalFlowDto, nodes []kitRepository.BizApprovalFlowNodeDto) kitUtility.APIResult {
	if flow.FlowName == "" {
		return fail("审批链名称不能为空")
	}
	if flow.OrgId == "" {
		return fail("组织ID不能为空")
	}
	if flow.BizType <= 0 {
		return fail("业务类型不能为空")
	}
	if flow.FlowType <= 0 {
		return fail("审批链类型不能为空")
	}

	flowRepo := kitRepository.BizApprovalFlowRepo(kitRepository.DBManager)
	nodeRepo := kitRepository.BizApprovalFlowNodeRepo(kitRepository.DBManager)

	flowId := flow.Id
	if flowId == "" {
		/* 新增审批链 */
		if list, err := flowRepo.GetList(ctx, kitRepository.BizApprovalFlowDto{FlowName: flow.FlowName, OrgId: flow.OrgId}); err == nil && len(list) > 0 {
			return fail("该组织下已存在同名审批链，不能重复添加")
		}
		model := kitMapper.MapperSingle[kitRepository.BizApprovalFlowDto, *kitRepository.BizApprovalFlow](flow)
		model.Operator = CurrentUserInfo.Id
		if err := flowRepo.Add(ctx, model); err != nil {
			return fail("新增审批链失败：" + err.Error())
		}
		flowId = model.Id
	} else {
		/* 编辑审批链 */
		oldFlow, err := flowRepo.GetSingle(ctx, kitRepository.BizApprovalFlowDto{Id: flow.Id})
		if err != nil {
			if err == kitRepository.ErrRecordNotFound {
				return fail("未查询到该审批链")
			}
			return fail("查询审批链失败：" + err.Error())
		}
		if flow.BizType == 0 {
			flow.BizType = oldFlow.BizType
		}
		if flow.FlowType == 0 {
			flow.FlowType = oldFlow.FlowType
		}
		if flow.FlowName != oldFlow.FlowName || flow.OrgId != oldFlow.OrgId {
			if list, err := flowRepo.GetList(ctx, kitRepository.BizApprovalFlowDto{FlowName: flow.FlowName, OrgId: flow.OrgId}); err == nil && len(list) > 0 {
				return fail("该组织下已存在同名审批链，不能重复")
			}
		}
		model := kitMapper.MapperSingle[kitRepository.BizApprovalFlowDto, *kitRepository.BizApprovalFlow](flow)
		model.Operator = oldFlow.Operator
		if err := flowRepo.Edit(ctx, model); err != nil {
			return fail("编辑审批链失败：" + err.Error())
		}
	}

	/* 节点整体替换：软删除旧节点后按顺序重建 */
	if existing, err := nodeRepo.GetList(ctx, kitRepository.BizApprovalFlowNodeDto{FlowId: flowId}); err == nil && len(existing) > 0 {
		ids := make([]string, 0, len(existing))
		for _, n := range existing {
			ids = append(ids, n.Id)
		}
		_ = nodeRepo.BatchRemove(ctx, ids)
	}

	for i, n := range nodes {
		if n.NodeName == "" {
			return fail("第 " + fmt.Sprintf("%d", i+1) + " 个节点名称不能为空")
		}
		if n.NodeType <= 0 {
			n.NodeType = 2 /* 默认审批节点 */
		}
		if n.NodeType == 2 {
			if n.ApproverType <= 0 {
				return fail("审批节点「" + n.NodeName + "」必须选择审批方式（组织/人员/混合）")
			}
			if n.OrgIds == "" && n.UserIds == "" {
				return fail("审批节点「" + n.NodeName + "」至少需要配置一个组织或人员")
			}
		}
		node := kitMapper.MapperSingle[kitRepository.BizApprovalFlowNodeDto, *kitRepository.BizApprovalFlowNode](n)
		node.FlowId = flowId
		node.SortOrder = i + 1
		if node.NodeId == "" {
			node.NodeId = fmt.Sprintf("node_%d", i+1)
		}
		node.Operator = CurrentUserInfo.Id
		if err := nodeRepo.Add(ctx, node); err != nil {
			return fail("保存审批节点「" + n.NodeName + "」失败：" + err.Error())
		}
	}

	return kitUtility.APIResult{Code: 1, Message: "保存成功", Data: flowId}
}

/** 解析审批链首个审批节点的审批人（组织成员 + 指定人员，去重） */
func (s *BizApprovalFlowService) ResolveApprovers(ctx context.Context, flowId string) kitUtility.APIResult {
	if flowId == "" {
		return fail("审批链ID不能为空")
	}
	nodes, err := kitRepository.BizApprovalFlowNodeRepo(kitRepository.DBManager).GetList(ctx, kitRepository.BizApprovalFlowNodeDto{FlowId: flowId})
	if err != nil {
		return fail("查询审批链节点失败：" + err.Error())
	}

	var target, first *kitRepository.BizApprovalFlowNode
	for _, n := range nodes {
		if first == nil || n.SortOrder < first.SortOrder {
			first = n
		}
		if n.NodeType == 2 && (target == nil || n.SortOrder < target.SortOrder) {
			target = n
		}
	}
	if target == nil {
		target = first
	}
	if target == nil {
		return fail("该审批链尚未配置审批节点")
	}

	splitIds := func(s string) []string {
		parts := strings.Split(s, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out
	}

	userIdSet := make(map[string]bool)
	userIds := make([]string, 0)
	appendUser := func(id string) {
		if id != "" && !userIdSet[id] {
			userIdSet[id] = true
			userIds = append(userIds, id)
		}
	}

	/* 组织成员 */
	if target.OrgIds != "" {
		if rels, err := kitRepository.SysUserOrgRoleRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysUserOrgRoleDto{OrgIdIn: splitIds(target.OrgIds)}); err == nil {
			for _, r := range rels {
				appendUser(r.UserId)
			}
		}
	}
	/* 指定人员 */
	if target.UserIds != "" {
		for _, uid := range splitIds(target.UserIds) {
			appendUser(uid)
		}
	}

	if len(userIds) == 0 {
		return fail("该审批链的审批节点未配置有效的审批人")
	}

	users, err := kitRepository.SysUserRepo(kitRepository.DBManager).GetList(ctx, kitRepository.SysUserDto{IdIn: userIds})
	if err != nil {
		return fail("查询审批人信息失败：" + err.Error())
	}
	kitRepository.CleanSysUserPwd(users...)
	return kitUtility.APIResult{Code: 1, Message: "解析成功", Data: kitMapper.MapperBatch[*kitRepository.SysUser, kitRepository.SysUserDto](users)}
}

/* manager_BizApprovalFlowNode.go 审批链节点管理器 */

/** 审批链节点服务 */
type BizApprovalFlowNodeService struct{}

/** 创建服务实例 */
func ManBizApprovalFlowNodeService() *BizApprovalFlowNodeService {
	return &BizApprovalFlowNodeService{}
}

/** 获取单条 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodeSingle(ctx context.Context, query kitRepository.BizApprovalFlowNodeQuery) kitUtility.APIResult {
	return crudGetSingle(ctx, kitRepository.BizApprovalFlowNodeRepo(kitRepository.DBManager), query, "审批链节点",
		func(items []*kitRepository.BizApprovalFlowNodeDto) {
			kitRepository.BizApprovalFlowNodeEnrichInfo(ctx, items)
		})
}

/** 获取全量列表 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodeList(ctx context.Context, query kitRepository.BizApprovalFlowNodeQuery) kitUtility.APIResult {
	return crudGetList(ctx, kitRepository.BizApprovalFlowNodeRepo(kitRepository.DBManager), query, "审批链节点", "sort_order", "asc",
		func(items []*kitRepository.BizApprovalFlowNodeDto) {
			kitRepository.BizApprovalFlowNodeEnrichInfo(ctx, items)
		})
}

/** 获取数量 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodeCount(ctx context.Context, query kitRepository.BizApprovalFlowNodeQuery) kitUtility.APIResult {
	return crudGetCount(ctx, kitRepository.BizApprovalFlowNodeRepo(kitRepository.DBManager), query, "审批链节点")
}

/** 分页查询 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodePage(ctx context.Context, query kitRepository.BizApprovalFlowNodeQuery) kitUtility.APIResult {
	return crudGetPage(ctx, kitRepository.BizApprovalFlowNodeRepo(kitRepository.DBManager), query, "审批链节点",
		func(items []*kitRepository.BizApprovalFlowNodeDto) {
			kitRepository.BizApprovalFlowNodeEnrichInfo(ctx, items)
		})
}

/** 新增 */
func (s *BizApprovalFlowNodeService) AddBizApprovalFlowNode(ctx context.Context, dto kitRepository.BizApprovalFlowNodeDto) kitUtility.APIResult {
	if dto.FlowId == "" {
		return fail("审批链ID不能为空")
	}
	if dto.NodeName == "" {
		return fail("节点名称不能为空")
	}
	if dto.NodeId == "" {
		return fail("节点标识不能为空")
	}
	if dto.NodeType <= 0 {
		return fail("节点类型不能为空")
	}
	if dto.NodeType == 2 {
		if dto.ApproverType <= 0 {
			return fail("审批节点必须选择审批方式（组织/人员/混合）")
		}
		if dto.OrgIds == "" && dto.UserIds == "" {
			return fail("审批节点至少需要配置一个组织或人员")
		}
	}

	repo := kitRepository.BizApprovalFlowNodeRepo(kitRepository.DBManager)
	if list, err := repo.GetList(ctx, kitRepository.BizApprovalFlowNodeDto{FlowId: dto.FlowId, NodeId: dto.NodeId}); err == nil && len(list) > 0 {
		return fail("该审批链下已存在相同节点标识，不能重复添加")
	}

	dto.SortOrder = 1
	if list, err := repo.GetList(ctx, kitRepository.BizApprovalFlowNodeDto{FlowId: dto.FlowId}); err == nil {
		for _, item := range list {
			dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
		}
	}

	node := kitMapper.MapperSingle[kitRepository.BizApprovalFlowNodeDto, *kitRepository.BizApprovalFlowNode](dto)
	node.Operator = CurrentUserInfo.Id
	if err := repo.Add(ctx, node); err != nil {
		return fail("新增审批链节点失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.BizApprovalFlowNode, kitRepository.BizApprovalFlowNodeDto](node)}
}

/** 编辑 */
func (s *BizApprovalFlowNodeService) EditBizApprovalFlowNode(ctx context.Context, dto kitRepository.BizApprovalFlowNodeDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("节点ID不能为空")
	}
	if dto.NodeName == "" {
		return fail("节点名称不能为空")
	}

	repo := kitRepository.BizApprovalFlowNodeRepo(kitRepository.DBManager)
	oldNode, err := repo.GetSingle(ctx, kitRepository.BizApprovalFlowNodeDto{Id: dto.Id})
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该审批链节点")
		}
		return fail("查询审批链节点失败：" + err.Error())
	}

	if dto.NodeType == 0 {
		dto.NodeType = oldNode.NodeType
	}
	if dto.SortOrder == 0 {
		dto.SortOrder = oldNode.SortOrder
	}
	if dto.ApproverType == 0 {
		dto.ApproverType = oldNode.ApproverType
	}
	if dto.OrgIds == "" {
		dto.OrgIds = oldNode.OrgIds
	}
	if dto.UserIds == "" {
		dto.UserIds = oldNode.UserIds
	}
	if dto.Operator == "" {
		dto.Operator = oldNode.Operator
	}

	if dto.FlowId != oldNode.FlowId || dto.NodeId != oldNode.NodeId {
		if list, err := repo.GetList(ctx, kitRepository.BizApprovalFlowNodeDto{FlowId: dto.FlowId, NodeId: dto.NodeId}); err == nil && len(list) > 0 {
			return fail("该审批链下已存在相同节点标识，不能重复")
		}
	}

	node := kitMapper.MapperSingle[kitRepository.BizApprovalFlowNodeDto, *kitRepository.BizApprovalFlowNode](dto)
	if err := repo.Edit(ctx, node); err != nil {
		return fail("编辑审批链节点失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.BizApprovalFlowNode, kitRepository.BizApprovalFlowNodeDto](node)}
}

/** 删除（软删除）*/
func (s *BizApprovalFlowNodeService) RemoveBizApprovalFlowNode(ctx context.Context, id string) kitUtility.APIResult {
	return crudRemove(ctx, kitRepository.BizApprovalFlowNodeRepo(kitRepository.DBManager), id, "审批链节点")
}

/** 批量删除（软删除）*/
func (s *BizApprovalFlowNodeService) BatchRemoveBizApprovalFlowNode(ctx context.Context, ids []string) kitUtility.APIResult {
	return crudBatchRemove(ctx, kitRepository.BizApprovalFlowNodeRepo(kitRepository.DBManager), ids, "审批链节点")
}

/* manager_BizApprovalRecord.go 审批记录管理器 */

/** 审批记录服务 */
type BizApprovalRecordService struct{}

/** 创建服务实例 */
func ManBizApprovalRecordService() *BizApprovalRecordService {
	return &BizApprovalRecordService{}
}

/** 获取单条 */
func (s *BizApprovalRecordService) GetBizApprovalRecordSingle(ctx context.Context, query kitRepository.BizApprovalRecordQuery) kitUtility.APIResult {
	return crudGetSingle(ctx, kitRepository.BizApprovalRecordRepo(kitRepository.DBManager), query, "审批记录",
		func(items []*kitRepository.BizApprovalRecordDto) {
			kitRepository.BizApprovalRecordEnrichInfo(ctx, items)
		})
}

/** 获取全量列表 */
func (s *BizApprovalRecordService) GetBizApprovalRecordList(ctx context.Context, query kitRepository.BizApprovalRecordQuery) kitUtility.APIResult {
	return crudGetList(ctx, kitRepository.BizApprovalRecordRepo(kitRepository.DBManager), query, "审批记录", "", "",
		func(items []*kitRepository.BizApprovalRecordDto) {
			kitRepository.BizApprovalRecordEnrichInfo(ctx, items)
		})
}

/** 获取数量 */
func (s *BizApprovalRecordService) GetBizApprovalRecordCount(ctx context.Context, query kitRepository.BizApprovalRecordQuery) kitUtility.APIResult {
	return crudGetCount(ctx, kitRepository.BizApprovalRecordRepo(kitRepository.DBManager), query, "审批记录")
}

/** 分页查询 */
func (s *BizApprovalRecordService) GetBizApprovalRecordPage(ctx context.Context, query kitRepository.BizApprovalRecordQuery) kitUtility.APIResult {
	return crudGetPage(ctx, kitRepository.BizApprovalRecordRepo(kitRepository.DBManager), query, "审批记录",
		func(items []*kitRepository.BizApprovalRecordDto) {
			kitRepository.BizApprovalRecordEnrichInfo(ctx, items)
		})
}

/** 新增 */
func (s *BizApprovalRecordService) AddBizApprovalRecord(ctx context.Context, dto kitRepository.BizApprovalRecordDto) kitUtility.APIResult {
	if dto.BizId == "" {
		return fail("业务ID不能为空")
	}
	if dto.NodeId == "" {
		return fail("节点ID不能为空")
	}
	if dto.Approvaler == "" {
		return fail("审批人不能为空")
	}
	if dto.ApprovalStatus <= 0 {
		return fail("审批状态不能为空")
	}

	repo := kitRepository.BizApprovalRecordRepo(kitRepository.DBManager)
	if list, err := repo.GetList(ctx, kitRepository.BizApprovalRecordDto{BizId: dto.BizId, NodeId: dto.NodeId, Approvaler: dto.Approvaler}); err == nil && len(list) > 0 {
		return fail("该业务下同一节点同一审批人的记录已存在，不能重复添加")
	}

	record := kitMapper.MapperSingle[kitRepository.BizApprovalRecordDto, *kitRepository.BizApprovalRecord](dto)
	record.Operator = CurrentUserInfo.Id
	if err := repo.Add(ctx, record); err != nil {
		return fail("新增审批记录失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.BizApprovalRecord, kitRepository.BizApprovalRecordDto](record)}
}

/** 编辑 */
func (s *BizApprovalRecordService) EditBizApprovalRecord(ctx context.Context, dto kitRepository.BizApprovalRecordDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("记录ID不能为空")
	}

	repo := kitRepository.BizApprovalRecordRepo(kitRepository.DBManager)
	oldRecord, err := repo.GetSingle(ctx, kitRepository.BizApprovalRecordDto{Id: dto.Id})
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该审批记录")
		}
		return fail("查询审批记录失败：" + err.Error())
	}

	if dto.ApprovalStatus == 0 {
		dto.ApprovalStatus = oldRecord.ApprovalStatus
	}
	if dto.ApprovalAction == 0 {
		dto.ApprovalAction = oldRecord.ApprovalAction
	}
	if dto.Operator == "" {
		dto.Operator = oldRecord.Operator
	}

	if dto.BizId != oldRecord.BizId || dto.NodeId != oldRecord.NodeId || dto.Approvaler != oldRecord.Approvaler {
		if list, err := repo.GetList(ctx, kitRepository.BizApprovalRecordDto{BizId: dto.BizId, NodeId: dto.NodeId, Approvaler: dto.Approvaler}); err == nil && len(list) > 0 {
			return fail("该业务下同一节点同一审批人的记录已存在，不能重复添加")
		}
	}

	record := kitMapper.MapperSingle[kitRepository.BizApprovalRecordDto, *kitRepository.BizApprovalRecord](dto)
	if err := repo.Edit(ctx, record); err != nil {
		return fail("编辑审批记录失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.BizApprovalRecord, kitRepository.BizApprovalRecordDto](record)}
}

/** 删除（软删除）*/
func (s *BizApprovalRecordService) RemoveBizApprovalRecord(ctx context.Context, id string) kitUtility.APIResult {
	return crudRemove(ctx, kitRepository.BizApprovalRecordRepo(kitRepository.DBManager), id, "审批记录")
}

/** 批量删除（软删除）*/
func (s *BizApprovalRecordService) BatchRemoveBizApprovalRecord(ctx context.Context, ids []string) kitUtility.APIResult {
	return crudBatchRemove(ctx, kitRepository.BizApprovalRecordRepo(kitRepository.DBManager), ids, "审批记录")
}

/* manager_BizApprovalTask.go 审批任务管理器 */

/** 审批任务服务 */
type BizApprovalTaskService struct{}

/** 创建服务实例 */
func ManBizApprovalTaskService() *BizApprovalTaskService {
	return &BizApprovalTaskService{}
}

/** 获取单条 */
func (s *BizApprovalTaskService) GetBizApprovalTaskSingle(ctx context.Context, query kitRepository.BizApprovalTaskQuery) kitUtility.APIResult {
	return crudGetSingle(ctx, kitRepository.BizApprovalTaskRepo(kitRepository.DBManager), query, "审批任务",
		func(items []*kitRepository.BizApprovalTaskDto) { kitRepository.BizApprovalTaskEnrichInfo(ctx, items) })
}

/** 获取全量列表 */
func (s *BizApprovalTaskService) GetBizApprovalTaskList(ctx context.Context, query kitRepository.BizApprovalTaskQuery) kitUtility.APIResult {
	return crudGetList(ctx, kitRepository.BizApprovalTaskRepo(kitRepository.DBManager), query, "审批任务", "", "",
		func(items []*kitRepository.BizApprovalTaskDto) { kitRepository.BizApprovalTaskEnrichInfo(ctx, items) })
}

/** 获取数量 */
func (s *BizApprovalTaskService) GetBizApprovalTaskCount(ctx context.Context, query kitRepository.BizApprovalTaskQuery) kitUtility.APIResult {
	return crudGetCount(ctx, kitRepository.BizApprovalTaskRepo(kitRepository.DBManager), query, "审批任务")
}

/** 分页查询 */
func (s *BizApprovalTaskService) GetBizApprovalTaskPage(ctx context.Context, query kitRepository.BizApprovalTaskQuery) kitUtility.APIResult {
	return crudGetPage(ctx, kitRepository.BizApprovalTaskRepo(kitRepository.DBManager), query, "审批任务",
		func(items []*kitRepository.BizApprovalTaskDto) { kitRepository.BizApprovalTaskEnrichInfo(ctx, items) })
}

/** 新增 */
func (s *BizApprovalTaskService) AddBizApprovalTask(ctx context.Context, dto kitRepository.BizApprovalTaskDto) kitUtility.APIResult {
	if dto.ApprovalId == "" {
		return fail("审批信息ID不能为空")
	}
	if dto.NodeId == "" {
		return fail("节点ID不能为空")
	}
	if dto.Approvaler == "" {
		return fail("审批人不能为空")
	}

	repo := kitRepository.BizApprovalTaskRepo(kitRepository.DBManager)
	if list, err := repo.GetList(ctx, kitRepository.BizApprovalTaskDto{ApprovalId: dto.ApprovalId, NodeId: dto.NodeId, Approvaler: dto.Approvaler}); err == nil && len(list) > 0 {
		return fail("该审批信息下同一节点同一审批人的任务已存在，不能重复添加")
	}

	task := kitMapper.MapperSingle[kitRepository.BizApprovalTaskDto, *kitRepository.BizApprovalTask](dto)
	task.Operator = CurrentUserInfo.Id
	if err := repo.Add(ctx, task); err != nil {
		return fail("新增审批任务失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "新增成功", Data: kitMapper.MapperSingle[*kitRepository.BizApprovalTask, kitRepository.BizApprovalTaskDto](task)}
}

/** 编辑 */
func (s *BizApprovalTaskService) EditBizApprovalTask(ctx context.Context, dto kitRepository.BizApprovalTaskDto) kitUtility.APIResult {
	if dto.Id == "" {
		return fail("任务ID不能为空")
	}

	repo := kitRepository.BizApprovalTaskRepo(kitRepository.DBManager)
	oldTask, err := repo.GetSingle(ctx, kitRepository.BizApprovalTaskDto{Id: dto.Id})
	if err != nil {
		if err == kitRepository.ErrRecordNotFound {
			return fail("未查询到该审批任务")
		}
		return fail("查询审批任务失败：" + err.Error())
	}

	if dto.ApprovalStatus == 0 {
		dto.ApprovalStatus = oldTask.ApprovalStatus
	}
	if dto.TaskStatus == 0 {
		dto.TaskStatus = oldTask.TaskStatus
	}
	if dto.TaskDoneTime == "" {
		dto.TaskDoneTime = oldTask.TaskDoneTime
	}
	if dto.Operator == "" {
		dto.Operator = oldTask.Operator
	}

	if dto.ApprovalId != oldTask.ApprovalId || dto.NodeId != oldTask.NodeId || dto.Approvaler != oldTask.Approvaler {
		if list, err := repo.GetList(ctx, kitRepository.BizApprovalTaskDto{ApprovalId: dto.ApprovalId, NodeId: dto.NodeId, Approvaler: dto.Approvaler}); err == nil && len(list) > 0 {
			return fail("该审批信息下同一节点同一审批人的任务已存在，不能重复添加")
		}
	}

	task := kitMapper.MapperSingle[kitRepository.BizApprovalTaskDto, *kitRepository.BizApprovalTask](dto)
	if err := repo.Edit(ctx, task); err != nil {
		return fail("编辑审批任务失败：" + err.Error())
	}
	return kitUtility.APIResult{Code: 1, Message: "编辑成功", Data: kitMapper.MapperSingle[*kitRepository.BizApprovalTask, kitRepository.BizApprovalTaskDto](task)}
}

/** 删除（软删除）*/
func (s *BizApprovalTaskService) RemoveBizApprovalTask(ctx context.Context, id string) kitUtility.APIResult {
	return crudRemove(ctx, kitRepository.BizApprovalTaskRepo(kitRepository.DBManager), id, "审批任务")
}

/** 批量删除（软删除）*/
func (s *BizApprovalTaskService) BatchRemoveBizApprovalTask(ctx context.Context, ids []string) kitUtility.APIResult {
	return crudBatchRemove(ctx, kitRepository.BizApprovalTaskRepo(kitRepository.DBManager), ids, "审批任务")
}

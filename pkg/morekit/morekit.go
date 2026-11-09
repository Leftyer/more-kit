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
	"strings"
	"time"
	"uuid"

	"gitee.com/Leftyer/more-kit/internal/kitdate"
	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitdevice"
	"gitee.com/Leftyer/more-kit/internal/kitencoding"
	"gitee.com/Leftyer/more-kit/internal/kitencryption"
	"gitee.com/Leftyer/more-kit/internal/kitexcel"
	"gitee.com/Leftyer/more-kit/internal/kitexport"
	"gitee.com/Leftyer/more-kit/internal/kitfile"
	"gitee.com/Leftyer/more-kit/internal/kitgrpc"
	"gitee.com/Leftyer/more-kit/internal/kitlang"
	"gitee.com/Leftyer/more-kit/internal/kitllm"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitnetwork"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitsnapshot"
	"gitee.com/Leftyer/more-kit/internal/kittemplate"
	"gitee.com/Leftyer/more-kit/internal/kittextedit"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
	"gitee.com/Leftyer/more-kit/internal/kityaml"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shirou/gopsutil/host"
	excelize "github.com/xuri/excelize/v2"
	"google.golang.org/grpc"
)

type (
	/** Duration 支持 YAML 时长字符串与纳秒整数 */
	Duration = kityaml.Duration

	/* Entity-APIResult by:Leftyer dt:2025-11-01 */
	APIResult = kitutility.APIResult

	/* Entity-BaseIdEntity by:Leftyer dt:2025-11-01 */
	BaseIdEntity = kitutility.BaseIdEntity

	/* Entity-BasePageEntity by:Leftyer dt:2025-11-01 */
	BasePageEntity = kitutility.BasePageEntity

	/* Entity-BaseEntity by:Leftyer dt:2025-11-01 */
	BaseEntity = kitutility.BaseEntity

	/* Entity-PageResult by:Leftyer dt:2025-11-01 */
	PageResult[T any] = kitutility.PageResult[T]
)

/*---------------  Device Area ---------------*/

/* Device-GetInfo by:Leftyer dt:2025-11-01 */
func DeviceGetInfo() *host.InfoStat {
	return kitdevice.GetDeviceInfo()
}

/* Device-GetId by:Leftyer dt:2025-11-01 */
func DeviceGetId() string {
	return kitdevice.GetDeviceId()
}

/* Device-GetName by:Leftyer dt:2025-11-01 */
func DeviceGetName() string {
	return kitdevice.GetDeviceName()
}

/* Device-GetBootTime by:Leftyer dt:2025-11-01 */
func DeviceGetBootTime() string {
	return kitdevice.GetBootTime().Format("2006-01-02 15:04:05")
}

/* Device-GetBIOSUUID by:Leftyer dt:2025-11-01 */
func DeviceGetBIOSUUID() string {
	return kitdevice.GetBIOSUUID()
}

/* Device-GetCPUName by:Leftyer dt:2025-11-01 */
func DeviceGetCPUName() string {
	return kitdevice.GetCPUName()
}

/* Device-GetCPUCores by:Leftyer dt:2025-11-01 */
func DeviceGetCPUCores() int {
	return kitdevice.GetCPUCores()
}

/* Device-GetMemoryGB by:Leftyer dt:2025-11-01 */
func DeviceGetMemoryGB() float64 {
	return kitdevice.GetMemoryGB()
}

/* Device-GetDiskTotalGB by:Leftyer dt:2025-11-01 */
func DeviceGetDiskTotalGB() float64 {
	return kitdevice.GetDiskTotalGB()
}

/* Device-GetIPList by:Leftyer dt:2025-11-01 */
func DeviceGetIPList() []string {
	return kitdevice.GetIPList()
}

/* Device-GetMACList by:Leftyer dt:2025-11-01 */
func DeviceGetMACList() []string {
	return kitdevice.GetMACList()
}

/* Device-GetDefaultIP by:Leftyer dt:2025-11-01 */
func DeviceGetDefaultIP() string {
	return kitdevice.GetDefaultIP()
}

/* Process-Start by:Leftyer dt:2025-11-01 */
func ProcessStart(exePath string, args []string, workDir string) error {
	return kitdevice.StartProcess(exePath, args, workDir)
}

/*---------------  LLM Area ---------------*/

type (
	/** LLMMessage 跨 Provider 的对话消息 */
	LLMMessage = kitllm.Message
	/** LLMToolCall 模型返回的一次工具调用 */
	LLMToolCall = kitllm.ToolCall
	/** LLMFunctionCall 工具函数名与原始参数 */
	LLMFunctionCall = kitllm.FunctionCall
	/** LLMTool 可提供给模型的工具声明 */
	LLMTool = kitllm.Tool
	/** LLMToolFunction 工具函数签名与 JSON Schema */
	LLMToolFunction = kitllm.ToolFunction
	/** LLMTokenUsage 实际或估算的 Token 用量 */
	LLMTokenUsage = kitllm.TokenUsage
	/** LLMChatResult 聚合后的非流式对话结果 */
	LLMChatResult = kitllm.ChatResult
	/** LLMFrame 不包含宿主任务 ID 的通用流式帧 */
	LLMFrame = kitllm.Frame
	/** LLMModelEntry 模型路由与默认补全配置 */
	LLMModelEntry = kitllm.ModelEntry
	/** LLMCompletionOptions 模型默认补全参数 */
	LLMCompletionOptions = kitllm.CompletionOptions
	/** LLMModelCapabilities 模型能力声明 */
	LLMModelCapabilities = kitllm.ModelCapabilities
	/** LLMResolver 角色到模型的内存路由 */
	LLMResolver = kitllm.Resolver
	/** LLMResolvedModel 指定角色的完整模型配置 */
	LLMResolvedModel = kitllm.ResolvedModel
	/** LLMOllamaStatus Ollama 安装与服务状态 */
	LLMOllamaStatus = kitllm.OllamaStatus
	/** LLMOllamaLoadedModel 已加载模型的内存占用 */
	LLMOllamaLoadedModel = kitllm.OllamaLoadedModel
	/** LLMOnlineModelsResult 线上模型库分页结果 */
	LLMOnlineModelsResult = kitllm.OnlineModelsResult
	/** LLMPullProgress 模型拉取原始字节进度回调 */
	LLMPullProgress = kitllm.PullProgress
)

/** LLMChatStream 按 Provider 执行 Ollama NDJSON 或 OpenAI SSE 流式对话 */
func LLMChatStream(
	ctx context.Context,
	provider, baseURL, apiKey, model string,
	messages []LLMMessage,
	tools []LLMTool,
	format any,
	opts map[string]any,
	keepAlive string,
	onFrame func(LLMFrame) error,
) error {
	return kitllm.ChatStream(ctx, provider, baseURL, apiKey, model, messages, tools, format, opts, keepAlive, onFrame)
}

/** LLMChat 聚合完整回复并返回实际或估算的 Token 用量 */
func LLMChat(
	ctx context.Context,
	provider, baseURL, apiKey, model string,
	messages []LLMMessage,
	format any,
	opts map[string]any,
	keepAlive string,
) (LLMChatResult, error) {
	return kitllm.Chat(ctx, provider, baseURL, apiKey, model, messages, format, opts, keepAlive)
}

/** LLMListModels 查询 Ollama 或 OpenAI 兼容服务的模型名 */
func LLMListModels(ctx context.Context, provider, baseURL, apiKey string) ([]string, error) {
	return kitllm.ListModels(ctx, provider, baseURL, apiKey)
}

/** LLMNewResolver 装配角色路由并拒绝重复角色 */
func LLMNewResolver(_ context.Context, models []LLMModelEntry) (*LLMResolver, error) {
	return kitllm.NewResolver(context.Background(), models)
}

/** LLMCheckOllama 检测 Ollama 安装与 API 服务状态 */
func LLMCheckOllama(ctx context.Context, baseURL string) LLMOllamaStatus {
	return kitllm.CheckOllama(ctx, baseURL)
}

/** LLMInstallOllama 安装或启动 Ollama 后重新检测 */
func LLMInstallOllama(ctx context.Context, baseURL string) LLMOllamaStatus {
	return kitllm.InstallOllama(ctx, baseURL)
}

/** LLMValidateOllamaModel 验证模型可运行并在结束后卸载 */
func LLMValidateOllamaModel(ctx context.Context, baseURL, model string) error {
	return kitllm.ValidateOllamaModel(ctx, baseURL, model)
}

/** LLMListLoadedOllamaModels 查询当前已加载模型及资源占用 */
func LLMListLoadedOllamaModels(ctx context.Context, baseURL string) ([]LLMOllamaLoadedModel, error) {
	return kitllm.ListLoadedOllamaModels(ctx, baseURL)
}

/** LLMUnloadOllamaModel 从内存卸载模型但保留本地文件 */
func LLMUnloadOllamaModel(ctx context.Context, baseURL, model string) error {
	return kitllm.UnloadOllamaModel(ctx, baseURL, model)
}

/** LLMGetOnlineModels 查询 Ollama 官网模型及 Tag 分页 */
func LLMGetOnlineModels(ctx context.Context, keyword, sortBy string, page int) (*LLMOnlineModelsResult, error) {
	return kitllm.GetOnlineModels(ctx, keyword, sortBy, page)
}

/** LLMPullModel 拉取模型并上报原始字节进度 */
func LLMPullModel(ctx context.Context, baseURL, name string, onProgress LLMPullProgress) error {
	return kitllm.PullModel(ctx, baseURL, name, onProgress)
}

/** LLMDeleteModel 删除本地模型文件 */
func LLMDeleteModel(ctx context.Context, baseURL, name string) error {
	return kitllm.DeleteModel(ctx, baseURL, name)
}

/** LLMSetLogger 在宿主初始化时注入模型安装与验证日志 */
func LLMSetLogger(logger func(format string, args ...any)) {
	kitllm.SetLogger(logger)
}

/*---------------  Snapshot Area ---------------*/

type (
	/** SnapshotStore 通用键值状态快照契约 */
	SnapshotStore = kitsnapshot.Store
	/** SQLiteSnapshotStore 使用现有 SQLite 数据库保存状态快照 */
	SQLiteSnapshotStore = kitsnapshot.SQLiteStore
)

/** NewSQLiteSnapshotStore 初始化指定状态表，空表名使用 state_snapshots */
func NewSQLiteSnapshotStore(db DBer, table string) (*SQLiteSnapshotStore, error) {
	return kitsnapshot.NewSQLiteStore(db, table)
}

/** SnapshotLoadOrEmpty 读取快照，键不存在时返回空切片 */
func SnapshotLoadOrEmpty(store SnapshotStore, key string) ([]byte, error) {
	return kitsnapshot.LoadOrEmpty(store, key)
}

/*---------------  Export Area ---------------*/

type (
	/** ExportColumn 导出列与数据键映射 */
	ExportColumn = kitexport.ExportColumn
	/** ExportRequest 统一导出请求 */
	ExportRequest = kitexport.ExportRequest
	/** ExportResult 内存文件及其下载元数据 */
	ExportResult = kitexport.ExportResult
	/** ExportFormatInfo 可选导出格式描述 */
	ExportFormatInfo = kitexport.ExportFormatInfo
)

/** ExportFormats 返回前端可选的四种导出格式 */
func ExportFormats() APIResult {
	return kitexport.ExportFormats()
}

/** Export 按请求格式生成内存文件 */
func Export(req ExportRequest) APIResult {
	return kitexport.Export(req)
}

/** ExportAndSave 返回内存文件，或在 destPath 非空时写入磁盘 */
func ExportAndSave(req ExportRequest, destPath string) APIResult {
	return kitexport.ExportAndSave(req, destPath)
}

/*---------------  File Area ---------------*/

type (
	/* File-Config by:Leftyer dt:2025-11-01 */
	FileConfig = kitfile.FileConfig
	/* File-UploadResult by:Leftyer dt:2025-11-01 */
	UploadResult = kitfile.UploadResult
)

/* File-IsExist by:Leftyer dt:2025-11-01 */
func FileIsExist(path string) bool {
	return kitfile.IsFileExist(path)
}

/* File-Copy by:Leftyer dt:2025-11-01 */
func FileCopy(src, dst string) error {
	return kitfile.CopyFile(src, dst)
}

/* File-Read by:Leftyer dt:2025-11-01 */
func FileRead(filePath string) (string, error) {
	return kitfile.ReadFile(filePath)
}

/* File-ReadLarge by:Leftyer dt:2026-08-07 */
func FileReadLarge(path string) (string, error) {
	return kitfile.ReadLargeFile(path)
}

/* File-Write by:Leftyer dt:2025-11-01 */
func FileWrite(filePath string, content string, isAppend bool) error {
	return kitfile.WriteFile(filePath, content, isAppend)
}

/* File-ReadJson by:Leftyer dt:2025-11-01
 * Deprecated: 与 JsonRead 完全等价，请使用 JsonRead。 */
func FileReadJson[T any](path string) (*T, error) {
	return kitfile.ReadJSON[T](path)
}

/* File-WriteJson by:Leftyer dt:2025-11-01
 * Deprecated: 与 JsonWrite 完全等价，请使用 JsonWrite。 */
func FileWriteJson[T any](path string, obj T) error {
	return kitfile.WriteJSON(path, obj)
}

/* File-ReadGob by:Leftyer dt:2025-11-01
 * Deprecated: 与 GobRead 完全等价，请使用 GobRead。 */
func FileReadGob[T any](path string) (*T, error) {
	return kitfile.ReadGob[T](path)
}

/* File-WriteGob by:Leftyer dt:2025-11-01
 * Deprecated: 与 GobWrite 完全等价，请使用 GobWrite。 */
func FileWriteGob[T any](path string, v T) error {
	return kitfile.WriteGob(path, v)
}

/* Folder-IsExist by:Leftyer dt:2025-11-01 */
func FolderIsExist(path string, isClear int) bool {
	return kitfile.IsFolderExist(path, isClear)
}

/* Folder-Copy by:Leftyer dt:2025-11-01 */
func FolderCopy(src, dst string) error {
	return kitfile.CopyFolder(src, dst)
}

/* Folder-Clear by:Leftyer dt:2025-11-01 */
func FolderClear(path string) error {
	return kitfile.ClearFolder(path)
}

/* File-Upload by:Leftyer dt:2025-11-01
 * Deprecated: 固定使用 ./wwwroot/Uploads 根目录，请改用 FileUploadWithConfig 显式指定配置。 */
func FileUpload(subDir string, file *multipart.FileHeader) (*kitfile.UploadResult, error) {
	cfg := kitfile.FileConfig{
		UploadRoot: "./wwwroot/Uploads",
	}
	return kitfile.UploadFile(cfg, subDir, file)
}

/* File-UploadWithConfig by:Leftyer dt:2025-11-01 */
func FileUploadWithConfig(cfg kitfile.FileConfig, subDir string, file *multipart.FileHeader) (*kitfile.UploadResult, error) {
	return kitfile.UploadFile(cfg, subDir, file)
}

/* File-BuildFileName by:Leftyer dt:2025-11-01 */
func BuildFileName(ext string) string {
	return kitfile.BuildFileName(ext)
}

/* File-SafeName by:Leftyer dt:2026-09-21 */
func FileSafeName(name string) string {
	return kitfile.SafeFileName(name)
}

/* File-CopyBuffered by:Leftyer dt:2026-10-13 1MB缓冲流式复制 */
func FileCopyBuffered(src, dst string) error {
	return kitfile.CopyFileBuffered(src, dst)
}

/* File-Logger by:Leftyer dt:2026-10-13 创建追加写日志函数 */
func FileLogger(logPath string) func(format string, args ...any) {
	return kitfile.FileLogger(logPath)
}

/** FileWriteAtomic 原子替换项目文本文件并保留调用方指定权限 */
func FileWriteAtomic(path string, data []byte, mode os.FileMode) error {
	return kitfile.WriteAtomic(path, data, mode)
}

/** FileExists 判断路径是否为已存在的非目录文件 */
func FileExists(path string) bool {
	return kitfile.Exists(path)
}

/** FileIsTextFile 判断文件名是否属于允许修改的项目文本类型 */
func FileIsTextFile(name string) bool {
	return kitfile.IsTextFile(name)
}

/** FileReadProjectTextFile 读取项目内文本并执行越界、类型、大小和二进制校验 */
func FileReadProjectTextFile(root, target string, maxBytes int64) ([]byte, os.FileMode, string, error) {
	return kitfile.ReadProjectTextFile(root, target, maxBytes)
}

/** TextEdit 对外暴露结构化文本修改单 */
type TextEdit = kittextedit.Edit

/** TextEditParse 解析并校验 JSON 修改单 */
func TextEditParse(raw string) ([]TextEdit, error) {
	return kittextedit.Parse(raw)
}

/** TextEditApply 在内存中按顺序应用精确替换或幂等追加 */
func TextEditApply(data []byte, edits []TextEdit) (string, int, error) {
	return kittextedit.Apply(data, edits)
}

/** TextEditValidateAtPath 使用真实项目文件校验修改单是否可执行 */
func TextEditValidateAtPath(root, path, operation, raw string, maxBytes int64) error {
	return kittextedit.ValidateAtPath(root, path, operation, raw, maxBytes)
}

/** TextEditContainsPlaceholder 判断修改内容是否包含禁止执行的占位说明 */
func TextEditContainsPlaceholder(value string) bool {
	return kittextedit.ContainsPlaceholder(value)
}

/** LangFindGoCommand 按 PATH、GOROOT 和平台常见目录定位 Go */
func LangFindGoCommand() (string, error) {
	return kitlang.FindGoCommand()
}

/** LangGoInstallCandidates 返回当前平台的 Go 常见安装路径 */
func LangGoInstallCandidates(name string) []string {
	return kitlang.GoInstallCandidates(name)
}

/*---------------  Json Area ---------------*/

/* Json-Read by:Leftyer dt:2025-11-01 */
func JsonRead[T any](path string) (*T, error) {
	return kitfile.ReadJSON[T](path)
}

/* Json-Write by:Leftyer dt:2025-11-01 */
func JsonWrite[T any](path string, obj T) error {
	return kitfile.WriteJSON(path, obj)
}

/*---------------  Gob Area ---------------*/

/* Gob-Read by:Leftyer dt:2025-11-01 */
func GobRead[T any](path string) (*T, error) {
	return kitfile.ReadGob[T](path)
}

/* Gob-Write by:Leftyer dt:2025-11-01 */
func GobWrite[T any](path string, obj T) error {
	return kitfile.WriteGob(path, obj)
}

/*---------------  Date Area ---------------*/

/* Date-FormatDay by:Leftyer dt:2025-11-01 */
func DateFormatDay(d string) string {
	return kitdate.DateFormatDay(d)
}

/*---------------  Utility Area ---------------*/

/* AppData-Path by:Leftyer dt:2025-11-01 */
func AppDataPath(appName string) (string, error) {
	return kitutility.AppDataPath(appName)
}

/* Version-Compare by:Leftyer dt:2026-09-21 */
func VersionCompare(cur, latest string) int {
	return kitutility.CompareVersion(cur, latest)
}

/* Utility-ToString by:Leftyer dt:2026-10-13 任意值转字符串 */
func ToString(v any) string {
	return kitutility.ToString(v)
}

/* Utility-SqlQuote by:Leftyer dt:2026-10-13 SQL 值转义加引号 */
func SqlQuote(v any) string {
	return kitutility.SqlQuote(v)
}

/*---------------  Database Area ---------------*/

/* DataBase-type-difine by:Leftyer dt:2025-11-01 */
const (
	DBTypePostgreSQL = kitdb.DBTypePostgreSQL
	DBTypeSQLite     = kitdb.DBTypeSQLite
)

type (
	/* Database-DBConfig by:Leftyer dt:2025-11-19 */
	DBConfig = kitdb.DBConfig
	/* Database-DBer by:Leftyer dt:2025-11-19 */
	DBer = kitdb.DBer
)

/* Database-Core by:Leftyer dt:2025-11-01 */
func DBCore(acfg DBConfig) (DBer, error) {
	return kitdb.DBCore(acfg)
}

/* Database-LogSql by:Leftyer dt:2026-09-21 */
func DBLogSql(sql string, args ...any) string {
	return kitdb.LogSql(sql, args...)
}

/* Database-Placeholders by:Leftyer dt:2026-10-13 */
func DBPlaceholders(n int) string {
	return kitdb.Placeholders(n)
}

/* Database-SortedValues by:Leftyer dt:2026-10-13 */
func DBSortedValues(data map[string]any) ([]string, []any) {
	return kitdb.SortedValues(data)
}

/* Database-ColumnType by:Leftyer dt:2026-10-13 */
func DBColumnType(value any) string {
	return kitdb.ColumnType(value)
}

/** DBSetLogger 注入初始化 SQL 的失败日志 */
func DBSetLogger(fn func(format string, args ...any)) {
	kitdb.SetLogger(fn)
}

/** DBExecSQL 执行单条初始化 SQL，失败时记录 tag 日志 */
func DBExecSQL(ctx context.Context, db DBer, tag string, query string, args ...any) error {
	return kitdb.ExecSQL(ctx, db, tag, query, args...)
}

/** DBExecAll 顺序执行初始化 SQL，遇错即停 */
func DBExecAll(ctx context.Context, db DBer, tag string, queries ...string) error {
	return kitdb.ExecAll(ctx, db, tag, queries...)
}

/*---------------  Repository Area ---------------*/

type (
	/* Repository-IBaseRepository by:Leftyer dt:2026-10-13 */
	IBaseRepository[T any, DTO any] = kitrepository.IBaseRepository[T, DTO]
	/* Repository-BaseRepository by:Leftyer dt:2026-10-13 */
	BaseRepository[T any, DTO any] = kitrepository.BaseRepository[T, DTO]
	/* Repository-WhereBuilder by:Leftyer dt:2026-10-13 */
	WhereBuilder[DTO any] = kitrepository.WhereBuilder[DTO]
)

var (
	/* Repository-ErrRecordNotFound by:Leftyer dt:2026-10-13 */
	ErrRecordNotFound = kitrepository.ErrRecordNotFound
	/* Repository-ErrEmptyList by:Leftyer dt:2026-10-13 */
	ErrEmptyList = kitrepository.ErrEmptyList
	/* Repository-ErrInvalidID by:Leftyer dt:2026-10-13 */
	ErrInvalidID = kitrepository.ErrInvalidID
	/* Repository-ErrEntityBase by:Leftyer dt:2026-10-13 */
	ErrEntityBase = kitrepository.ErrEntityBase
	/* Repository-ErrSqlEmpty by:Leftyer dt:2026-10-13 */
	ErrSqlEmpty = kitrepository.ErrSqlEmpty
)

/* Repository-BaseRepo by:Leftyer dt:2026-10-13 */
func BaseRepo[T any, DTO any](db DBer, tableName string, builder WhereBuilder[DTO]) *BaseRepository[T, DTO] {
	return kitrepository.BaseRepo[T](db, tableName, builder)
}

/* Repository-SetLogger by:Leftyer dt:2026-10-13 */
func RepositorySetLogger(fn func(format string, args ...any)) {
	kitrepository.Logger = fn
}

/* Repository-BuildWhere by:Leftyer dt:2026-10-13 */
func BuildWhere(id string, idIn []string, beginCTime string, endCTime string, sb *strings.Builder) []any {
	return kitrepository.BuildWhere(id, idIn, beginCTime, endCTime, sb)
}

/*---------------  Template Area ---------------*/

/* Template-TmplConfig by:Leftyer dt:2025-11-19 */
type TmplConfig = kittemplate.TmplConfig

/* Template-TplLoad by:Leftyer dt:2025-11-01 */
func TplLoad(cfg TmplConfig) error {
	return kittemplate.LoadTpl(cfg)
}

/*---------------  Network Area ---------------*/

/* Network-IsPortActivate by:Leftyer dt:2025-11-21 */
func NetworkIsPortActivate(port int) bool {
	return kitnetwork.IsPortActivate(port)
}

/* Network-GetFreePort by:Leftyer dt:2025-11-21 */
func NetworkGetFreePort() int {
	return kitnetwork.GetFreePort()
}

/*---------------  Encryption Area ---------------*/

/* Encryption-Md5 by:Leftyer dt:2025-11-01 */
func EncMd5(plaintext string) string {
	return kitencryption.Md5Str(plaintext)
}

/* Encryption-Sha1 by:Leftyer dt:2025-11-01 */
func EncSha1(plaintext string) string {
	return kitencryption.Sha1Str(plaintext)
}

/* Encryption-Sha256 by:Leftyer dt:2025-11-01 */
func EncSha256(plaintext string) string {
	return kitencryption.Sha256Str(plaintext)
}

/* Encryption-Sha512 by:Leftyer dt:2025-11-01 */
func EncSha512(plaintext string) string {
	return kitencryption.Sha512Str(plaintext)
}

/* Encryption-HmacSha256 by:Leftyer dt:2025-11-01 */
func EncHmacSha256(plaintext, key string) string {
	return kitencryption.HmacSha256Str(plaintext, key)
}

/* Encryption-HmacSha512 by:Leftyer dt:2025-11-01 */
func EncHmacSha512(plaintext, key string) string {
	return kitencryption.HmacSha512Str(plaintext, key)
}

/* Encryption-AesGcmEncrypt by:Leftyer dt:2025-11-01 */
func EncAesGcmEncrypt(plaintext, key string) (string, error) {
	return kitencryption.AesGcmEncrypt(plaintext, key)
}

/* Encryption-AesGcmDecrypt by:Leftyer dt:2025-11-01 */
func EncAesGcmDecrypt(ciphertext, key string) (string, error) {
	return kitencryption.AesGcmDecrypt(ciphertext, key)
}

/* Encryption-AesCbcEncrypt by:Leftyer dt:2025-11-01 */
func EncAesCbcEncrypt(plaintext, key string) (string, error) {
	return kitencryption.AesCbcEncrypt(plaintext, key)
}

/* Encryption-AesCbcDecrypt by:Leftyer dt:2025-11-01 */
func EncAesCbcDecrypt(ciphertext, key string) (string, error) {
	return kitencryption.AesCbcDecrypt(ciphertext, key)
}

/* Encryption-DesEncrypt by:Leftyer dt:2025-11-01 */
func EncDesEncrypt(plaintext, key string) (string, error) {
	return kitencryption.DesEncrypt(plaintext, key)
}

/* Encryption-DesDecrypt by:Leftyer dt:2025-11-01 */
func EncDesDecrypt(ciphertext, key string) (string, error) {
	return kitencryption.DesDecrypt(ciphertext, key)
}

/* Encryption-Base64Encode by:Leftyer dt:2025-11-01 */
func EncBase64Encode(plaintext string) string {
	return kitencryption.Base64Encode(plaintext)
}

/* Encryption-Base64Decode by:Leftyer dt:2025-11-01 */
func EncBase64Decode(ciphertext string) (string, error) {
	return kitencryption.Base64Decode(ciphertext)
}

/* Encryption-Base64UrlEncode by:Leftyer dt:2025-11-01 */
func EncBase64URLEncode(plaintext string) string {
	return kitencryption.Base64URLEncode(plaintext)
}

/* Encryption-Base64UrlDecode by:Leftyer dt:2025-11-01 */
func EncBase64URLDecode(ciphertext string) (string, error) {
	return kitencryption.Base64URLDecode(ciphertext)
}

/* Encryption-RsaGenerateKey by:Leftyer dt:2025-11-01 */
func EncRsaGenerateKey(bits int) (priKey, pubKey string, err error) {
	return kitencryption.RsaGenerateKey(bits)
}

/* Encryption-RsaEncrypt by:Leftyer dt:2025-11-01 */
func EncRsaEncrypt(plaintext, pubKey string) (string, error) {
	return kitencryption.RsaEncrypt(plaintext, pubKey)
}

/* Encryption-RsaDecrypt by:Leftyer dt:2025-11-01 */
func EncRsaDecrypt(ciphertext, priKey string) (string, error) {
	return kitencryption.RsaDecrypt(ciphertext, priKey)
}

/* Encryption-RsaSign by:Leftyer dt:2025-11-01 */
func EncRsaSign(data, priKey string) (string, error) {
	return kitencryption.RsaSign(data, priKey)
}

/* Encryption-RsaVerify by:Leftyer dt:2025-11-01 */
func EncRsaVerify(data, sign, pubKey string) error {
	return kitencryption.RsaVerify(data, sign, pubKey)
}

/* Encryption-UrlEncode by:Leftyer dt:2025-11-01 */
func EncUrlEncode(plaintext string) string {
	return kitencryption.UrlEncode(plaintext)
}

/* Encryption-UrlDecode by:Leftyer dt:2025-11-01 */
func EncUrlDecode(ciphertext string) (string, error) {
	return kitencryption.UrlDecode(ciphertext)
}

/* Encryption-Argon2idHash by:Leftyer dt:2025-11-01 */
func EncArgon2idHash(password string) (string, error) {
	return kitencryption.Argon2idHash(password)
}

/* Encryption-Argon2idVerify by:Leftyer dt:2025-11-01 */
func EncArgon2idVerify(password, encodedHash string) (bool, error) {
	return kitencryption.Argon2idVerify(password, encodedHash)
}

/* Encryption-BcryptHash by:Leftyer dt:2025-11-01 */
func EncBcryptHash(password string) (string, error) {
	return kitencryption.BcryptHash(password)
}

/* Encryption-BcryptVerify by:Leftyer dt:2025-11-01 */
func EncBcryptVerify(password, hash string) bool {
	return kitencryption.BcryptVerify(password, hash)
}

/*---------------  Encoding Area ---------------*/

/* Encoding-DecodeText by:Leftyer dt:2026-09-21 */
func DecodeText(raw []byte) (string, error) {
	return kitencoding.DecodeText(raw)
}

/* Encoding-EncodeGBK by:Leftyer dt:2026-09-21 */
func EncodeGBK(s string) ([]byte, error) {
	return kitencoding.EncodeGBK(s)
}

/*---------------  Mapper Area ---------------*/
/** MapperSingle 单对象转换 by:Leftyer dt:2026-08-06 */
func MapperSingle[Src any, Dst any](src Src) Dst {
	return kitmapper.MapperSingle[Src, Dst](src)
}

/** MapperBatch 切片批量转换 by:Leftyer dt:2026-08-06 */
func MapperBatch[Src any, Dst any](src []Src) []Dst {
	return kitmapper.MapperBatch[Src, Dst](src)
}

/*---------------  Excel Area ---------------*/

/* Excel-NewFile by:Leftyer dt:2026-10-13 */
func ExcelNewFile(sheet string, header []any) *excelize.File {
	return kitexcel.NewFile(sheet, header)
}

/* Excel-SetColWidth by:Leftyer dt:2026-10-13 */
func ExcelSetColWidth(f *excelize.File, sheet string, col, width int) {
	kitexcel.SetColWidth(f, sheet, col, width)
}

/* Excel-SetRow by:Leftyer dt:2026-10-13 */
func ExcelSetRow(f *excelize.File, sheet string, row int, vals []any) error {
	return kitexcel.SetRow(f, sheet, row, vals)
}

/* Excel-WriteBytes by:Leftyer dt:2026-10-13 */
func ExcelWriteBytes(f *excelize.File) ([]byte, error) {
	return kitexcel.WriteBytes(f)
}

/* Excel-Build by:Leftyer dt:2026-10-13 */
func ExcelBuild(sheet string, header []any, rows [][]any, widths []int) ([]byte, error) {
	return kitexcel.Build(sheet, header, rows, widths)
}

/*---------------  GRPC Area ---------------*/

/* GRPC-CallOptions by:Leftyer dt:2026-10-13 */
func GrpcCallOptions(maxMsgSize int) []grpc.CallOption {
	return kitgrpc.CallOptions(maxMsgSize)
}

/* GRPC-NewClient by:Leftyer dt:2026-10-13 */
func GrpcNewClient(target string, maxMsgSize int) (*grpc.ClientConn, error) {
	return kitgrpc.NewClient(target, maxMsgSize)
}

/* GRPC-NewServer by:Leftyer dt:2026-10-13 */
func GrpcNewServer() *grpc.Server {
	return kitgrpc.NewServer()
}

/*---------------  Manager / Model Area ---------------*/
/*
 * Host-side Facade: bridges app bootstrap -> kitRepository internals.
 * This is the ONLY surface imported by main/cmd; repo internals stay unexported.
 * by:Leftyer dt:2026-10-14
 */

/* Inject sqlite-backed DBManager into the kitRepository package (singleton wiring) by:Leftyer dt:2026-10-14 */
func SetDBManager(db DBer) { kitrepository.SetDBManager(db) }

/* Inject postgresql-backed DBManager (dual-dialect support; see kitRepositoryState.go) by:Leftyer dt:2026-10-14 */
func SetPGDBManager(db DBer) { kitrepository.SetPGDBManager(db) }

/* SetCurrentUserInfo: mutate global login context（状态存于 kitrepository）. WARNING: not goroutine-safe across tenants. by:Leftyer dt:2026-10-14 */
func SetCurrentUserInfo(u *SysUserQuery) { kitrepository.SetCurrentUserInfo(u) }

/* GetCurrentUserInfo: read current operator snapshot (fed into SysLog audit trail + EnrichInfo) by:Leftyer dt:2026-10-14 */
func GetCurrentUserInfo() *SysUserQuery { return kitrepository.GetCurrentUserInfo() }

/* ColumnMeta: type-alias re-export so host packages need not import kitRepository directly by:Leftyer dt:2026-10-14 */
type ColumnMeta = kitrepository.ColumnMeta

/* SetCategoryColumnMap: runtime injection of adjacency-list column defs (drives SysCategory dynamic queries) by:Leftyer dt:2026-10-14 */
func SetCategoryColumnMap(m map[string][]ColumnMeta) { kitrepository.CategoryColumnMap = m }

/*---------------  Sys Domain Type Exports ---------------*/
/*
 * Re-export surface for IAM domain types.
 * All declarations are type aliases (=), not new structs; memory layout lives in kitrepository.
 * by:Leftyer dt:2026-10-14
 */
type (
	SysAction           = kitrepository.SysAction
	SysActionDto        = kitrepository.SysActionDto
	SysActionQuery      = kitrepository.SysActionQuery
	SysCategory         = kitrepository.SysCategory
	SysCategoryDto      = kitrepository.SysCategoryDto
	SysCategoryQuery    = kitrepository.SysCategoryQuery
	SysDict             = kitrepository.SysDict
	SysDictDto          = kitrepository.SysDictDto
	SysDictQuery        = kitrepository.SysDictQuery
	SysLog              = kitrepository.SysLog
	SysLogDto           = kitrepository.SysLogDto
	SysLogQuery         = kitrepository.SysLogQuery
	SysOrg              = kitrepository.SysOrg
	SysOrgDto           = kitrepository.SysOrgDto
	SysOrgQuery         = kitrepository.SysOrgQuery
	SysRole             = kitrepository.SysRole
	SysRoleDto          = kitrepository.SysRoleDto
	SysRoleQuery        = kitrepository.SysRoleQuery
	SysRolePermis       = kitrepository.SysRolePermis
	SysRolePermisDto    = kitrepository.SysRolePermisDto
	SysRolePermisQuery  = kitrepository.SysRolePermisQuery
	SysUser             = kitrepository.SysUser
	SysUserDto          = kitrepository.SysUserDto
	SysUserQuery        = kitrepository.SysUserQuery
	SysUserOrgRole      = kitrepository.SysUserOrgRole
	SysUserOrgRoleDto   = kitrepository.SysUserOrgRoleDto
	SysUserOrgRoleQuery = kitrepository.SysUserOrgRoleQuery
)

/*---------------  BizApproval Domain Type Exports ---------------*/
/*
 * Re-export surface for approval workflow types.
 * Gated by EnableApproval=false at bootstrap; tables may be absent in lite deployments.
 * by:Leftyer dt:2026-10-14
 */
type (
	BizApproval              = kitrepository.BizApproval
	BizApprovalDto           = kitrepository.BizApprovalDto
	BizApprovalQuery         = kitrepository.BizApprovalQuery
	BizApprovalFlow          = kitrepository.BizApprovalFlow
	BizApprovalFlowDto       = kitrepository.BizApprovalFlowDto
	BizApprovalFlowQuery     = kitrepository.BizApprovalFlowQuery
	BizApprovalFlowNode      = kitrepository.BizApprovalFlowNode
	BizApprovalFlowNodeDto   = kitrepository.BizApprovalFlowNodeDto
	BizApprovalFlowNodeQuery = kitrepository.BizApprovalFlowNodeQuery
	BizApprovalRecord        = kitrepository.BizApprovalRecord
	BizApprovalRecordDto     = kitrepository.BizApprovalRecordDto
	BizApprovalRecordQuery   = kitrepository.BizApprovalRecordQuery
	BizApprovalTask          = kitrepository.BizApprovalTask
	BizApprovalTaskDto       = kitrepository.BizApprovalTaskDto
	BizApprovalTaskQuery     = kitrepository.BizApprovalTaskQuery
)

/*---------------  Runtime Configuration (injected by host bootstrap) ---------------*/
/*
 * Mutate ONLY at startup. Not per-request safe.
 * by:Leftyer dt:2026-10-14
 */
var (
	CachePath      string
	Version        = "v1.0.0"
	IsOnline       = false
	EnableShare    = true
	EnableApproval = false
)

/* Default manager logger uses stdlib log.Printf. Overridden via SetManagerLogger. by:Leftyer dt:2026-10-14 */
var Logger = log.Printf

/* Set cache root directory consumed by AppDataPath resolution by:Leftyer dt:2026-10-14 */
func SetCachePath(p string) { CachePath = p }

/* Set application semver; compared against sys_dict value in CheckLatestVersion by:Leftyer dt:2026-10-14 */
func SetVersion(v string) { Version = v }

/* Gate network calls including CheckLatestVersion. Offline mode returns early. by:Leftyer dt:2026-10-14 */
func SetIsOnline(b bool) { IsOnline = b }

/* Toggle domain features. Approval=false means BizApproval tables are not required. by:Leftyer dt:2026-10-14 */
func SetFeatureFlags(share, approval bool) { EnableShare, EnableApproval = share, approval }

/* Swap the wire logger. Chinese business log strings are preserved as-is downstream. by:Leftyer dt:2026-10-14 */
func SetManagerLogger(fn func(format string, args ...any)) { Logger = fn }

/*---------------  Version Upgrade Check ---------------*/

/*
 * CheckLatestVersion queries sys_dict over PG (not sqlite).
 * IsOnline=false short-circuits without network access.
 * Spelling 'LASTESTVERSION' matches the live DB row (missing T); do not rename in code.
 * by:Leftyer dt:2026-10-14
 */
func CheckLatestVersion(ctx context.Context, currentVersion string) (latestVersion string, hasUpdate bool, err error) {
	if !IsOnline {
		return "", false, fmt.Errorf("离线")
	}
	sysDictRepo := kitrepository.SysDictRepo(kitrepository.PGDBManager)
	dto := kitrepository.SysDictDto{Dickey: "LASTESTVERSION"}

	config, err := sysDictRepo.GetSingle(ctx, dto)
	if err != nil {
		Logger(fmt.Sprintf("[CheckLatestVersion] 配置查询失败: %v", err))
		return "", false, err
	}

	latestVersion = config.DicVal
	hasUpdate = kitutility.CompareVersion(currentVersion, latestVersion) < 0

	return latestVersion, hasUpdate, nil
}

/* manager.go : base generic manager (host-facing service layer, sits above Facade+Export Surface) by:Leftyer dt:2026-10-14 */
/* 登录上下文 CurrentUserInfo 已下沉至 kitrepository（crud.go），通过 Set/GetCurrentUserInfo 访问 dt:2026-10-15 */

/* GlobalService : stateless wrapper exposing HTTP-callable ops. Singleton constructed by ManGlobalService. by:Leftyer dt:2026-10-14 */
type GlobalService struct{}

/* ManGlobalService : constructor for the global service singleton by:Leftyer dt:2026-10-14 */
func ManGlobalService() *GlobalService {
	return &GlobalService{}
}

/* GetCachePath : read runtime CachePath (feeds AppDataPath resolution) by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetCachePath(ctx context.Context) kitutility.APIResult {
	return kitutility.APIResult{Code: 1, Message: "获取成功", Data: CachePath}
}

/* GetSysInfo : offline-guard -> reads sys_dict(PRODUCTNAME) over PG. by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetSysInfo(ctx context.Context) kitutility.APIResult {
	if !IsOnline {
		return kitutility.APIResult{Code: 0, Message: "离线"}
	}
	dict, err := kitrepository.SysDictRepo(kitrepository.PGDBManager).GetSingle(ctx, kitrepository.SysDictDto{Dickey: "PRODUCTNAME"})
	if err != nil {
		Logger(fmt.Sprintf("[GetSysInfo] 配置查询失败: %v", err))
		return fail("获取系统信息失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "获取成功", Data: map[string]any{"currentVersion": Version, "productName": dict.DicVal}}
}

/* GetFeatureFlags : surface runtime toggles (EnableShare / EnableApproval) by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetFeatureFlags(ctx context.Context) kitutility.APIResult {
	return kitutility.APIResult{Code: 1, Message: "获取成功", Data: map[string]any{
		"enableShare":    EnableShare,
		"enableApproval": EnableApproval,
	}}
}

/* CheckLatestVersion : delegate to version-check fn; wraps result in APIResult by:Leftyer dt:2026-10-14 */
func (s *GlobalService) CheckLatestVersion(ctx context.Context) kitutility.APIResult {
	latestVersion, hasUpdate, err := CheckLatestVersion(ctx, Version)
	if err != nil {
		return fail("检查新版本失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "检查成功", Data: map[string]any{"currentVersion": Version, "latestVersion": latestVersion, "hasUpdate": hasUpdate}}
}

/* SyncCurrentUserInfo :
 * 1) re-fetch user from sqlite-DBManager (NOT PG)
 * 2) hydrate Roles/Orgs/Names via cross-repo map (UOR legacy)
 * 3) MUTATE global kitrepository.CurrentUserInfo (audit trail source + EnrichInfo feed)
 * by:Leftyer dt:2026-10-14 */
func (s *GlobalService) SyncCurrentUserInfo(ctx context.Context, model kitrepository.SysUserQuery) kitutility.APIResult {
	if model.Id == "" {
		return kitutility.APIResult{Code: 0, Message: "同步失败"}
	}
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](model)
	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		user = kitmapper.MapperSingle[kitrepository.SysUserDto, *kitrepository.SysUser](dto)
	}
	result := kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserQuery](user)
	result.Roles, result.Orgs, result.RoleNames, result.OrgNames = getUserRelevantInfo(ctx, user.Id)
	result.OrgList = getOrgListByUserId(ctx, user.Id)
	kitrepository.CurrentUserInfo = &result
	return kitutility.APIResult{Code: 1, Message: "同步成功", Data: result}
}

/* fail : shorthand error APIResult (Code:0 convention) by:Leftyer dt:2026-10-14 */
func fail(message string) kitutility.APIResult {
	return kitutility.APIResult{Code: 0, Message: message}
}

/* --- SysLog severity shims (level: 1=Debug,2=Info,3=Warn,4=Error) --- by:Leftyer dt:2026-10-14 */
func LogDebug(ctx context.Context, msg string, logType int, title ...string) {
	Log(ctx, msg, 1, logType, title...)
}
func LogInfo(ctx context.Context, msg string, logType int, title ...string) {
	Log(ctx, msg, 2, logType, title...)
}
func LogWarn(ctx context.Context, msg string, logType int, title ...string) {
	Log(ctx, msg, 3, logType, title...)
}
func LogError(ctx context.Context, msg string, logType int, title ...string) {
	Log(ctx, msg, 4, logType, title...)
}

/* Log : canonical audit-log writer. Title truncates to 32 runes if no explicit title. Routes to ManSysLogService().AddSysLog. by:Leftyer dt:2026-10-14 */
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
	ManSysLogService().AddSysLog(ctx, kitrepository.SysLogDto{LogTitle: t, LogLevel: lv, LogType: lt, LogDescription: msg})
}

/* isRoot : checks role-code membership. Codeset: super_admin / admin / root. Queries sqlite (DBManager, not PG). by:Leftyer dt:2026-10-14 */
func isRoot(ctx context.Context, roleIds []string) bool {
	if len(roleIds) <= 0 {
		return false
	}
	list, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRoleDto{IdIn: roleIds})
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

/* --- Dynamic Category CRUD (workspace = 工区 isolation predicate) --- by:Leftyer dt:2026-10-14 */

/* GetList : adjacency-list driven generic list. workspace non-empty => 工区 filter. by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetList(ctx context.Context, tag string, page, pageSize int, keyword, workspace string) kitutility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	return kitrepository.GetCategoryDataList(ctx, tag, page, pageSize, keyword, workspace)
}

/* Add : workspace recorded as ownership marker by:Leftyer dt:2026-10-14 */
func (s *GlobalService) Add(ctx context.Context, tag string, data map[string]any, workspace string) kitutility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if len(data) == 0 {
		return fail("数据不能为空")
	}
	return kitrepository.AddCategoryData(ctx, tag, data, workspace)
}

/* Import : file-path driven bulk load by:Leftyer dt:2026-10-14 */
func (s *GlobalService) Import(ctx context.Context, tag, filePath, workspace string) kitutility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if filePath == "" {
		return fail("导入文件不能为空")
	}
	return kitrepository.ImportCategoryData(ctx, tag, filePath, workspace)
}

/* Edit : workspace non-empty restricts mutation to own 工区 by:Leftyer dt:2026-10-14 */
func (s *GlobalService) Edit(ctx context.Context, tag, id string, data map[string]any, workspace string) kitutility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if id == "" {
		return fail("ID 不能为空")
	}
	if len(data) == 0 {
		return fail("数据不能为空")
	}
	return kitrepository.EditCategoryData(ctx, tag, id, data, workspace)
}

/* Remove : supports single+batch. workspace non-empty = 工区 scoped delete by:Leftyer dt:2026-10-14 */
func (s *GlobalService) Remove(ctx context.Context, tag string, ids []string, workspace string) kitutility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if len(ids) == 0 {
		return fail("ID 列表不能为空")
	}
	return kitrepository.RemoveCategoryData(ctx, tag, ids, workspace)
}

/* GetColumns : serves frontend table schema from CategoryColumnMap (injected at bootstrap) by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetColumns(ctx context.Context, tag string) kitutility.APIResult {
	cols, ok := kitrepository.CategoryColumnMap[tag]
	if !ok {
		return fail("未知的 category tag")
	}
	return kitutility.APIResult{Code: 1, Message: "ok", Data: map[string]any{"columns": cols}}
}

/* ---------------- managerPublic.go : exported helpers for host app delegation ---------------- by:Leftyer dt:2026-10-14 */

/* Fail : exported alias of internal fail() by:Leftyer dt:2026-10-14 */
func Fail(message string) kitutility.APIResult { return fail(message) }

/* CrudGetSingle : public wrapper delegating to kitrepository.CrudGetSingle by:Leftyer dt:2026-10-14 */
func CrudGetSingle[T any, D any, Q any](ctx context.Context, repo kitrepository.IBaseRepository[T, D], query Q, name string, post ...func([]*D)) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, repo, query, name, post...)
}

/* CrudGetList : public wrapper (sortField/sortType pass-through) by:Leftyer dt:2026-10-14 */
func CrudGetList[T any, D any, Q any](ctx context.Context, repo kitrepository.IBaseRepository[T, D], query Q, name, sortField, sortType string, post ...func([]*D)) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, repo, query, name, sortField, sortType, post...)
}

/* CrudGetCount : public wrapper by:Leftyer dt:2026-10-14 */
func CrudGetCount[T any, D any, Q any](ctx context.Context, repo kitrepository.IBaseRepository[T, D], query Q, name string) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, repo, query, name)
}

/* CrudGetPage : public wrapper by:Leftyer dt:2026-10-14 */
func CrudGetPage[T any, D any, Q any](ctx context.Context, repo kitrepository.IBaseRepository[T, D], query Q, name string, post ...func([]*D)) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, repo, query, name, post...)
}

/* CrudRemove : public wrapper by:Leftyer dt:2026-10-14 */
func CrudRemove[T any, D any](ctx context.Context, repo kitrepository.IBaseRepository[T, D], id, name string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, repo, id, name)
}

/* CrudBatchRemove : public wrapper by:Leftyer dt:2026-10-14 */
func CrudBatchRemove[T any, D any](ctx context.Context, repo kitrepository.IBaseRepository[T, D], ids []string, name string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, repo, ids, name)
}

/*
 * GetSysDictValue: bootstrap-time KV read. Caller MUST pass explicit db (sqlite or PG).
 * Lives here so host main.go does not need to import kitRepository directly.
 * by:Leftyer dt:2026-10-14
 */
func GetSysDictValue(ctx context.Context, db DBer, key string) (string, error) {
	config, err := kitrepository.SysDictRepo(db).GetSingle(ctx, kitrepository.SysDictDto{Dickey: key})
	if err != nil {
		return "", err
	}
	return config.DicVal, nil
}

/* GetSysCategoryListByType: adjacency-list reader over sqlite DBManager by:Leftyer dt:2026-10-14 */
func GetSysCategoryListByType(ctx context.Context, categoryType int) ([]SysCategory, error) {
	list, err := kitrepository.SysCategoryRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysCategoryDto{CategoryType: categoryType})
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

/*
 * GetSysUserDtoMapByIds: cross-repo hydrate primitive.
 * This IS the draft enrichOperatorInfo finally materialized (see UOR EnrichInfo #18).
 * Returns id->dto map consumed by SyncCurrentUserInfo / Log audit trail.
 * by:Leftyer dt:2026-10-14
 */
func GetSysUserDtoMapByIds(ctx context.Context, ids []string) (map[string]SysUserDto, error) {
	users, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserDto{IdIn: ids})
	if err != nil {
		return nil, err
	}
	m := make(map[string]SysUserDto, len(users))
	for _, u := range users {
		m[u.Id] = kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserDto](u)
	}
	return m, nil
}

/* service_sys.go : IAM operator lifecycle (login/pwd/avatar/hydrate). Runtime auth root. by:Leftyer dt:2026-10-14 */

/* SysService : IAM domain service wrapper by:Leftyer dt:2026-10-14 */
type SysService struct{}

/* ManSysService : constructor (called by ManSysLogService chain + Log hot-path) by:Leftyer dt:2026-10-14 */
func ManSysService() *SysService { return &SysService{} }

/*
 * LoginAsync:
 * 1) account resolution over sqlite DBManager (AccountNo/Phone/WkNo triad)
 * 2) BcryptVerify, IsActive sentinel, CleanSysUserPwd (pwd-sanitization)
 * 3) hydrate Roles/Orgs via getUserRelevantInfo + getOrgListByUserId
 * 4) MUTATE kitrepository.CurrentUserInfo (this IS the login-context writer)
 * 5) audit trail via LogInfo
 * NOTE: LastLoginTime is in-memory only; DB column is dead (see v1.1 backlog)
 * by:Leftyer dt:2026-10-14
 */
func (s *SysService) LoginAsync(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	if query.AccountNo == "" && query.Phone == "" && query.WkNo == "" {
		return fail("账号不能为空")
	}
	if query.AccountPwd == "" {
		return fail("密码不能为空")
	}

	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("账号或密码错误")
		}
		return fail("登录失败：" + err.Error())
	}
	if !kitencryption.BcryptVerify(query.AccountPwd, user.AccountPwd) {
		return fail("账号或密码错误")
	}
	if user.IsActive != 1 {
		return fail("账号已被禁用")
	}

	kitrepository.CleanSysUserPwd(user)
	result := kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserQuery](user)
	now := time.Now().Format("2006-01-02 15:04:05")
	result.LastLoginTime = now
	result.Roles, result.Orgs, result.RoleNames, result.OrgNames = getUserRelevantInfo(ctx, user.Id)
	result.OrgList = getOrgListByUserId(ctx, result.Id)
	kitrepository.CurrentUserInfo = &result

	LogInfo(ctx, fmt.Sprintf("⌈%s⌋登录成功-%s", result.AccountNo, result.LastLoginTime), 1, "登录日志")
	return kitutility.APIResult{Code: 1, Message: "登录成功", Data: result}
}

/* UpPwd : oldPwd verify -> BcryptHash -> Edit. Audit logged. by:Leftyer dt:2026-10-14 */
func (s *SysService) UpPwd(ctx context.Context, userId, oldPwd, newPwd string) kitutility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	if oldPwd == "" {
		return fail("原密码不能为空")
	}
	if newPwd == "" {
		return fail("新密码不能为空")
	}

	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: userId})
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("用户不存在")
		}
		return fail("查询用户失败：" + err.Error())
	}
	if !kitencryption.BcryptVerify(oldPwd, user.AccountPwd) {
		return fail("原密码错误")
	}
	hash, err := kitencryption.BcryptHash(newPwd)
	if err != nil {
		return fail("密码加密失败：" + err.Error())
	}
	user.AccountPwd = hash
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Edit(ctx, user); err != nil {
		return fail("修改密码失败：" + err.Error())
	}

	LogInfo(ctx, fmt.Sprintf("⌈%s⌋修改密码成功", user.AccountNo), 2, "操作日志")
	return kitutility.APIResult{Code: 1, Message: "密码修改成功"}
}

/* UpAvatar : writes to CachePath/Avatar, updates user.Avatar DB field. by:Leftyer dt:2026-10-14 */
func (s *SysService) UpAvatar(ctx context.Context, userId string, fileData []byte, ext string) kitutility.APIResult {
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

	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: userId})
	if err != nil {
		return fail("查询用户失败：" + err.Error())
	}
	user.Avatar = "/Avatar/" + filename
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Edit(ctx, user); err != nil {
		return fail("更新头像失败：" + err.Error())
	}

	LogInfo(ctx, fmt.Sprintf("⌈%s⌋修改头像成功", user.AccountNo), 2, "操作日志")
	return kitutility.APIResult{Code: 1, Message: "头像修改成功", Data: user.Avatar}
}

/* GetAvatar : path-traversal guard via '..' reject. base64-data-uri response. by:Leftyer dt:2026-10-14 */
func (s *SysService) GetAvatar(ctx context.Context, filename string) kitutility.APIResult {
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
	return kitutility.APIResult{Code: 1, Data: fmt.Sprintf("data:%s;base64,%s", mime, base64.StdEncoding.EncodeToString(data))}
}

/* GetUserOrgList : public wrapper around private getOrgListByUserId by:Leftyer dt:2026-10-14 */
func (s *SysService) GetUserOrgList(ctx context.Context, userId string) kitutility.APIResult {
	result := getOrgListByUserId(ctx, userId)
	if len(result) == 0 {
		return fail("暂无数据")
	}
	return kitutility.APIResult{Code: 1, Message: "用户组织获取成功", Data: result}
}

/*
 * getOrgListByUserId (unexported):
 * UORRepo -> MapperBatch -> SysUserOrgRoleEnrichInfo (2nd real EnrichInfo impl)
 * de-dupe via orgMap[id]. Feeds SyncCurrentUserInfo.OrgList.
 * by:Leftyer dt:2026-10-14
 */
func getOrgListByUserId(ctx context.Context, userId string) []kitrepository.SysOrgDto {
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil || len(list) == 0 {
		return nil
	}
	dtoList := kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, *kitrepository.SysUserOrgRoleDto](list)
	kitrepository.SysUserOrgRoleEnrichInfo(ctx, dtoList)

	orgMap := make(map[string]kitrepository.SysOrgDto)
	for _, v := range dtoList {
		if v.OrgInfo.Id != "" {
			orgMap[v.OrgInfo.Id] = v.OrgInfo
		}
	}
	orgList := make([]kitrepository.SysOrgDto, 0, len(orgMap))
	for _, org := range orgMap {
		orgList = append(orgList, org)
	}
	return orgList
}

/*
 * getUserRelevantInfo (unexported):
 * THE enrichOperatorInfo draft, finally materialized. 4-string-slice return.
 * Drives LoginAsync + SyncCurrentUserInfo hydration.
 * by:Leftyer dt:2026-10-14
 */
func getUserRelevantInfo(ctx context.Context, userId string) (roles, orgs, roleNames, orgNames []string) {
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil || len(list) == 0 {
		return
	}
	dtoList := kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, *kitrepository.SysUserOrgRoleDto](list)
	kitrepository.SysUserOrgRoleEnrichInfo(ctx, dtoList)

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

/*
 * getMenuIdsByRoleIds (unexported):
 * RBAC matrix reader. Joins sys_role_permis + sys_category(type 2,3).
 * NOTE: sys_menu repo absent (v1.1); cats are stand-in until then.
 * Seen-set de-dupe. All sqlite.
 * by:Leftyer dt:2026-10-14
 */
func getMenuIdsByRoleIds(ctx context.Context, roleIds []string) []string {
	if len(roleIds) == 0 {
		return []string{}
	}
	perms, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRolePermisDto{RoleIdIn: roleIds})
	if err != nil {
		Logger(fmt.Sprintf("[getMenuIdsByRoleIds] 查权限失败: %v", err))
		return []string{}
	}
	cats, _ := kitrepository.SysCategoryRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysCategoryDto{CategoryTypeIn: []int{2, 3}})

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

/* service_sys_action.go : IAM action/permission-bit domain service (bitmask + group aggregation) by:Leftyer dt:2026-10-14 */

/* SysActionService : action-bit service wrapper by:Leftyer dt:2026-10-14 */
type SysActionService struct{}

/* ManSysActionService : constructor by:Leftyer dt:2026-10-14 */
func ManSysActionService() *SysActionService { return &SysActionService{} }

/* GetSysActionSingle : delegates to generic crudGetSingle by:Leftyer dt:2026-10-14 */
func (s *SysActionService) GetSysActionSingle(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, "操作")
}

/* GetSysActionList : default sortorder asc (legacy colname, no underscore). by:Leftyer dt:2026-10-14 */
func (s *SysActionService) GetSysActionList(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, "操作", "sortorder", "asc")
}

/* GetSysActionCount : total-only by:Leftyer dt:2026-10-14 */
func (s *SysActionService) GetSysActionCount(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, "操作")
}

/* GetSysActionPage : paged action list by:Leftyer dt:2026-10-14 */
func (s *SysActionService) GetSysActionPage(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, "操作")
}

/*
 * GetSysActionGrouped: (ResourceType,GroupType) composite key aggregation.
 * SortField raw SQL literal 'grouptype,sortorder' (legacy colnames, do not rename).
 * This is the ONLY non-generic list shape in Action domain.
 * by:Leftyer dt:2026-10-14
 */
func (s *SysActionService) GetSysActionGrouped(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysActionQuery, kitrepository.SysActionDto](query)
	dto.SortField = `grouptype,sortorder`
	dto.SortType = `asc`
	list, err := kitrepository.SysActionRepo(kitrepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail("获取操作列表失败：" + err.Error())
	}
	all := kitmapper.MapperBatch[*kitrepository.SysAction, kitrepository.SysActionDto](list)
	type groupItem struct {
		ResourceType int                          `json:"resourceType"`
		GroupType    int                          `json:"groupType"`
		Items        []kitrepository.SysActionDto `json:"items"`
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
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: groups}
}

/*
 * AddSysAction:
 * uniqueness scope = (ActCode, ResourceType, GroupType).
 * BitFlag auto-walk: 1<<n via item.BitFlag*2. SortOrder auto-increment.
 * NOTE: bitmath lives in service layer, NOT in repo. Requires go1.21 for max().
 * by:Leftyer dt:2026-10-14
 */
func (s *SysActionService) AddSysAction(ctx context.Context, dto kitrepository.SysActionDto) kitutility.APIResult {
	if dto.ActCode == "" {
		return fail("操作编码不能为空")
	}
	if dto.ActName == "" {
		return fail("操作名称不能为空")
	}
	repo := kitrepository.SysActionRepo(kitrepository.DBManager)

	/* dup-check under same resource+group */
	if list, err := repo.GetList(ctx, kitrepository.SysActionDto{ActCode: dto.ActCode, ResourceType: dto.ResourceType, GroupType: dto.GroupType}); err == nil && len(list) > 0 {
		return fail("同资源类型及同分组下，操作编码已存在，不能重复添加")
	}

	/* auto calc bitFlag and sortOrder */
	dto.BitFlag, dto.SortOrder = 1, 1
	if list, err := repo.GetList(ctx, kitrepository.SysActionDto{GroupType: dto.GroupType, ResourceType: dto.ResourceType}); err == nil {
		for _, item := range list {
			dto.BitFlag = max(dto.BitFlag, item.BitFlag*2)
			dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
		}
	}

	act := kitmapper.MapperSingle[kitrepository.SysActionDto, *kitrepository.SysAction](dto)
	if err := repo.Add(ctx, act); err != nil {
		return fail("新增操作失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.SysAction, kitrepository.SysActionDto](act)}
}

/* EditSysAction: zero-value fill from oldAct; re-check uniqueness only if key dims changed by:Leftyer dt:2026-10-14 */
func (s *SysActionService) EditSysAction(ctx context.Context, dto kitrepository.SysActionDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("操作ID不能为空")
	}
	if dto.ActCode == "" {
		return fail("操作编码不能为空")
	}
	if dto.ActName == "" {
		return fail("操作名称不能为空")
	}
	repo := kitrepository.SysActionRepo(kitrepository.DBManager)

	oldAct, err := repo.GetSingle(ctx, kitrepository.SysActionDto{Id: dto.Id})
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该操作")
		}
		return fail("查询操作失败：" + err.Error())
	}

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

	if dto.ActCode != oldAct.ActCode || dto.ResourceType != oldAct.ResourceType || dto.GroupType != oldAct.GroupType {
		if list, err := repo.GetList(ctx, kitrepository.SysActionDto{ActCode: dto.ActCode, ResourceType: dto.ResourceType, GroupType: dto.GroupType}); err == nil && len(list) > 0 {
			return fail("同资源类型及同分组下，操作编码已存在，不能重复")
		}
	}

	act := kitmapper.MapperSingle[kitrepository.SysActionDto, *kitrepository.SysAction](dto)
	if err := repo.Edit(ctx, act); err != nil {
		return fail("编辑操作失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.SysAction, kitrepository.SysActionDto](act)}
}

/* RemoveSysAction : soft-delete by:Leftyer dt:2026-10-14 */
func (s *SysActionService) RemoveSysAction(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), id, "操作")
}

/* BatchRemoveSysAction : soft-delete batch by:Leftyer dt:2026-10-14 */
func (s *SysActionService) BatchRemoveSysAction(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), ids, "操作")
}

/* ========================== service_sys_category.go : adjacency-list + RBAC gate ========================== by:Leftyer dt:2026-10-14 */

/* SysCategoryService : category/adjacency-tree service by:Leftyer dt:2026-10-14 */
type SysCategoryService struct{}

/* ManSysCategoryService : constructor by:Leftyer dt:2026-10-14 */
func ManSysCategoryService() *SysCategoryService { return &SysCategoryService{} }

/* GetSysCategorySingle : generic single by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) GetSysCategorySingle(ctx context.Context, query kitrepository.SysCategoryQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysCategoryRepo(kitrepository.DBManager), query, "分类")
}

/*
 * GetSysCategoryList: GLOBAL RBAC GATE.
 * Non-root: IdIn = getMenuIdsByRoleIds(ctx, query.Roles).
 * Root (admin/root) bypasses menu filter entirely.
 * Sort literal 'categorytype,sortorder' (legacy colname, do not rename).
 * by:Leftyer dt:2026-10-14
 */
func (s *SysCategoryService) GetSysCategoryList(ctx context.Context, query kitrepository.SysCategoryQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysCategoryQuery, kitrepository.SysCategoryDto](query)
	dto.SortField = `categorytype,sortorder`
	dto.SortType = `asc`
	if len(query.Roles) > 0 && !isRoot(ctx, query.Roles) {
		dto.IdIn = getMenuIdsByRoleIds(ctx, query.Roles)
	}
	list, err := kitrepository.SysCategoryRepo(kitrepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail("获取分类列表失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: kitmapper.MapperBatch[*kitrepository.SysCategory, kitrepository.SysCategoryDto](list)}
}

/* GetSysCategoryCount by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) GetSysCategoryCount(ctx context.Context, query kitrepository.SysCategoryQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysCategoryRepo(kitrepository.DBManager), query, "分类")
}

/* GetSysCategoryPage by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) GetSysCategoryPage(ctx context.Context, query kitrepository.SysCategoryQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysCategoryRepo(kitrepository.DBManager), query, "分类")
}

/* AddSysCategory: parent-existence check + (Tag,CategoryType) uniqueness by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) AddSysCategory(ctx context.Context, dto kitrepository.SysCategoryDto) kitutility.APIResult {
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
	repo := kitrepository.SysCategoryRepo(kitrepository.DBManager)

	if dto.ParentId != "" {
		if _, err := repo.GetSingle(ctx, kitrepository.SysCategoryDto{Id: dto.ParentId}); err != nil {
			if err == kitrepository.ErrRecordNotFound {
				return fail("父级分类不存在")
			}
			return fail("查询父级分类失败：" + err.Error())
		}
	}

	tagQuery := kitrepository.SysCategoryDto{Tag: dto.Tag}
	if dto.CategoryType > 0 {
		tagQuery.CategoryType = dto.CategoryType
	}
	if list, err := repo.GetList(ctx, tagQuery); err != nil {
		return fail("校验标识失败：" + err.Error())
	} else if len(list) > 0 {
		return fail("标识Tag已存在，请更换后重试")
	}

	cate := kitmapper.MapperSingle[kitrepository.SysCategoryDto, *kitrepository.SysCategory](dto)
	if err := repo.Add(ctx, cate); err != nil {
		return fail("新增分类失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.SysCategory, kitrepository.SysCategoryDto](cate)}
}

/* EditSysCategory: cycle-reference guard + tag-uniqueness re-check excluding self by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) EditSysCategory(ctx context.Context, dto kitrepository.SysCategoryDto) kitutility.APIResult {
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
	repo := kitrepository.SysCategoryRepo(kitrepository.DBManager)

	oldCate, err := repo.GetSingle(ctx, kitrepository.SysCategoryDto{Id: dto.Id})
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该分类")
		}
		return fail("查询分类失败：" + err.Error())
	}

	/* cycle-reference walk: reject child becoming ancestor of itself */
	if dto.ParentId != "" {
		if dto.ParentId == dto.Id {
			return fail("父级分类不能选择自己")
		}
		current := dto.ParentId
		for current != "" {
			parent, err := repo.GetSingle(ctx, kitrepository.SysCategoryDto{Id: current})
			if err != nil || parent == nil {
				break
			}
			if parent.ParentId == dto.Id {
				return fail("不能将父级设置为自己的子分类，避免循环引用")
			}
			current = parent.ParentId
		}
	}

	/* tag uniqueness only if key dims actually changed */
	if dto.Tag != oldCate.Tag || dto.CategoryType != oldCate.CategoryType {
		tagQuery := kitrepository.SysCategoryDto{Tag: dto.Tag}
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

	cate := kitmapper.MapperSingle[kitrepository.SysCategoryDto, *kitrepository.SysCategory](dto)
	if err := repo.Edit(ctx, cate); err != nil {
		return fail("编辑分类失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.SysCategory, kitrepository.SysCategoryDto](cate)}
}

/* RemoveSysCategory: reject if any child nodes exist (ParentId probe) by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) RemoveSysCategory(ctx context.Context, id string) kitutility.APIResult {
	if id == "" {
		return fail("分类ID不能为空")
	}
	repo := kitrepository.SysCategoryRepo(kitrepository.DBManager)
	if list, err := repo.GetList(ctx, kitrepository.SysCategoryDto{ParentId: id}); err != nil {
		return fail("检查子分类失败：" + err.Error())
	} else if len(list) > 0 {
		return fail("该分类下存在子分类，无法删除")
	}
	if err := repo.Remove(ctx, id); err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该分类")
		}
		return fail("删除分类失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "删除成功"}
}

/* BatchRemoveSysCategory: child-probe loop per id before batch soft-delete by:Leftyer dt:2026-10-14 */
func (s *SysCategoryService) BatchRemoveSysCategory(ctx context.Context, ids []string) kitutility.APIResult {
	if len(ids) <= 0 {
		return fail("分类ID列表不能为空")
	}
	repo := kitrepository.SysCategoryRepo(kitrepository.DBManager)
	for _, id := range ids {
		if list, err := repo.GetList(ctx, kitrepository.SysCategoryDto{ParentId: id}); err != nil {
			return fail("检查子分类失败：" + err.Error())
		} else if len(list) > 0 {
			return fail("分类 " + id + " 下存在子分类，无法删除")
		}
	}
	if err := repo.BatchRemove(ctx, ids); err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到符合条件的分类")
		}
		if err == kitrepository.ErrEmptyList {
			return fail("ID列表为空")
		}
		return fail("批量删除分类失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "批量删除成功"}
}

/* ========================== service_sys_dict.go : flat-KV (LIVE: LASTESTVERSION, PRODUCTNAME) ========================== by:Leftyer dt:2026-10-14 */

/* SysDictService : system dictionary KV service by:Leftyer dt:2026-10-14 */
type SysDictService struct{}

/* ManSysDictService : constructor by:Leftyer dt:2026-10-14 */
func ManSysDictService() *SysDictService { return &SysDictService{} }

/* GetSysDictSingle by:Leftyer dt:2026-10-14 */
func (s *SysDictService) GetSysDictSingle(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, "字典")
}

/* GetSysDictList : sortorder asc by:Leftyer dt:2026-10-14 */
func (s *SysDictService) GetSysDictList(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, "字典", "sortorder", "asc")
}

/* GetSysDictCount by:Leftyer dt:2026-10-14 */
func (s *SysDictService) GetSysDictCount(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, "字典")
}

/* GetSysDictPage by:Leftyer dt:2026-10-14 */
func (s *SysDictService) GetSysDictPage(ctx context.Context, query kitrepository.SysDictQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), query, "字典")
}

/*
 * AddSysDict:
 * uniqueness scope = (Dickey, DicType). Auto SortOrder = max+1.
 * NOTE: do NOT rename LASTESTVERSION spelling anywhere in code (bootstrap contract).
 * by:Leftyer dt:2026-10-14
 */
func (s *SysDictService) AddSysDict(ctx context.Context, dto kitrepository.SysDictDto) kitutility.APIResult {
	if dto.Dickey == "" {
		return fail("字典键Dickey不能为空")
	}
	if dto.DicVal == "" {
		return fail("字典值DicVal不能为空")
	}
	repo := kitrepository.SysDictRepo(kitrepository.DBManager)

	if list, err := repo.GetList(ctx, kitrepository.SysDictDto{Dickey: dto.Dickey, DicType: dto.DicType}); err == nil && len(list) > 0 {
		return fail("同类型下字典键已存在，不能重复添加")
	}

	dto.SortOrder = 1
	if list, err := repo.GetList(ctx, kitrepository.SysDictDto{DicType: dto.DicType}); err == nil {
		for _, item := range list {
			dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
		}
	}

	dict := kitmapper.MapperSingle[kitrepository.SysDictDto, *kitrepository.SysDict](dto)
	if err := repo.Add(ctx, dict); err != nil {
		return fail("新增字典失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.SysDict, kitrepository.SysDictDto](dict)}
}

/* EditSysDict: zero-fill DicType/SortOrder from oldDict; re-dup only on dim change by:Leftyer dt:2026-10-14 */
func (s *SysDictService) EditSysDict(ctx context.Context, dto kitrepository.SysDictDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("字典ID不能为空")
	}
	if dto.Dickey == "" {
		return fail("字典键Dickey不能为空")
	}
	if dto.DicVal == "" {
		return fail("字典值DicVal不能为空")
	}
	repo := kitrepository.SysDictRepo(kitrepository.DBManager)

	oldDict, err := repo.GetSingle(ctx, kitrepository.SysDictDto{Id: dto.Id})
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该字典")
		}
		return fail("查询字典失败：" + err.Error())
	}

	if dto.DicType == 0 {
		dto.DicType = oldDict.DicType
	}
	if dto.SortOrder == 0 {
		dto.SortOrder = oldDict.SortOrder
	}

	if dto.Dickey != oldDict.Dickey || dto.DicType != oldDict.DicType {
		if list, err := repo.GetList(ctx, kitrepository.SysDictDto{Dickey: dto.Dickey, DicType: dto.DicType}); err == nil && len(list) > 0 {
			return fail("同类型下字典键已存在，不能重复")
		}
	}

	dict := kitmapper.MapperSingle[kitrepository.SysDictDto, *kitrepository.SysDict](dto)
	if err := repo.Edit(ctx, dict); err != nil {
		return fail("编辑字典失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.SysDict, kitrepository.SysDictDto](dict)}
}

/* RemoveSysDict by:Leftyer dt:2026-10-14 */
func (s *SysDictService) RemoveSysDict(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), id, "字典")
}

/* BatchRemoveSysDict by:Leftyer dt:2026-10-14 */
func (s *SysDictService) BatchRemoveSysDict(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.SysDictRepo(kitrepository.DBManager), ids, "字典")
}

/* service_sys_log.go : system manager - operation audit log by:Leftyer dt:2026-10-14 */

/* SysLogService : audit log service wrapper by:Leftyer dt:2026-10-14 */
type SysLogService struct{}

/* ManSysLogService : constructor by:Leftyer dt:2026-10-14 */
func ManSysLogService() *SysLogService {
	return &SysLogService{}
}

/* GetSysLogSingle : single query with post-hook SysLogEnrichInfo by:Leftyer dt:2026-10-14 */
func (s *SysLogService) GetSysLogSingle(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, "日志",
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/* GetSysLogList : full list with enrich by:Leftyer dt:2026-10-14 */
func (s *SysLogService) GetSysLogList(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, "日志", "", "",
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/* GetSysLogCount : count only by:Leftyer dt:2026-10-14 */
func (s *SysLogService) GetSysLogCount(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, "日志")
}

/* GetSysLogPage : paged with enrich by:Leftyer dt:2026-10-14 */
func (s *SysLogService) GetSysLogPage(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, "日志",
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/* AddSysLog : Operator auto-stamped from kitrepository.CurrentUserInfo.Id by:Leftyer dt:2026-10-14 */
func (s *SysLogService) AddSysLog(ctx context.Context, dto kitrepository.SysLogDto) kitutility.APIResult {
	if dto.LogTitle == "" {
		return fail("日志标题不能为空")
	}
	dto.Operator = kitrepository.CurrentUserInfo.Id
	log := kitmapper.MapperSingle[kitrepository.SysLogDto, *kitrepository.SysLog](dto)
	if err := kitrepository.SysLogRepo(kitrepository.DBManager).Add(ctx, log); err != nil {
		return fail("新增日志失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.SysLog, kitrepository.SysLogDto](log)}
}

/* EditSysLog : admin backfill path, logs normally immutable by:Leftyer dt:2026-10-14 */
func (s *SysLogService) EditSysLog(ctx context.Context, dto kitrepository.SysLogDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("日志ID不能为空")
	}
	if _, err := kitrepository.SysLogRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysLogDto{Id: dto.Id}); err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该日志")
		}
		return fail("查询日志失败：" + err.Error())
	}
	updateLog := kitmapper.MapperSingle[kitrepository.SysLogDto, *kitrepository.SysLog](dto)
	if err := kitrepository.SysLogRepo(kitrepository.DBManager).Edit(ctx, updateLog); err != nil {
		return fail("编辑日志失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.SysLog, kitrepository.SysLogDto](updateLog)}
}

/* RemoveSysLog : soft delete by:Leftyer dt:2026-10-14 */
func (s *SysLogService) RemoveSysLog(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), id, "日志")
}

/* BatchRemoveSysLog : soft delete batch by:Leftyer dt:2026-10-14 */
func (s *SysLogService) BatchRemoveSysLog(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), ids, "日志")
}

/* ========================== service_sys_org.go : org adjacency tree ========================== by:Leftyer dt:2026-10-14 */

/* SysOrgService : org domain service by:Leftyer dt:2026-10-14 */
type SysOrgService struct{}

/* ManSysOrgService : constructor by:Leftyer dt:2026-10-14 */
func ManSysOrgService() *SysOrgService {
	return &SysOrgService{}
}

/* GetSysOrgSingle by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) GetSysOrgSingle(ctx context.Context, query kitrepository.SysOrgQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysOrgRepo(kitrepository.DBManager), query, "组织")
}

/* GetSysOrgList : sortorder asc (legacy colname) by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) GetSysOrgList(ctx context.Context, query kitrepository.SysOrgQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.SysOrgRepo(kitrepository.DBManager), query, "组织", "sortorder", "asc")
}

/* GetSysOrgCount by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) GetSysOrgCount(ctx context.Context, query kitrepository.SysOrgQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysOrgRepo(kitrepository.DBManager), query, "组织")
}

/* GetSysOrgPage by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) GetSysOrgPage(ctx context.Context, query kitrepository.SysOrgQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysOrgRepo(kitrepository.DBManager), query, "组织")
}

/* AddSysOrg : OrgCode uniqueness + parent exist + auto SortOrder by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) AddSysOrg(ctx context.Context, dto kitrepository.SysOrgDto) kitutility.APIResult {
	if dto.OrgCode == "" {
		return fail("组织编码不能为空")
	}
	if dto.OrgName == "" {
		return fail("组织名称不能为空")
	}
	if dto.SortOrder < 0 {
		return fail("排序号不能小于0")
	}

	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)

	if list, err := repo.GetList(ctx, kitrepository.SysOrgDto{OrgCode: dto.OrgCode}); err == nil && len(list) > 0 {
		return fail("组织编码已存在，不能重复添加")
	}

	if dto.ParentId != "" {
		if _, err := repo.GetSingle(ctx, kitrepository.SysOrgDto{Id: dto.ParentId}); err != nil {
			if err == kitrepository.ErrRecordNotFound {
				return fail("父级组织不存在")
			}
			return fail("查询父级组织失败：" + err.Error())
		}
	}

	if dto.SortOrder == 0 {
		if list, err := repo.GetList(ctx, kitrepository.SysOrgDto{ParentId: dto.ParentId}); err == nil && len(list) > 0 {
			maxSort := 0
			for _, item := range list {
				if item.SortOrder > maxSort {
					maxSort = item.SortOrder
				}
			}
			dto.SortOrder = maxSort + 1
		}
	}

	org := kitmapper.MapperSingle[kitrepository.SysOrgDto, *kitrepository.SysOrg](dto)
	if err := repo.Add(ctx, org); err != nil {
		return fail("新增组织失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.SysOrg, kitrepository.SysOrgDto](org)}
}

/* EditSysOrg : cycle guard with visited set + OrgCode re-dup by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) EditSysOrg(ctx context.Context, dto kitrepository.SysOrgDto) kitutility.APIResult {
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

	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)

	oldOrg, err := repo.GetSingle(ctx, kitrepository.SysOrgDto{Id: dto.Id})
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该组织")
		}
		return fail("查询组织失败：" + err.Error())
	}

	if dto.ParentId != "" && dto.ParentId == dto.Id {
		return fail("父级组织不能选择自己")
	}

	if dto.ParentId != "" {
		current, err := repo.GetSingle(ctx, kitrepository.SysOrgDto{Id: dto.ParentId})
		if err != nil {
			if err == kitrepository.ErrRecordNotFound {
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
			if next, err := repo.GetSingle(ctx, kitrepository.SysOrgDto{Id: current.ParentId}); err == nil {
				current = next
			} else {
				break
			}
		}
	}

	if dto.OrgCode != oldOrg.OrgCode {
		if existing, err := repo.GetList(ctx, kitrepository.SysOrgDto{OrgCode: dto.OrgCode}); err == nil && len(existing) > 0 {
			return fail("组织编码已存在，不能重复")
		}
	}

	updateOrg := kitmapper.MapperSingle[kitrepository.SysOrgDto, *kitrepository.SysOrg](dto)
	if err := repo.Edit(ctx, updateOrg); err != nil {
		return fail("编辑组织失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.SysOrg, kitrepository.SysOrgDto](updateOrg)}
}

/* RemoveSysOrg : reject if children exist by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) RemoveSysOrg(ctx context.Context, id string) kitutility.APIResult {
	if id == "" {
		return fail("组织ID不能为空")
	}
	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)

	if children, err := repo.GetList(ctx, kitrepository.SysOrgDto{ParentId: id}); err != nil {
		return fail("检查子组织失败：" + err.Error())
	} else if len(children) > 0 {
		return fail("该组织下存在子组织，无法删除")
	}

	if err := repo.Remove(ctx, id); err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该组织")
		}
		return fail("删除组织失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "删除成功"}
}

/* BatchRemoveSysOrg : per-id child probe loop by:Leftyer dt:2026-10-14 */
func (s *SysOrgService) BatchRemoveSysOrg(ctx context.Context, ids []string) kitutility.APIResult {
	if len(ids) <= 0 {
		return fail("组织ID列表不能为空")
	}
	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)
	for _, id := range ids {
		if children, err := repo.GetList(ctx, kitrepository.SysOrgDto{ParentId: id}); err != nil {
			return fail("检查子组织失败：" + err.Error())
		} else if len(children) > 0 {
			return fail("组织 " + id + " 下存在子组织，无法删除")
		}
	}
	if err := repo.BatchRemove(ctx, ids); err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到符合条件的组织")
		}
		if err == kitrepository.ErrEmptyList {
			return fail("ID列表为空")
		}
		return fail("批量删除组织失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "批量删除成功"}
}

/* GetDescendantOrgIds : BFS tree walker, root inclusive by:Leftyer dt:2026-10-14 */
func GetDescendantOrgIds(ctx context.Context, rootOrgId string) ([]string, error) {
	var result []string
	queue := []string{rootOrgId}

	repo := kitrepository.SysOrgRepo(kitrepository.DBManager)
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		result = append(result, current)

		list, err := repo.GetList(ctx, kitrepository.SysOrgDto{ParentId: current})
		if err != nil {
			return nil, err
		}
		for _, org := range list {
			queue = append(queue, org.Id)
		}
	}
	return result, nil
}

/* ========================== service_sys_role.go : role + reserved guard ========================== by:Leftyer dt:2026-10-14 */

/* SysRoleService by:Leftyer dt:2026-10-14 */
type SysRoleService struct{}

/* ManSysRoleService : constructor by:Leftyer dt:2026-10-14 */
func ManSysRoleService() *SysRoleService {
	return &SysRoleService{}
}

/* GetSysRoleSingle by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) GetSysRoleSingle(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	role, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该角色")
		}
		return fail("查询角色失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: kitmapper.MapperSingle[*kitrepository.SysRole, kitrepository.SysRoleDto](role)}
}

/* GetSysRoleList by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) GetSysRoleList(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	dto.SortField = `sortorder`
	dto.SortType = `asc`
	list, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail("获取角色列表失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: kitmapper.MapperBatch[*kitrepository.SysRole, kitrepository.SysRoleDto](list)}
}

/* GetSysRoleCount by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) GetSysRoleCount(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	total, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetCount(ctx, dto)
	if err != nil {
		return fail("统计角色数量失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: total}
}

/* GetSysRolePage by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) GetSysRolePage(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	pageRes, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetPage(ctx, dto)
	if err != nil {
		return fail("分页查询角色失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: kitutility.PageResult[kitrepository.SysRoleDto]{List: kitmapper.MapperBatch[*kitrepository.SysRole, *kitrepository.SysRoleDto](pageRes.List), Total: pageRes.Total}}
}

/* AddSysRole by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) AddSysRole(ctx context.Context, dto kitrepository.SysRoleDto) kitutility.APIResult {
	if dto.RoleCode == "" {
		return fail("角色编码不能为空")
	}
	if dto.RoleName == "" {
		return fail("角色名称不能为空")
	}

	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)

	if list, err := repo.GetList(ctx, kitrepository.SysRoleDto{RoleCode: dto.RoleCode}); err == nil && len(list) > 0 {
		return fail("角色编码已存在，不能重复添加")
	}

	if list, err := repo.GetList(ctx, kitrepository.SysRoleDto{}); err == nil {
		maxSort := 0
		for _, item := range list {
			if item.SortOrder > maxSort {
				maxSort = item.SortOrder
			}
		}
		dto.SortOrder = maxSort + 1
	}

	role := kitmapper.MapperSingle[kitrepository.SysRoleDto, *kitrepository.SysRole](dto)
	if err := repo.Add(ctx, role); err != nil {
		return fail("新增角色失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.SysRole, kitrepository.SysRoleDto](role)}
}

/* EditSysRole by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) EditSysRole(ctx context.Context, dto kitrepository.SysRoleDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("角色ID不能为空")
	}
	if dto.RoleCode == "" {
		return fail("角色编码不能为空")
	}
	if dto.RoleName == "" {
		return fail("角色名称不能为空")
	}

	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)

	oldRole, err := repo.GetSingle(ctx, kitrepository.SysRoleDto{Id: dto.Id})
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该角色")
		}
		return fail("查询角色失败：" + err.Error())
	}

	if dto.RoleCode != oldRole.RoleCode {
		if list, err := repo.GetList(ctx, kitrepository.SysRoleDto{RoleCode: dto.RoleCode}); err == nil && len(list) > 0 {
			return fail("角色编码已存在，不能重复")
		}
	}

	if dto.SortOrder == 0 {
		dto.SortOrder = oldRole.SortOrder
	}

	updateRole := kitmapper.MapperSingle[kitrepository.SysRoleDto, *kitrepository.SysRole](dto)
	if err := repo.Edit(ctx, updateRole); err != nil {
		return fail("编辑角色失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.SysRole, kitrepository.SysRoleDto](updateRole)}
}

/* RemoveSysRole : reserved-role guard by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) RemoveSysRole(ctx context.Context, id string) kitutility.APIResult {
	if id == "" {
		return fail("角色ID不能为空")
	}
	if kitrepository.IgnoreRootsRole(id) {
		return fail("该角色为系统保留角色，禁止删除")
	}
	if err := kitrepository.SysRoleRepo(kitrepository.DBManager).Remove(ctx, id); err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该角色")
		}
		return fail("删除角色失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "删除成功"}
}

/* BatchRemoveSysRole by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) BatchRemoveSysRole(ctx context.Context, ids []string) kitutility.APIResult {
	if len(ids) <= 0 {
		return fail("角色ID列表不能为空")
	}
	filtered := ids[:0]
	for _, id := range ids {
		if !kitrepository.IgnoreRootsRole(id) {
			filtered = append(filtered, id)
		}
	}
	if len(filtered) <= 0 {
		return fail("所选角色均为系统保留角色，禁止删除")
	}
	if err := kitrepository.SysRoleRepo(kitrepository.DBManager).BatchRemove(ctx, filtered); err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到符合条件的角色")
		}
		if err == kitrepository.ErrEmptyList {
			return fail("ID列表为空")
		}
		return fail("批量删除角色失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "批量删除成功"}
}

/* ========================== service_sys_role_permis.go : role-permis matrix ========================== by:Leftyer dt:2026-10-14 */

/* SysRolePermisService by:Leftyer dt:2026-10-14 */
type SysRolePermisService struct{}

/* ManSysRolePermisService : constructor by:Leftyer dt:2026-10-14 */
func ManSysRolePermisService() *SysRolePermisService {
	return &SysRolePermisService{}
}

/* GetSysRolePermisSingle by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) GetSysRolePermisSingle(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, "角色权限记录")
}

/* GetSysRolePermisList by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) GetSysRolePermisList(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, "角色权限记录", "", "")
}

/* GetSysRolePermisCount by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) GetSysRolePermisCount(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, "角色权限记录")
}

/* GetSysRolePermisPage by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) GetSysRolePermisPage(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, "角色权限记录")
}

/* GetSysRolePermisByRole : aggregate per role, sort literal resourcetype,ctime by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) GetSysRolePermisByRole(ctx context.Context, roleId string) kitutility.APIResult {
	if roleId == "" {
		return fail("角色ID不能为空")
	}
	list, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRolePermisDto{RoleId: roleId, SortField: `resourcetype,ctime`, SortType: `asc`})
	if err != nil {
		return fail("查询角色权限失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: kitmapper.MapperBatch[*kitrepository.SysRolePermis, kitrepository.SysRolePermisDto](list)}
}

/* AddSysRolePermis by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) AddSysRolePermis(ctx context.Context, dto kitrepository.SysRolePermisDto) kitutility.APIResult {
	if dto.RoleId == "" {
		return fail("角色ID不能为空")
	}
	if dto.ActionId == "" && dto.MenuId == "" {
		return fail("操作ID与菜单ID至少填一项")
	}
	rp := kitmapper.MapperSingle[kitrepository.SysRolePermisDto, *kitrepository.SysRolePermis](dto)
	if err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).Add(ctx, rp); err != nil {
		return fail("新增角色权限失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.SysRolePermis, kitrepository.SysRolePermisDto](rp)}
}

/* BatchAddSysRolePermis by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) BatchAddSysRolePermis(ctx context.Context, dtos []kitrepository.SysRolePermisDto) kitutility.APIResult {
	if len(dtos) == 0 {
		return fail("权限数据不能为空")
	}
	entities := make([]*kitrepository.SysRolePermis, 0, len(dtos))
	for _, d := range dtos {
		if d.RoleId == "" {
			return fail("存在角色ID为空的记录")
		}
		entities = append(entities, kitmapper.MapperSingle[kitrepository.SysRolePermisDto, *kitrepository.SysRolePermis](d))
	}
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	for _, e := range entities {
		if err := repo.Add(ctx, e); err != nil {
			return fail("批量新增失败：" + err.Error())
		}
	}
	return kitutility.APIResult{Code: 1, Message: "批量新增成功"}
}

/* EditSysRolePermis by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) EditSysRolePermis(ctx context.Context, dto kitrepository.SysRolePermisDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("记录ID不能为空")
	}
	if _, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysRolePermisDto{Id: dto.Id}); err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该记录")
		}
		return fail("查询失败：" + err.Error())
	}
	updateRp := kitmapper.MapperSingle[kitrepository.SysRolePermisDto, *kitrepository.SysRolePermis](dto)
	if err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).Edit(ctx, updateRp); err != nil {
		return fail("编辑失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.SysRolePermis, kitrepository.SysRolePermisDto](updateRp)}
}

/* RemoveSysRolePermis by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) RemoveSysRolePermis(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), id, "角色权限记录")
}

/* ClearByRole : soft-delete all per role by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) ClearByRole(ctx context.Context, roleId string) kitutility.APIResult {
	if roleId == "" {
		return fail("角色ID不能为空")
	}
	list, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRolePermisDto{RoleId: roleId})
	if err != nil {
		return fail("查询角色权限失败：" + err.Error())
	}
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	for _, rp := range list {
		if err := repo.Remove(ctx, rp.Id); err != nil {
			return fail("清除失败：" + err.Error())
		}
	}
	return kitutility.APIResult{Code: 1, Message: "清除成功"}
}

/* BatchRemoveSysRolePermis by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) BatchRemoveSysRolePermis(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), ids, "角色权限记录")
}

/* ========================== service_sys_user.go : account domain ========================== by:Leftyer dt:2026-10-14 */

/* SysUserService by:Leftyer dt:2026-10-14 */
type SysUserService struct{}

/* ManSysUserService : constructor by:Leftyer dt:2026-10-14 */
func ManSysUserService() *SysUserService {
	return &SysUserService{}
}

/* GetSysUserSingle : IgnoreRoot + CleanSysUserPwd by:Leftyer dt:2026-10-14 */
func (s *SysUserService) GetSysUserSingle(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	dto.IgnoreRoot = true
	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该用户")
		}
		return fail("查询用户失败：" + err.Error())
	}
	kitrepository.CleanSysUserPwd(user)
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserDto](user)}
}

/* GetSysUserList by:Leftyer dt:2026-10-14 */
func (s *SysUserService) GetSysUserList(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	dto.IgnoreRoot = true
	list, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail("获取用户列表失败：" + err.Error())
	}
	for _, user := range list {
		kitrepository.CleanSysUserPwd(user)
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: kitmapper.MapperBatch[*kitrepository.SysUser, kitrepository.SysUserDto](list)}
}

/* GetSysUserCount by:Leftyer dt:2026-10-14 */
func (s *SysUserService) GetSysUserCount(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	dto.IgnoreRoot = true
	total, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetCount(ctx, dto)
	if err != nil {
		return fail("统计用户数量失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: total}
}

/* GetSysUserPage by:Leftyer dt:2026-10-14 */
func (s *SysUserService) GetSysUserPage(ctx context.Context, query kitrepository.SysUserQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](query)
	dto.IgnoreRoot = true
	pageRes, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetPage(ctx, dto)
	if err != nil {
		return fail("分页查询用户失败：" + err.Error())
	}
	for _, user := range pageRes.List {
		kitrepository.CleanSysUserPwd(user)
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: kitutility.PageResult[kitrepository.SysUserDto]{List: kitmapper.MapperBatch[*kitrepository.SysUser, *kitrepository.SysUserDto](pageRes.List), Total: pageRes.Total}}
}

/* AddSysUser : bcrypt before persist by:Leftyer dt:2026-10-14 */
func (s *SysUserService) AddSysUser(ctx context.Context, dto kitrepository.SysUserDto) kitutility.APIResult {
	if dto.AccountNo == "" {
		return fail("账号不能为空")
	}
	if dto.Phone == "" {
		return fail("手机号不能为空")
	}
	if dto.AccountPwd == "" {
		return fail("密码不能为空")
	}

	user := kitmapper.MapperSingle[kitrepository.SysUserDto, *kitrepository.SysUser](dto)
	hashPwd, err := kitencryption.BcryptHash(user.AccountPwd)
	if err != nil {
		return fail("密码加密失败：" + err.Error())
	}
	user.AccountPwd = hashPwd

	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Add(ctx, user); err != nil {
		return fail("新增用户失败：" + err.Error())
	}
	kitrepository.CleanSysUserPwd(user)
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserDto](user)}
}

/* EditSysUser : empty pwd keeps old hash by:Leftyer dt:2026-10-14 */
func (s *SysUserService) EditSysUser(ctx context.Context, dto kitrepository.SysUserDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("用户ID不能为空")
	}
	if dto.AccountNo == "" {
		return fail("账号不能为空")
	}

	oldUser, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: dto.Id})
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该用户")
		}
		return fail("查询用户失败：" + err.Error())
	}

	updateUser := kitmapper.MapperSingle[kitrepository.SysUserDto, *kitrepository.SysUser](dto)
	if dto.AccountPwd != "" {
		hashPwd, err := kitencryption.BcryptHash(dto.AccountPwd)
		if err != nil {
			return fail("密码加密失败：" + err.Error())
		}
		updateUser.AccountPwd = hashPwd
	} else {
		updateUser.AccountPwd = oldUser.AccountPwd
	}

	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Edit(ctx, updateUser); err != nil {
		return fail("编辑用户失败：" + err.Error())
	}
	kitrepository.CleanSysUserPwd(updateUser)
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserDto](updateUser)}
}

/* RemoveSysUser : reserved-user guard by:Leftyer dt:2026-10-14 */
func (s *SysUserService) RemoveSysUser(ctx context.Context, id string) kitutility.APIResult {
	if id == "" {
		return fail("用户ID不能为空")
	}
	if kitrepository.IgnoreRootsUser(id) {
		return fail("该用户为系统保留用户，禁止删除")
	}
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Remove(ctx, id); err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该用户")
		}
		return fail("删除用户失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "删除成功"}
}

/* BatchRemoveSysUser by:Leftyer dt:2026-10-14 */
func (s *SysUserService) BatchRemoveSysUser(ctx context.Context, ids []string) kitutility.APIResult {
	if len(ids) <= 0 {
		return fail("用户ID列表不能为空")
	}
	filtered := ids[:0]
	for _, id := range ids {
		if !kitrepository.IgnoreRootsUser(id) {
			filtered = append(filtered, id)
		}
	}
	if len(filtered) <= 0 {
		return fail("所选用户均为系统保留用户，禁止删除")
	}
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).BatchRemove(ctx, filtered); err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到符合条件的用户")
		}
		if err == kitrepository.ErrEmptyList {
			return fail("ID列表为空")
		}
		return fail("批量删除用户失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "批量删除成功"}
}

/* ========================== service_sys_user_org_role.go : UOR bind engine ========================== by:Leftyer dt:2026-10-14 */

/* SysUserOrgRoleService by:Leftyer dt:2026-10-14 */
type SysUserOrgRoleService struct{}

/* ManSysUserOrgRoleService : constructor by:Leftyer dt:2026-10-14 */
func ManSysUserOrgRoleService() *SysUserOrgRoleService {
	return &SysUserOrgRoleService{}
}

/* GetSysUserOrgRoleSingle by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleSingle(ctx context.Context, query kitrepository.SysUserOrgRoleQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), query, "关联记录")
}

/* GetSysUserOrgRoleList by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleList(ctx context.Context, query kitrepository.SysUserOrgRoleQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), query, "关联记录", "", "")
}

/* GetSysUserOrgRoleCount by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleCount(ctx context.Context, query kitrepository.SysUserOrgRoleQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), query, "关联记录")
}

/* GetSysUserOrgRolePage by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRolePage(ctx context.Context, query kitrepository.SysUserOrgRoleQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), query, "关联记录")
}

/* GetSysUserOrgRoleByUser by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleByUser(ctx context.Context, userId string) kitutility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: userId, SortField: `ctime`, SortType: `desc`})
	if err != nil {
		return fail("查询用户关联失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](list)}
}

/* GetSysUserOrgRoleByOrg by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleByOrg(ctx context.Context, orgId string) kitutility.APIResult {
	if orgId == "" {
		return fail("组织ID不能为空")
	}
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserOrgRoleDto{OrgId: orgId, SortField: `ctime`, SortType: `desc`})
	if err != nil {
		return fail("查询组织关联失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](list)}
}

/* GetSysUserOrgRoleByRole by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) GetSysUserOrgRoleByRole(ctx context.Context, roleId string) kitutility.APIResult {
	if roleId == "" {
		return fail("角色ID不能为空")
	}
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserOrgRoleDto{RoleId: roleId, SortField: `ctime`, SortType: `desc`})
	if err != nil {
		return fail("查询角色关联失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: kitmapper.MapperBatch[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](list)}
}

/* AddSysUserOrgRole by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) AddSysUserOrgRole(ctx context.Context, dto kitrepository.SysUserOrgRoleDto) kitutility.APIResult {
	if dto.UserId == "" || dto.OrgId == "" || dto.RoleId == "" {
		return fail("用户ID、组织ID、角色ID均不能为空")
	}
	uor := kitmapper.MapperSingle[kitrepository.SysUserOrgRoleDto, *kitrepository.SysUserOrgRole](dto)
	if err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).Add(ctx, uor); err != nil {
		return fail("新增关联失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](uor)}
}

/* BatchAddSysUserOrgRole by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) BatchAddSysUserOrgRole(ctx context.Context, dtos []kitrepository.SysUserOrgRoleDto) kitutility.APIResult {
	if len(dtos) == 0 {
		return fail("关联数据不能为空")
	}
	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	for _, d := range dtos {
		if d.UserId == "" || d.OrgId == "" || d.RoleId == "" {
			return fail("存在用户ID/组织ID/角色ID为空的记录")
		}
		uor := kitmapper.MapperSingle[kitrepository.SysUserOrgRoleDto, *kitrepository.SysUserOrgRole](d)
		if err := repo.Add(ctx, uor); err != nil {
			return fail("批量新增失败：" + err.Error())
		}
	}
	return kitutility.APIResult{Code: 1, Message: "批量新增成功"}
}

/* EditSysUserOrgRole by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) EditSysUserOrgRole(ctx context.Context, dto kitrepository.SysUserOrgRoleDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("记录ID不能为空")
	}
	if _, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserOrgRoleDto{Id: dto.Id}); err != nil {
		if err == kitrepository.ErrRecordNotFound {
			return fail("未查询到该记录")
		}
		return fail("查询失败：" + err.Error())
	}
	updateUor := kitmapper.MapperSingle[kitrepository.SysUserOrgRoleDto, *kitrepository.SysUserOrgRole](dto)
	if err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).Edit(ctx, updateUor); err != nil {
		return fail("编辑失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.SysUserOrgRole, kitrepository.SysUserOrgRoleDto](updateUor)}
}

/* RemoveSysUserOrgRole by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) RemoveSysUserOrgRole(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), id, "关联记录")
}

/* ClearByUser : soft-delete all UOR for user by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) ClearByUser(ctx context.Context, userId string) kitutility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil {
		return fail("查询用户关联失败：" + err.Error())
	}
	for _, uor := range list {
		if err := repo.Remove(ctx, uor.Id); err != nil {
			return fail("清除失败：" + err.Error())
		}
	}
	return kitutility.APIResult{Code: 1, Message: "清除成功"}
}

/* BatchRemoveSysUserOrgRole by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) BatchRemoveSysUserOrgRole(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager), ids, "关联记录")
}

/* BindUserOrgRoles : clear old + cartesian insert, dual-dialect tx (pgx/$N, sqlite/?) by:Leftyer dt:2026-10-14 */
func (s *SysUserOrgRoleService) BindUserOrgRoles(ctx context.Context, userId string, orgIds []string, roleIds []string) kitutility.APIResult {
	if userId == "" {
		return fail("用户ID不能为空")
	}
	if len(orgIds) == 0 {
		return fail("组织ID列表不能为空")
	}
	if len(roleIds) == 0 {
		return fail("角色ID列表不能为空")
	}

	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	oldList, err := repo.GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: userId})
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
		return kitutility.APIResult{Code: 1, Message: "绑定成功（无变更）"}
	}

	raw := kitrepository.DBManager.Raw()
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
		return kitutility.APIResult{Code: 1, Message: "绑定成功"}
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
		return kitutility.APIResult{Code: 1, Message: "绑定成功"}
	}

	return fail("不支持的数据库类型")
}

/* service_biz_approval.go : biz approval info + operator stamp (kitrepository.CurrentUserInfo.Id) by:Leftyer dt:2026-10-14 */

/* BizApprovalService : approval info domain service by:Leftyer dt:2026-10-14 */
type BizApprovalService struct{}

/* ManBizApprovalService : constructor by:Leftyer dt:2026-10-14 */
func ManBizApprovalService() *BizApprovalService {
	return &BizApprovalService{}
}

/* GetBizApprovalSingle : post-hook BizApprovalEnrichInfo by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) GetBizApprovalSingle(ctx context.Context, query kitrepository.BizApprovalQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), query, "审批信息",
		func(items []*kitrepository.BizApprovalDto) { kitrepository.BizApprovalEnrichInfo(ctx, items) })
}

/* GetBizApprovalList : full list with enrich by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) GetBizApprovalList(ctx context.Context, query kitrepository.BizApprovalQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), query, "审批信息", "", "",
		func(items []*kitrepository.BizApprovalDto) { kitrepository.BizApprovalEnrichInfo(ctx, items) })
}

/* GetBizApprovalCount by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) GetBizApprovalCount(ctx context.Context, query kitrepository.BizApprovalQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), query, "审批信息")
}

/* GetBizApprovalPage : paged + enrich by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) GetBizApprovalPage(ctx context.Context, query kitrepository.BizApprovalQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), query, "审批信息",
		func(items []*kitrepository.BizApprovalDto) { kitrepository.BizApprovalEnrichInfo(ctx, items) })
}

/* AddBizApproval : uniqueness (BizId,FlowId); Operator auto-stamped by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) AddBizApproval(ctx context.Context, dto kitrepository.BizApprovalDto) kitutility.APIResult {
	if dto.BizId == "" {
		return fail("业务ID不能为空")
	}
	if dto.FlowId == "" {
		return fail("审批链ID不能为空")
	}
	if dto.ApprovalType <= 0 {
		return fail("审批类型不能为空")
	}

	repo := kitrepository.BizApprovalRepo(kitrepository.DBManager)
	if list, err := repo.GetList(ctx, kitrepository.BizApprovalDto{BizId: dto.BizId, FlowId: dto.FlowId}); err == nil && len(list) > 0 {
		return fail("该业务下同一审批链已存在审批信息，不能重复添加")
	}

	approval := kitmapper.MapperSingle[kitrepository.BizApprovalDto, *kitrepository.BizApproval](dto)
	approval.Operator = kitrepository.CurrentUserInfo.Id
	if err := repo.Add(ctx, approval); err != nil {
		return fail("新增审批信息失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.BizApproval, kitrepository.BizApprovalDto](approval)}
}

/* EditBizApproval : zero-fill 5 dims from old; re-dup only on (BizId,FlowId) change by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) EditBizApproval(ctx context.Context, dto kitrepository.BizApprovalDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("审批信息ID不能为空")
	}

	repo := kitrepository.BizApprovalRepo(kitrepository.DBManager)
	oldApproval, err := repo.GetSingle(ctx, kitrepository.BizApprovalDto{Id: dto.Id})
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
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
		if list, err := repo.GetList(ctx, kitrepository.BizApprovalDto{BizId: dto.BizId, FlowId: dto.FlowId}); err == nil && len(list) > 0 {
			return fail("该业务下同一审批链已存在审批信息，不能重复添加")
		}
	}

	approval := kitmapper.MapperSingle[kitrepository.BizApprovalDto, *kitrepository.BizApproval](dto)
	if err := repo.Edit(ctx, approval); err != nil {
		return fail("编辑审批信息失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.BizApproval, kitrepository.BizApprovalDto](approval)}
}

/* RemoveBizApproval : soft delete by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) RemoveBizApproval(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), id, "审批信息")
}

/* BatchRemoveBizApproval : soft delete batch by:Leftyer dt:2026-10-14 */
func (s *BizApprovalService) BatchRemoveBizApproval(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.BizApprovalRepo(kitrepository.DBManager), ids, "审批信息")
}

/* ========================== service_biz_approval_flow.go : flow + node replace engine + approver resolver ========================== by:Leftyer dt:2026-10-14 */

/* BizApprovalFlowService by:Leftyer dt:2026-10-14 */
type BizApprovalFlowService struct{}

/* ManBizApprovalFlowService : constructor by:Leftyer dt:2026-10-14 */
func ManBizApprovalFlowService() *BizApprovalFlowService {
	return &BizApprovalFlowService{}
}

/* GetBizApprovalFlowSingle by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) GetBizApprovalFlowSingle(ctx context.Context, query kitrepository.BizApprovalFlowQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.BizApprovalFlowRepo(kitrepository.DBManager), query, "审批链",
		func(items []*kitrepository.BizApprovalFlowDto) { kitrepository.BizApprovalFlowEnrichInfo(ctx, items) })
}

/* GetBizApprovalFlowList by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) GetBizApprovalFlowList(ctx context.Context, query kitrepository.BizApprovalFlowQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.BizApprovalFlowRepo(kitrepository.DBManager), query, "审批链", "", "",
		func(items []*kitrepository.BizApprovalFlowDto) { kitrepository.BizApprovalFlowEnrichInfo(ctx, items) })
}

/* GetBizApprovalFlowCount by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) GetBizApprovalFlowCount(ctx context.Context, query kitrepository.BizApprovalFlowQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.BizApprovalFlowRepo(kitrepository.DBManager), query, "审批链")
}

/* GetBizApprovalFlowPage by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) GetBizApprovalFlowPage(ctx context.Context, query kitrepository.BizApprovalFlowQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.BizApprovalFlowRepo(kitrepository.DBManager), query, "审批链",
		func(items []*kitrepository.BizApprovalFlowDto) { kitrepository.BizApprovalFlowEnrichInfo(ctx, items) })
}

/* AddBizApprovalFlow : (FlowName,OrgId) uniqueness, Operator stamp by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) AddBizApprovalFlow(ctx context.Context, dto kitrepository.BizApprovalFlowDto) kitutility.APIResult {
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

	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	if list, err := repo.GetList(ctx, kitrepository.BizApprovalFlowDto{FlowName: dto.FlowName, OrgId: dto.OrgId}); err == nil && len(list) > 0 {
		return fail("该组织下已存在同名审批链，不能重复添加")
	}

	flow := kitmapper.MapperSingle[kitrepository.BizApprovalFlowDto, *kitrepository.BizApprovalFlow](dto)
	flow.Operator = kitrepository.CurrentUserInfo.Id
	if err := repo.Add(ctx, flow); err != nil {
		return fail("新增审批链失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.BizApprovalFlow, kitrepository.BizApprovalFlowDto](flow)}
}

/* EditBizApprovalFlow : zero-fill OrgId/BizType/FlowType/Operator; re-dup on dim change by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) EditBizApprovalFlow(ctx context.Context, dto kitrepository.BizApprovalFlowDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("审批链ID不能为空")
	}
	if dto.FlowName == "" {
		return fail("审批链名称不能为空")
	}

	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	oldFlow, err := repo.GetSingle(ctx, kitrepository.BizApprovalFlowDto{Id: dto.Id})
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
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
		if list, err := repo.GetList(ctx, kitrepository.BizApprovalFlowDto{FlowName: dto.FlowName, OrgId: dto.OrgId}); err == nil && len(list) > 0 {
			return fail("该组织下已存在同名审批链，不能重复")
		}
	}

	flow := kitmapper.MapperSingle[kitrepository.BizApprovalFlowDto, *kitrepository.BizApprovalFlow](dto)
	if err := repo.Edit(ctx, flow); err != nil {
		return fail("编辑审批链失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.BizApprovalFlow, kitrepository.BizApprovalFlowDto](flow)}
}

/* RemoveBizApprovalFlow by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) RemoveBizApprovalFlow(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.BizApprovalFlowRepo(kitrepository.DBManager), id, "审批链")
}

/* BatchRemoveBizApprovalFlow by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) BatchRemoveBizApprovalFlow(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.BizApprovalFlowRepo(kitrepository.DBManager), ids, "审批链")
}

/*
 * SaveApprovalFlow : upsert flow + wholesale node replace.
 * New: Add flow -> gen flowId. Edit: Edit flow -> soft-del old nodes -> rebuild.
 * NodeType=2 default approval node. nodeId fallback 'node_N'. SortOrder = i+1.
 * NOTE: no tx wrapper here (v1.1 debt). Operator everywhere = kitrepository.CurrentUserInfo.Id.
 * by:Leftyer dt:2026-10-14
 */
func (s *BizApprovalFlowService) SaveApprovalFlow(ctx context.Context, flow kitrepository.BizApprovalFlowDto, nodes []kitrepository.BizApprovalFlowNodeDto) kitutility.APIResult {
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

	flowRepo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	nodeRepo := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager)

	flowId := flow.Id
	if flowId == "" {
		if list, err := flowRepo.GetList(ctx, kitrepository.BizApprovalFlowDto{FlowName: flow.FlowName, OrgId: flow.OrgId}); err == nil && len(list) > 0 {
			return fail("该组织下已存在同名审批链，不能重复添加")
		}
		model := kitmapper.MapperSingle[kitrepository.BizApprovalFlowDto, *kitrepository.BizApprovalFlow](flow)
		model.Operator = kitrepository.CurrentUserInfo.Id
		if err := flowRepo.Add(ctx, model); err != nil {
			return fail("新增审批链失败：" + err.Error())
		}
		flowId = model.Id
	} else {
		oldFlow, err := flowRepo.GetSingle(ctx, kitrepository.BizApprovalFlowDto{Id: flow.Id})
		if err != nil {
			if err == kitrepository.ErrRecordNotFound {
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
			if list, err := flowRepo.GetList(ctx, kitrepository.BizApprovalFlowDto{FlowName: flow.FlowName, OrgId: flow.OrgId}); err == nil && len(list) > 0 {
				return fail("该组织下已存在同名审批链，不能重复")
			}
		}
		model := kitmapper.MapperSingle[kitrepository.BizApprovalFlowDto, *kitrepository.BizApprovalFlow](flow)
		model.Operator = oldFlow.Operator
		if err := flowRepo.Edit(ctx, model); err != nil {
			return fail("编辑审批链失败：" + err.Error())
		}
	}

	if existing, err := nodeRepo.GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId}); err == nil && len(existing) > 0 {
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
			n.NodeType = 2
		}
		if n.NodeType == 2 {
			if n.ApproverType <= 0 {
				return fail("审批节点「" + n.NodeName + "」必须选择审批方式（组织/人员/混合）")
			}
			if n.OrgIds == "" && n.UserIds == "" {
				return fail("审批节点「" + n.NodeName + "」至少需要配置一个组织或人员")
			}
		}
		node := kitmapper.MapperSingle[kitrepository.BizApprovalFlowNodeDto, *kitrepository.BizApprovalFlowNode](n)
		node.FlowId = flowId
		node.SortOrder = i + 1
		if node.NodeId == "" {
			node.NodeId = fmt.Sprintf("node_%d", i+1)
		}
		node.Operator = kitrepository.CurrentUserInfo.Id
		if err := nodeRepo.Add(ctx, node); err != nil {
			return fail("保存审批节点「" + n.NodeName + "」失败：" + err.Error())
		}
	}

	return kitutility.APIResult{Code: 1, Message: "保存成功", Data: flowId}
}

/*
 * ResolveApprovers :
 * 1) pick first NodeType=2 by SortOrder, fallback to absolute first node.
 * 2) expand OrgIds via SysUserOrgRole, then append explicit UserIds, dedupe.
 * 3) hydrate via SysUserRepo, strip pwd.
 * by:Leftyer dt:2026-10-14
 */
func (s *BizApprovalFlowService) ResolveApprovers(ctx context.Context, flowId string) kitutility.APIResult {
	if flowId == "" {
		return fail("审批链ID不能为空")
	}
	nodes, err := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager).GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId})
	if err != nil {
		return fail("查询审批链节点失败：" + err.Error())
	}

	var target, first *kitrepository.BizApprovalFlowNode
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

	if target.OrgIds != "" {
		if rels, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserOrgRoleDto{OrgIdIn: splitIds(target.OrgIds)}); err == nil {
			for _, r := range rels {
				appendUser(r.UserId)
			}
		}
	}
	if target.UserIds != "" {
		for _, uid := range splitIds(target.UserIds) {
			appendUser(uid)
		}
	}

	if len(userIds) == 0 {
		return fail("该审批链的审批节点未配置有效的审批人")
	}

	users, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserDto{IdIn: userIds})
	if err != nil {
		return fail("查询审批人信息失败：" + err.Error())
	}
	kitrepository.CleanSysUserPwd(users...)
	return kitutility.APIResult{Code: 1, Message: "解析成功", Data: kitmapper.MapperBatch[*kitrepository.SysUser, kitrepository.SysUserDto](users)}
}

/* ========================== service_biz_approval_flow_node.go : flow-node leaf ========================== by:Leftyer dt:2026-10-14 */

/* BizApprovalFlowNodeService by:Leftyer dt:2026-10-14 */
type BizApprovalFlowNodeService struct{}

/* ManBizApprovalFlowNodeService : constructor by:Leftyer dt:2026-10-14 */
func ManBizApprovalFlowNodeService() *BizApprovalFlowNodeService {
	return &BizApprovalFlowNodeService{}
}

/* GetBizApprovalFlowNodeSingle by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodeSingle(ctx context.Context, query kitrepository.BizApprovalFlowNodeQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), query, "审批链节点",
		func(items []*kitrepository.BizApprovalFlowNodeDto) {
			kitrepository.BizApprovalFlowNodeEnrichInfo(ctx, items)
		})
}

/* GetBizApprovalFlowNodeList : sort_order asc (legacy snake_case colname in DB) by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodeList(ctx context.Context, query kitrepository.BizApprovalFlowNodeQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), query, "审批链节点", "sort_order", "asc",
		func(items []*kitrepository.BizApprovalFlowNodeDto) {
			kitrepository.BizApprovalFlowNodeEnrichInfo(ctx, items)
		})
}

/* GetBizApprovalFlowNodeCount by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodeCount(ctx context.Context, query kitrepository.BizApprovalFlowNodeQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), query, "审批链节点")
}

/* GetBizApprovalFlowNodePage by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodePage(ctx context.Context, query kitrepository.BizApprovalFlowNodeQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), query, "审批链节点",
		func(items []*kitrepository.BizApprovalFlowNodeDto) {
			kitrepository.BizApprovalFlowNodeEnrichInfo(ctx, items)
		})
}

/* AddBizApprovalFlowNode : (FlowId,NodeId) dup; auto SortOrder; NodeType=2 guard by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) AddBizApprovalFlowNode(ctx context.Context, dto kitrepository.BizApprovalFlowNodeDto) kitutility.APIResult {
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

	repo := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager)
	if list, err := repo.GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: dto.FlowId, NodeId: dto.NodeId}); err == nil && len(list) > 0 {
		return fail("该审批链下已存在相同节点标识，不能重复添加")
	}

	dto.SortOrder = 1
	if list, err := repo.GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: dto.FlowId}); err == nil {
		for _, item := range list {
			dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
		}
	}

	node := kitmapper.MapperSingle[kitrepository.BizApprovalFlowNodeDto, *kitrepository.BizApprovalFlowNode](dto)
	node.Operator = kitrepository.CurrentUserInfo.Id
	if err := repo.Add(ctx, node); err != nil {
		return fail("新增审批链节点失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.BizApprovalFlowNode, kitrepository.BizApprovalFlowNodeDto](node)}
}

/* EditBizApprovalFlowNode : zero-fill 5 dims; re-dup on (FlowId,NodeId) change by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) EditBizApprovalFlowNode(ctx context.Context, dto kitrepository.BizApprovalFlowNodeDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("节点ID不能为空")
	}
	if dto.NodeName == "" {
		return fail("节点名称不能为空")
	}

	repo := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager)
	oldNode, err := repo.GetSingle(ctx, kitrepository.BizApprovalFlowNodeDto{Id: dto.Id})
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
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
		if list, err := repo.GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: dto.FlowId, NodeId: dto.NodeId}); err == nil && len(list) > 0 {
			return fail("该审批链下已存在相同节点标识，不能重复")
		}
	}

	node := kitmapper.MapperSingle[kitrepository.BizApprovalFlowNodeDto, *kitrepository.BizApprovalFlowNode](dto)
	if err := repo.Edit(ctx, node); err != nil {
		return fail("编辑审批链节点失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.BizApprovalFlowNode, kitrepository.BizApprovalFlowNodeDto](node)}
}

/* RemoveBizApprovalFlowNode by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) RemoveBizApprovalFlowNode(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), id, "审批链节点")
}

/* BatchRemoveBizApprovalFlowNode by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) BatchRemoveBizApprovalFlowNode(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), ids, "审批链节点")
}

/* ========================== service_biz_approval_record.go : immutable-ish audit trail of decisions ========================== by:Leftyer dt:2026-10-14 */

/* BizApprovalRecordService by:Leftyer dt:2026-10-14 */
type BizApprovalRecordService struct{}

/* ManBizApprovalRecordService : constructor by:Leftyer dt:2026-10-14 */
func ManBizApprovalRecordService() *BizApprovalRecordService {
	return &BizApprovalRecordService{}
}

/* GetBizApprovalRecordSingle by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) GetBizApprovalRecordSingle(ctx context.Context, query kitrepository.BizApprovalRecordQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, "审批记录",
		func(items []*kitrepository.BizApprovalRecordDto) {
			kitrepository.BizApprovalRecordEnrichInfo(ctx, items)
		})
}

/* GetBizApprovalRecordList by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) GetBizApprovalRecordList(ctx context.Context, query kitrepository.BizApprovalRecordQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, "审批记录", "", "",
		func(items []*kitrepository.BizApprovalRecordDto) {
			kitrepository.BizApprovalRecordEnrichInfo(ctx, items)
		})
}

/* GetBizApprovalRecordCount by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) GetBizApprovalRecordCount(ctx context.Context, query kitrepository.BizApprovalRecordQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, "审批记录")
}

/* GetBizApprovalRecordPage by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) GetBizApprovalRecordPage(ctx context.Context, query kitrepository.BizApprovalRecordQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), query, "审批记录",
		func(items []*kitrepository.BizApprovalRecordDto) {
			kitrepository.BizApprovalRecordEnrichInfo(ctx, items)
		})
}

/* AddBizApprovalRecord : dup scope (BizId,NodeId,Approvaler) by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) AddBizApprovalRecord(ctx context.Context, dto kitrepository.BizApprovalRecordDto) kitutility.APIResult {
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

	repo := kitrepository.BizApprovalRecordRepo(kitrepository.DBManager)
	if list, err := repo.GetList(ctx, kitrepository.BizApprovalRecordDto{BizId: dto.BizId, NodeId: dto.NodeId, Approvaler: dto.Approvaler}); err == nil && len(list) > 0 {
		return fail("该业务下同一节点同一审批人的记录已存在，不能重复添加")
	}

	record := kitmapper.MapperSingle[kitrepository.BizApprovalRecordDto, *kitrepository.BizApprovalRecord](dto)
	record.Operator = kitrepository.CurrentUserInfo.Id
	if err := repo.Add(ctx, record); err != nil {
		return fail("新增审批记录失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.BizApprovalRecord, kitrepository.BizApprovalRecordDto](record)}
}

/* EditBizApprovalRecord : zero-fill 3 dims; re-dup on triplet change by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) EditBizApprovalRecord(ctx context.Context, dto kitrepository.BizApprovalRecordDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("记录ID不能为空")
	}

	repo := kitrepository.BizApprovalRecordRepo(kitrepository.DBManager)
	oldRecord, err := repo.GetSingle(ctx, kitrepository.BizApprovalRecordDto{Id: dto.Id})
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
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
		if list, err := repo.GetList(ctx, kitrepository.BizApprovalRecordDto{BizId: dto.BizId, NodeId: dto.NodeId, Approvaler: dto.Approvaler}); err == nil && len(list) > 0 {
			return fail("该业务下同一节点同一审批人的记录已存在，不能重复添加")
		}
	}

	record := kitmapper.MapperSingle[kitrepository.BizApprovalRecordDto, *kitrepository.BizApprovalRecord](dto)
	if err := repo.Edit(ctx, record); err != nil {
		return fail("编辑审批记录失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.BizApprovalRecord, kitrepository.BizApprovalRecordDto](record)}
}

/* RemoveBizApprovalRecord by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) RemoveBizApprovalRecord(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), id, "审批记录")
}

/* BatchRemoveBizApprovalRecord by:Leftyer dt:2026-10-14 */
func (s *BizApprovalRecordService) BatchRemoveBizApprovalRecord(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.BizApprovalRecordRepo(kitrepository.DBManager), ids, "审批记录")
}

/* ========================== service_biz_approval_task.go : runtime pending-task queue ========================== by:Leftyer dt:2026-10-14 */

/* BizApprovalTaskService by:Leftyer dt:2026-10-14 */
type BizApprovalTaskService struct{}

/* ManBizApprovalTaskService : constructor by:Leftyer dt:2026-10-14 */
func ManBizApprovalTaskService() *BizApprovalTaskService {
	return &BizApprovalTaskService{}
}

/* GetBizApprovalTaskSingle by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) GetBizApprovalTaskSingle(ctx context.Context, query kitrepository.BizApprovalTaskQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), query, "审批任务",
		func(items []*kitrepository.BizApprovalTaskDto) { kitrepository.BizApprovalTaskEnrichInfo(ctx, items) })
}

/* GetBizApprovalTaskList by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) GetBizApprovalTaskList(ctx context.Context, query kitrepository.BizApprovalTaskQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), query, "审批任务", "", "",
		func(items []*kitrepository.BizApprovalTaskDto) { kitrepository.BizApprovalTaskEnrichInfo(ctx, items) })
}

/* GetBizApprovalTaskCount by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) GetBizApprovalTaskCount(ctx context.Context, query kitrepository.BizApprovalTaskQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), query, "审批任务")
}

/* GetBizApprovalTaskPage by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) GetBizApprovalTaskPage(ctx context.Context, query kitrepository.BizApprovalTaskQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), query, "审批任务",
		func(items []*kitrepository.BizApprovalTaskDto) { kitrepository.BizApprovalTaskEnrichInfo(ctx, items) })
}

/* AddBizApprovalTask : dup (ApprovalId,NodeId,Approvaler) by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) AddBizApprovalTask(ctx context.Context, dto kitrepository.BizApprovalTaskDto) kitutility.APIResult {
	if dto.ApprovalId == "" {
		return fail("审批信息ID不能为空")
	}
	if dto.NodeId == "" {
		return fail("节点ID不能为空")
	}
	if dto.Approvaler == "" {
		return fail("审批人不能为空")
	}

	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	if list, err := repo.GetList(ctx, kitrepository.BizApprovalTaskDto{ApprovalId: dto.ApprovalId, NodeId: dto.NodeId, Approvaler: dto.Approvaler}); err == nil && len(list) > 0 {
		return fail("该审批信息下同一节点同一审批人的任务已存在，不能重复添加")
	}

	task := kitmapper.MapperSingle[kitrepository.BizApprovalTaskDto, *kitrepository.BizApprovalTask](dto)
	task.Operator = kitrepository.CurrentUserInfo.Id
	if err := repo.Add(ctx, task); err != nil {
		return fail("新增审批任务失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "新增成功", Data: kitmapper.MapperSingle[*kitrepository.BizApprovalTask, kitrepository.BizApprovalTaskDto](task)}
}

/* EditBizApprovalTask : zero-fill 4 dims; re-dup on triplet change by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) EditBizApprovalTask(ctx context.Context, dto kitrepository.BizApprovalTaskDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("任务ID不能为空")
	}

	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	oldTask, err := repo.GetSingle(ctx, kitrepository.BizApprovalTaskDto{Id: dto.Id})
	if err != nil {
		if err == kitrepository.ErrRecordNotFound {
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
		if list, err := repo.GetList(ctx, kitrepository.BizApprovalTaskDto{ApprovalId: dto.ApprovalId, NodeId: dto.NodeId, Approvaler: dto.Approvaler}); err == nil && len(list) > 0 {
			return fail("该审批信息下同一节点同一审批人的任务已存在，不能重复添加")
		}
	}

	task := kitmapper.MapperSingle[kitrepository.BizApprovalTaskDto, *kitrepository.BizApprovalTask](dto)
	if err := repo.Edit(ctx, task); err != nil {
		return fail("编辑审批任务失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "编辑成功", Data: kitmapper.MapperSingle[*kitrepository.BizApprovalTask, kitrepository.BizApprovalTaskDto](task)}
}

/* RemoveBizApprovalTask by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) RemoveBizApprovalTask(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), id, "审批任务")
}

/* BatchRemoveBizApprovalTask by:Leftyer dt:2026-10-14 */
func (s *BizApprovalTaskService) BatchRemoveBizApprovalTask(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.BizApprovalTaskRepo(kitrepository.DBManager), ids, "审批任务")
}

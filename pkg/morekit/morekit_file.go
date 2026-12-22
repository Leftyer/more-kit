/** morekit_file.go 文件、目录、JSON/Gob 与文本修改门面 */

package morekit

import (
	"fmt"
	"mime/multipart"
	"os"

	"github.com/Leftyer/more-kit/internal/kitdevice"
	"github.com/Leftyer/more-kit/internal/kitfile"
	"github.com/Leftyer/more-kit/internal/kitlang"
	"github.com/Leftyer/more-kit/internal/kittextedit"
	"github.com/shirou/gopsutil/v3/host"
)

/**---------------  文件操作 --------------- */

type (
	/** File-Config */
	FileConfig = kitfile.FileConfig
	/** File-UploadResult */
	UploadResult = kitfile.UploadResult
)

/** File-Copy */
func FileCopy(src, dst string) error {
	return kitfile.CopyFile(src, dst)
}

/** File-Read */
func FileRead(filePath string) (string, error) {
	return kitfile.ReadFile(filePath)
}

/** File-ReadLarge */
func FileReadLarge(path string) (string, error) {
	return kitfile.ReadLargeFile(path)
}

/** File-Write */
func FileWrite(filePath string, content string, isAppend bool) error {
	return kitfile.WriteFile(filePath, content, isAppend)
}

/** 判断路径是否存在（文件或目录皆可），空串判否 */
func PathExists(path string) bool {
	return kitfile.PathExists(path)
}

/** 判断是否为已存在目录，不创建不清理 */
func DirExists(path string) bool {
	return kitfile.DirExists(path)
}

/** 展开 %VAR% 与 $VAR 两种写法，未定义变量保持原样 */
func ExpandEnvPath(raw string) string {
	return kitfile.ExpandEnvPath(raw)
}

/** Folder-Copy */
func FolderCopy(src, dst string) error {
	return kitfile.CopyFolder(src, dst)
}

/** Folder-Clear */
func FolderClear(path string) error {
	return kitfile.ClearFolder(path)
}

/** File-UploadWithConfig */
func FileUploadWithConfig(cfg kitfile.FileConfig, subDir string, file *multipart.FileHeader) (*kitfile.UploadResult, error) {
	return kitfile.UploadFile(cfg, subDir, file)
}

/** File-BuildFileName */
func BuildFileName(ext string) string {
	return kitfile.BuildFileName(ext)
}

/** File-SafeName */
func FileSafeName(name string) string {
	return kitfile.SafeFileName(name)
}

/** File-Logger 创建追加写日志函数 */
func FileLogger(logPath string) func(format string, args ...any) {
	return kitfile.FileLogger(logPath)
}

/** 原子替换项目文本文件并保留调用方指定权限 */
func FileWriteAtomic(path string, data []byte, mode os.FileMode) error {
	return kitfile.WriteAtomic(path, data, mode)
}

/** 判断路径是否为已存在的非目录文件 */
func FileExists(path string) bool {
	return kitfile.Exists(path)
}

/** 判断文件名是否属于允许修改的项目文本类型 */
func FileIsTextFile(name string) bool {
	return kitfile.IsTextFile(name)
}

/** 读取项目内文本并执行越界、类型、大小和二进制校验 */
func FileReadProjectTextFile(root, target string, maxBytes int64) ([]byte, os.FileMode, string, error) {
	return kitfile.ReadProjectTextFile(root, target, maxBytes)
}

/** 对外暴露结构化文本修改单 */
type TextEdit = kittextedit.Edit

/** 解析并校验 JSON 修改单 */
func TextEditParse(raw string) ([]TextEdit, error) {
	return kittextedit.Parse(raw)
}

/** 在内存中按顺序应用精确替换或幂等追加 */
func TextEditApply(data []byte, edits []TextEdit) (string, int, error) {
	return kittextedit.Apply(data, edits)
}

/** 使用真实项目文件校验修改单是否可执行 */
func TextEditValidateAtPath(root, path, operation, raw string, maxBytes int64) error {
	return kittextedit.ValidateAtPath(root, path, operation, raw, maxBytes)
}

/** 多文件修改单中的一个目标文件及其编辑序列 */
type TextEditFileEdits = kittextedit.FileEdits

/** 解析单文件或多文件（{"files":[{"path":...,"edits":[...]}]}）修改单 */
func TextEditParseProject(raw string) ([]TextEditFileEdits, error) {
	return kittextedit.ParseProject(raw)
}

/** 试运行修改单：目录目标按多文件逐文件校验 */
func TextEditValidateProjectAtPath(root, raw string, maxBytes int64) error {
	entries, err := kittextedit.ParseProject(raw)
	if err != nil {
		return fmt.Errorf(`解析修改单: %w`, err)
	}
	return kittextedit.ValidateProject(root, entries, maxBytes)
}

/** 两阶段应用多文件修改单并返回实际变更文件列表 */
func TextEditApplyProject(root string, entries []TextEditFileEdits, maxBytes int64) ([]string, error) {
	return kittextedit.ApplyProject(root, entries, maxBytes)
}

/** 判断修改内容是否包含禁止执行的占位说明 */
func TextEditContainsPlaceholder(value string) bool {
	return kittextedit.ContainsPlaceholder(value)
}

/** 按 PATH、GOROOT 和平台常见目录定位 Go */
func LangFindGoCommand() (string, error) {
	return kitlang.FindGoCommand()
}

/**---------------  JSON 读写 --------------- */

/** Json-Read */
func JsonRead[T any](path string) (*T, error) {
	return kitfile.ReadJSON[T](path)
}

/** Json-Write */
func JsonWrite[T any](path string, obj T) error {
	return kitfile.WriteJSON(path, obj)
}

/**---------------  Gob 读写 --------------- */

/** Gob-Read */
func GobRead[T any](path string) (*T, error) {
	return kitfile.ReadGob[T](path)
}

/** Gob-Write */
func GobWrite[T any](path string, obj T) error {
	return kitfile.WriteGob(path, obj)
}

/** morekit_device.go 设备信息与进程启动门面 */

/**---------------  设备信息 --------------- */

/** Device-GetInfo */
func DeviceGetInfo() *host.InfoStat {
	return kitdevice.GetDeviceInfo()
}

/** Device-GetId */
func DeviceGetId() string {
	return kitdevice.GetDeviceId()
}

/** Device-GetName */
func DeviceGetName() string {
	return kitdevice.GetDeviceName()
}

/** Device-GetBootTime */
func DeviceGetBootTime() string {
	return kitdevice.GetBootTime().Format(TimeLayout)
}

/** Device-GetBIOSUUID */
func DeviceGetBIOSUUID() string {
	return kitdevice.GetBIOSUUID()
}

/** Device-GetCPUName */
func DeviceGetCPUName() string {
	return kitdevice.GetCPUName()
}

/** Device-GetCPUCores */
func DeviceGetCPUCores() int {
	return kitdevice.GetCPUCores()
}

/** Device-GetMemoryGB */
func DeviceGetMemoryGB() float64 {
	return kitdevice.GetMemoryGB()
}

/** Device-GetDiskTotalGB */
func DeviceGetDiskTotalGB() float64 {
	return kitdevice.GetDiskTotalGB()
}

/** Device-GetIPList */
func DeviceGetIPList() []string {
	return kitdevice.GetIPList()
}

/** Device-GetMACList */
func DeviceGetMACList() []string {
	return kitdevice.GetMACList()
}

/** Device-GetDefaultIP */
func DeviceGetDefaultIP() string {
	return kitdevice.GetDefaultIP()
}

/** Process-Start */
func ProcessStart(exePath string, args []string, workDir string) error {
	return kitdevice.StartProcess(exePath, args, workDir)
}

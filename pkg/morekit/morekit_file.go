/** morekit_file.go 文件、目录、JSON/Gob 与文本修改门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"fmt"
	"mime/multipart"
	"os"

	"github.com/LeftyerPro/more-kit/internal/kitdevice"
	"github.com/LeftyerPro/more-kit/internal/kitfile"
	"github.com/LeftyerPro/more-kit/internal/kitlang"
	"github.com/LeftyerPro/more-kit/internal/kittextedit"
	"github.com/shirou/gopsutil/v3/host"
)

/**---------------  文件操作 --------------- by:Leftyer dt:2024-08-06 */

type (
	/** File-Config by:Leftyer dt:2024-08-06 */
	FileConfig = kitfile.FileConfig
	/** File-UploadResult by:Leftyer dt:2024-08-06 */
	UploadResult = kitfile.UploadResult
)

/** File-Copy by:Leftyer dt:2024-08-06 */
func FileCopy(src, dst string) error {
	return kitfile.CopyFile(src, dst)
}

/** File-Read by:Leftyer dt:2024-08-06 */
func FileRead(filePath string) (string, error) {
	return kitfile.ReadFile(filePath)
}

/** File-ReadLarge by:Leftyer dt:2024-08-06 */
func FileReadLarge(path string) (string, error) {
	return kitfile.ReadLargeFile(path)
}

/** File-Write by:Leftyer dt:2024-08-06 */
func FileWrite(filePath string, content string, isAppend bool) error {
	return kitfile.WriteFile(filePath, content, isAppend)
}

/** PathExists 判断路径是否存在（文件或目录皆可），空串判否 by:Leftyer dt:2024-08-06 */
func PathExists(path string) bool {
	return kitfile.PathExists(path)
}

/** DirExists 判断是否为已存在目录，不创建不清理 by:Leftyer dt:2024-08-06 */
func DirExists(path string) bool {
	return kitfile.DirExists(path)
}

/** ExpandEnvPath 展开 %VAR% 与 $VAR 两种写法，未定义变量保持原样 by:Leftyer dt:2024-08-06 */
func ExpandEnvPath(raw string) string {
	return kitfile.ExpandEnvPath(raw)
}

/** Folder-Copy by:Leftyer dt:2024-08-06 */
func FolderCopy(src, dst string) error {
	return kitfile.CopyFolder(src, dst)
}

/** Folder-Clear by:Leftyer dt:2024-08-06 */
func FolderClear(path string) error {
	return kitfile.ClearFolder(path)
}

/** File-UploadWithConfig by:Leftyer dt:2024-08-06 */
func FileUploadWithConfig(cfg kitfile.FileConfig, subDir string, file *multipart.FileHeader) (*kitfile.UploadResult, error) {
	return kitfile.UploadFile(cfg, subDir, file)
}

/** File-BuildFileName by:Leftyer dt:2024-08-06 */
func BuildFileName(ext string) string {
	return kitfile.BuildFileName(ext)
}

/** File-SafeName by:Leftyer dt:2024-08-06 */
func FileSafeName(name string) string {
	return kitfile.SafeFileName(name)
}

/** File-Logger by:Leftyer dt:2024-08-06 创建追加写日志函数 */
func FileLogger(logPath string) func(format string, args ...any) {
	return kitfile.FileLogger(logPath)
}

/** FileWriteAtomic 原子替换项目文本文件并保留调用方指定权限 by:Leftyer dt:2024-08-06 */
func FileWriteAtomic(path string, data []byte, mode os.FileMode) error {
	return kitfile.WriteAtomic(path, data, mode)
}

/** FileExists 判断路径是否为已存在的非目录文件 by:Leftyer dt:2024-08-06 */
func FileExists(path string) bool {
	return kitfile.Exists(path)
}

/** FileIsTextFile 判断文件名是否属于允许修改的项目文本类型 by:Leftyer dt:2024-08-06 */
func FileIsTextFile(name string) bool {
	return kitfile.IsTextFile(name)
}

/** FileReadProjectTextFile 读取项目内文本并执行越界、类型、大小和二进制校验 by:Leftyer dt:2024-08-06 */
func FileReadProjectTextFile(root, target string, maxBytes int64) ([]byte, os.FileMode, string, error) {
	return kitfile.ReadProjectTextFile(root, target, maxBytes)
}

/** TextEdit 对外暴露结构化文本修改单 by:Leftyer dt:2024-08-06 */
type TextEdit = kittextedit.Edit

/** TextEditParse 解析并校验 JSON 修改单 by:Leftyer dt:2024-08-06 */
func TextEditParse(raw string) ([]TextEdit, error) {
	return kittextedit.Parse(raw)
}

/** TextEditApply 在内存中按顺序应用精确替换或幂等追加 by:Leftyer dt:2024-08-06 */
func TextEditApply(data []byte, edits []TextEdit) (string, int, error) {
	return kittextedit.Apply(data, edits)
}

/** TextEditValidateAtPath 使用真实项目文件校验修改单是否可执行 by:Leftyer dt:2024-08-06 */
func TextEditValidateAtPath(root, path, operation, raw string, maxBytes int64) error {
	return kittextedit.ValidateAtPath(root, path, operation, raw, maxBytes)
}

/** TextEditFileEdits 多文件修改单中的一个目标文件及其编辑序列 by:Leftyer dt:2024-08-06 */
type TextEditFileEdits = kittextedit.FileEdits

/** TextEditParseProject 解析单文件或多文件（{"files":[{"path":...,"edits":[...]}]}）修改单 by:Leftyer dt:2024-08-06 */
func TextEditParseProject(raw string) ([]TextEditFileEdits, error) {
	return kittextedit.ParseProject(raw)
}

/** TextEditValidateProjectAtPath 试运行修改单：目录目标按多文件逐文件校验 by:Leftyer dt:2024-08-06 */
func TextEditValidateProjectAtPath(root, raw string, maxBytes int64) error {
	entries, err := kittextedit.ParseProject(raw)
	if err != nil {
		return fmt.Errorf(`解析修改单: %w`, err)
	}
	return kittextedit.ValidateProject(root, entries, maxBytes)
}

/** TextEditApplyProject 两阶段应用多文件修改单并返回实际变更文件列表 by:Leftyer dt:2024-08-06 */
func TextEditApplyProject(root string, entries []TextEditFileEdits, maxBytes int64) ([]string, error) {
	return kittextedit.ApplyProject(root, entries, maxBytes)
}

/** TextEditContainsPlaceholder 判断修改内容是否包含禁止执行的占位说明 by:Leftyer dt:2024-08-06 */
func TextEditContainsPlaceholder(value string) bool {
	return kittextedit.ContainsPlaceholder(value)
}

/** LangFindGoCommand 按 PATH、GOROOT 和平台常见目录定位 Go by:Leftyer dt:2024-08-06 */
func LangFindGoCommand() (string, error) {
	return kitlang.FindGoCommand()
}

/** LangGoInstallCandidates 返回当前平台的 Go 常见安装路径 by:Leftyer dt:2024-08-06 */
func LangGoInstallCandidates(name string) []string {
	return kitlang.GoInstallCandidates(name)
}

/**---------------  JSON 读写 --------------- by:Leftyer dt:2024-08-06 */

/** Json-Read by:Leftyer dt:2024-08-06 */
func JsonRead[T any](path string) (*T, error) {
	return kitfile.ReadJSON[T](path)
}

/** Json-Write by:Leftyer dt:2024-08-06 */
func JsonWrite[T any](path string, obj T) error {
	return kitfile.WriteJSON(path, obj)
}

/**---------------  Gob 读写 --------------- by:Leftyer dt:2024-08-06 */

/** Gob-Read by:Leftyer dt:2024-08-06 */
func GobRead[T any](path string) (*T, error) {
	return kitfile.ReadGob[T](path)
}

/** Gob-Write by:Leftyer dt:2024-08-06 */
func GobWrite[T any](path string, obj T) error {
	return kitfile.WriteGob(path, obj)
}

/** morekit_device.go 设备信息与进程启动门面 by:Leftyer dt:2024-08-06 */

/**---------------  设备信息 --------------- by:Leftyer dt:2024-08-06 */

/** Device-GetInfo by:Leftyer dt:2024-08-06 */
func DeviceGetInfo() *host.InfoStat {
	return kitdevice.GetDeviceInfo()
}

/** Device-GetId by:Leftyer dt:2024-08-06 */
func DeviceGetId() string {
	return kitdevice.GetDeviceId()
}

/** Device-GetName by:Leftyer dt:2024-08-06 */
func DeviceGetName() string {
	return kitdevice.GetDeviceName()
}

/** Device-GetBootTime by:Leftyer dt:2024-08-06 */
func DeviceGetBootTime() string {
	return kitdevice.GetBootTime().Format(TimeLayout)
}

/** Device-GetBIOSUUID by:Leftyer dt:2024-08-06 */
func DeviceGetBIOSUUID() string {
	return kitdevice.GetBIOSUUID()
}

/** Device-GetCPUName by:Leftyer dt:2024-08-06 */
func DeviceGetCPUName() string {
	return kitdevice.GetCPUName()
}

/** Device-GetCPUCores by:Leftyer dt:2024-08-06 */
func DeviceGetCPUCores() int {
	return kitdevice.GetCPUCores()
}

/** Device-GetMemoryGB by:Leftyer dt:2024-08-06 */
func DeviceGetMemoryGB() float64 {
	return kitdevice.GetMemoryGB()
}

/** Device-GetDiskTotalGB by:Leftyer dt:2024-08-06 */
func DeviceGetDiskTotalGB() float64 {
	return kitdevice.GetDiskTotalGB()
}

/** Device-GetIPList by:Leftyer dt:2024-08-06 */
func DeviceGetIPList() []string {
	return kitdevice.GetIPList()
}

/** Device-GetMACList by:Leftyer dt:2024-08-06 */
func DeviceGetMACList() []string {
	return kitdevice.GetMACList()
}

/** Device-GetDefaultIP by:Leftyer dt:2024-08-06 */
func DeviceGetDefaultIP() string {
	return kitdevice.GetDefaultIP()
}

/** Process-Start by:Leftyer dt:2024-08-06 */
func ProcessStart(exePath string, args []string, workDir string) error {
	return kitdevice.StartProcess(exePath, args, workDir)
}

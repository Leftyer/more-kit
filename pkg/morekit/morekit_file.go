/* morekit_file.go 文件、目录、JSON/Gob 与文本修改门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"fmt"
	"mime/multipart"
	"os"

	"gitee.com/Leftyer/more-kit/internal/kitfile"
	"gitee.com/Leftyer/more-kit/internal/kitlang"
	"gitee.com/Leftyer/more-kit/internal/kittextedit"
)

/*---------------  File Area ---------------*/

type (
	/* File-Config by:Leftyer dt:2025-11-01 */
	FileConfig = kitfile.FileConfig
	/* File-UploadResult by:Leftyer dt:2025-11-01 */
	UploadResult = kitfile.UploadResult
)

/* File-IsExist 已废弃，语义是"路径存在"但不区分文件与目录，请改用 PathExists by:Leftyer dt:2025-11-01 */
func FileIsExist(path string) bool {
	return kitfile.PathExists(path)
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

/* Folder-IsExist 已废弃，它会创建目录并按 isClear 清空内容；只判断存在请用 DirExists by:Leftyer dt:2025-11-01 */
func FolderIsExist(path string, isClear int) bool {
	return kitfile.IsFolderExist(path, isClear)
}

/** PathExists 判断路径是否存在（文件或目录皆可），空串判否 */
func PathExists(path string) bool {
	return kitfile.PathExists(path)
}

/** DirExists 判断是否为已存在目录，不创建不清理 */
func DirExists(path string) bool {
	return kitfile.DirExists(path)
}

/** ExpandEnvPath 展开 %VAR% 与 $VAR 两种写法，未定义变量保持原样 */
func ExpandEnvPath(raw string) string {
	return kitfile.ExpandEnvPath(raw)
}

/* Folder-Copy by:Leftyer dt:2025-11-01 */
func FolderCopy(src, dst string) error {
	return kitfile.CopyFolder(src, dst)
}

/* Folder-Clear by:Leftyer dt:2025-11-01 */
func FolderClear(path string) error {
	return kitfile.ClearFolder(path)
}

/* File-UploadWithConfig by:Leftyer dt:2025-11-01 */
func FileUploadWithConfig(
	cfg kitfile.FileConfig, subDir string, file *multipart.FileHeader,
) (*kitfile.UploadResult, error) {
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

/** TextEditFileEdits 多文件修改单中的一个目标文件及其编辑序列 */
type TextEditFileEdits = kittextedit.FileEdits

/** TextEditParseProject 解析单文件或多文件（{"files":[{"path":...,"edits":[...]}]}）修改单 */
func TextEditParseProject(raw string) ([]TextEditFileEdits, error) {
	return kittextedit.ParseProject(raw)
}

/** TextEditValidateProjectAtPath 试运行修改单：目录目标按多文件逐文件校验 */
func TextEditValidateProjectAtPath(root, raw string, maxBytes int64) error {
	entries, err := kittextedit.ParseProject(raw)
	if err != nil {
		return fmt.Errorf("解析修改单: %w", err)
	}
	return kittextedit.ValidateProject(root, entries, maxBytes)
}

/** TextEditApplyProject 两阶段应用多文件修改单并返回实际变更文件列表 */
func TextEditApplyProject(root string, entries []TextEditFileEdits, maxBytes int64) ([]string, error) {
	return kittextedit.ApplyProject(root, entries, maxBytes)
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

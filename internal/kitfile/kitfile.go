/* kitfile.go File-define by:Leftyer dt:2025-11-01 */

package kitfile

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

/* 目录与文件的默认权限位，避免 0755/0644 在写入路径中重复出现 */
const (
	dirPerm  = 0755
	filePerm = 0644
)

/* FileConfig: upload behavior configuration by:Leftyer dt:2025-11-01 */
type FileConfig struct {
	UploadRoot         string /* Final storage root directory (required) */
	TempDir            string /* Temp directory; defaults to ${UploadRoot}/temp when empty */
	MaxSize            int64  /* Max upload size in bytes, default 15GB */
	SmallFileThreshold int64  /* Small-file threshold in bytes, default 10MB */
	UploadMode         int    /* 0:auto 1:force small-file 2:force large-file */
}

/* UploadResult: metadata returned after a successful upload by:Leftyer dt:2025-11-01 */
type UploadResult struct {
	OriginName string  `json:"originName"` /* Original client filename */
	SavedName  string  `json:"savedName"`  /* Server-side stored filename */
	SavePath   string  `json:"savePath"`   /* Relative path under UploadRoot (includes filename) */
	Size       int64   `json:"size"`       /* File size in bytes */
	Duration   float64 `json:"duration"`   /* Upload elapsed time in milliseconds */
}

/* Ensure folder exists; create if missing. isClear=1 purges existing contents by:Leftyer dt:2025-11-01 */
func IsFolderExist(path string, isClear int) bool {
	if st, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return os.MkdirAll(path, os.ModePerm) == nil
		}
		return false
	} else if !st.IsDir() {
		return false
	}

	if isClear == 1 {
		entries, err := os.ReadDir(path)
		if err != nil {
			return false
		}
		for _, e := range entries {
			if os.RemoveAll(filepath.Join(path, e.Name())) != nil {
				return false
			}
		}
	}
	return true
}

/* Recursively copy directory tree from src to dst by:Leftyer dt:2025-11-01 */
func CopyFolder(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return fmt.Errorf("遍历目录 %s 的 %s: %w", src, path, err)
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return fmt.Errorf("计算 %s 相对 %s 的路径: %w", path, src, err)
		}
		target := filepath.Join(dst, rel)

		switch {
		case info.IsDir():
			return os.MkdirAll(target, info.Mode())
		default:
			return CopyFileBuffered(path, target)
		}
	})
}

/* Remove all contents inside path, then recreate the empty directory by:Leftyer dt:2025-11-01 */
func ClearFolder(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("清空目录 %s: %w", path, err)
	}
	return os.MkdirAll(path, dirPerm)
}

/* PathExists 判断路径是否存在（文件或目录皆可），空串直接判否 by:Leftyer dt:2026-12-03 */
func PathExists(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

/* DirExists 判断路径是否为已存在目录，不创建不清理 by:Leftyer dt:2026-12-03 */
func DirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

/* envExpandPass %VAR% 展开轮数，覆盖 PATH 这类嵌套写法 by:Leftyer dt:2026-12-03 */
const envExpandPass = 6

/* ExpandEnvPath 同时展开 %VAR% 与 $VAR 两种写法，未定义的变量保持原样而不是被吞成空串 by:Leftyer dt:2026-12-03 */
func ExpandEnvPath(raw string) string {
	value := raw
	/* 一轮只换一个 %VAR%，最多 envExpandPass 轮 */
	for range envExpandPass {
		head, rest, ok := strings.Cut(value, "%")
		if !ok {
			break
		}
		name, tail, ok := strings.Cut(rest, "%")
		if !ok {
			break
		}
		if replacement, found := os.LookupEnv(name); found {
			value = head + replacement + tail
			continue
		}
		/* 未定义变量用 NUL 占位冻结，最后还原成 % */
		value = head + "\x00" + name + "\x00" + tail
	}
	return strings.ReplaceAll(os.ExpandEnv(value), "\x00", "%")
}

/* Copy a single file (non-buffered, legacy helper) by:Leftyer dt:2025-11-01 */
func CopyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), dirPerm); err != nil {
		return fmt.Errorf("创建目标目录 %s: %w", filepath.Dir(dst), err)
	}
	s, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("打开源文件 %s: %w", src, err)
	}
	defer func() { _ = s.Close() }()

	d, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, filePerm)
	if err != nil {
		return fmt.Errorf("创建目标文件 %s: %w", dst, err)
	}
	_, err = io.Copy(d, s)
	_ = d.Close()
	if err != nil {
		return fmt.Errorf("复制 %s 到 %s: %w", src, dst, err)
	}
	return nil
}

/* Copy a single file with 1MB streaming buffer by:Leftyer dt:2026-10-13 */
func CopyFileBuffered(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), dirPerm); err != nil {
		return fmt.Errorf("创建目标目录 %s: %w", filepath.Dir(dst), err)
	}
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("打开源文件 %s: %w", src, err)
	}
	defer func() { _ = in.Close() }()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, filePerm)
	if err != nil {
		return fmt.Errorf("创建目标文件 %s: %w", dst, err)
	}
	defer func() { _ = out.Close() }()

	buf := make([]byte, 1024*1024)
	_, err = io.CopyBuffer(out, in, buf)
	if err != nil {
		return fmt.Errorf("流式复制 %s 到 %s: %w", src, dst, err)
	}
	return nil
}

/* Read entire small file and return as string by:Leftyer dt:2025-11-01 */
func ReadFile(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	return string(data), err
}

/* Read large file via io.ReadAll (opens handle explicitly) by:Leftyer dt:2026-08-07 */
func ReadLargeFile(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("打开待读文件 %s: %w", filePath, err)
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(file)
	return string(data), err
}

/* Write content; append when isAppend=true, truncate otherwise by:Leftyer dt:2025-11-01 */
func WriteFile(filePath string, content string, isAppend bool) error {
	if isAppend {
		f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, filePerm)
		if err != nil {
			return fmt.Errorf("打开追加写入文件 %s: %w", filePath, err)
		}
		defer func() { _ = f.Close() }()
		_, err = f.WriteString(content)
		if err != nil {
			return fmt.Errorf("追加写入 %s: %w", filePath, err)
		}
		return nil
	}
	return os.WriteFile(filePath, []byte(content), filePerm)
}

/* Decode JSON file into typed struct T by:Leftyer dt:2025-11-01 */
func ReadJSON[T any](path string) (*T, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var zero T
	err = json.Unmarshal(b, &zero)
	return &zero, err
}

/* Marshal typed struct T to indented JSON and write to disk by:Leftyer dt:2025-11-01 */
func WriteJSON[T any](path string, obj T) error {
	b, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化 JSON 文件 %s: %w", path, err)
	}
	return os.WriteFile(path, b, filePerm)
}

/* Decode gob-encoded file into typed struct T by:Leftyer dt:2025-03-10 */
func ReadGob[T any](path string) (*T, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	var t T
	if err := gob.NewDecoder(f).Decode(&t); err != nil {
		return nil, err
	}
	return &t, nil
}

/* Encode typed struct T as gob and write to disk by:Leftyer dt:2025-03-10 */
func WriteGob[T any](path string, v T) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("创建 gob 文件 %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	return gob.NewEncoder(f).Encode(v)
}

/* Orchestrate multipart upload: validate / stage / route by size / return UploadResult by:Leftyer dt:2025-11-01 */
func UploadFile(cfg FileConfig, subDir string, file *multipart.FileHeader) (*UploadResult, error) {
	start := time.Now()

	if file == nil {
		return nil, fmt.Errorf("上传文件为空")
	}
	if cfg.UploadRoot == "" {
		return nil, fmt.Errorf("UploadRoot不能为空")
	}
	if cfg.MaxSize == 0 {
		cfg.MaxSize = 15 << 30
	}
	if cfg.SmallFileThreshold == 0 {
		cfg.SmallFileThreshold = 10 << 20
	}
	if cfg.TempDir == "" {
		cfg.TempDir = filepath.Join(cfg.UploadRoot, "temp")
	}

	if file.Size > cfg.MaxSize {
		return nil, fmt.Errorf("文件大小超过限制（最大%d字节）", cfg.MaxSize)
	}

	/* subDir 来自调用方，必须保证拼出来仍落在 UploadRoot 内，拦住 ../ 越界写 */
	uploadPath := filepath.Join(cfg.UploadRoot, filepath.Clean(subDir))
	rel, err := filepath.Rel(cfg.UploadRoot, uploadPath)
	if filepath.IsAbs(subDir) || err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("上传子目录不合法")
	}
	if !IsFolderExist(uploadPath, 0) {
		return nil, fmt.Errorf("上传目录创建失败")
	}
	if !IsFolderExist(cfg.TempDir, 0) {
		return nil, fmt.Errorf("临时目录创建失败")
	}

	ext := filepath.Ext(file.Filename)
	savedName := generateUploadFileName(ext)
	finalPath := filepath.Join(uploadPath, savedName)

	switch cfg.UploadMode {
	case 1:
		if err := uploadSmallFile(file, finalPath); err != nil {
			return nil, err
		}
	case 2:
		if err := uploadLargeFile(file, cfg.TempDir, finalPath, savedName); err != nil {
			return nil, err
		}
	default:
		if file.Size <= cfg.SmallFileThreshold {
			if err := uploadSmallFile(file, finalPath); err != nil {
				return nil, err
			}
		} else {
			if err := uploadLargeFile(file, cfg.TempDir, finalPath, savedName); err != nil {
				return nil, err
			}
		}
	}

	return &UploadResult{
		OriginName: file.Filename,
		SavedName:  savedName,
		SavePath:   filepath.Join(subDir, savedName),
		Size:       file.Size,
		Duration:   float64(time.Since(start).Milliseconds()),
	}, nil
}

/* In-memory buffered upload for small files by:Leftyer dt:2025-11-01 */
func uploadSmallFile(file *multipart.FileHeader, dst string) error {
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("打开上传文件 %s: %w", file.Filename, err)
	}
	defer func() { _ = src.Close() }()

	buf := new(bytes.Buffer)
	if _, err := io.Copy(buf, src); err != nil {
		return fmt.Errorf("读入上传文件 %s: %w", file.Filename, err)
	}
	return os.WriteFile(dst, buf.Bytes(), 0o600)
}

/* Stream to .part then atomic rename; fallback to copy on cross-fs by:Leftyer dt:2025-11-01 */
func uploadLargeFile(file *multipart.FileHeader, tempDir, finalPath, fileName string) error {
	partPath := filepath.Join(tempDir, fileName+".part")

	tmpFile, err := os.Create(partPath)
	if err != nil {
		return fmt.Errorf("创建临时分片文件 %s: %w", partPath, err)
	}
	defer func() { _ = tmpFile.Close() }()

	src, err := file.Open()
	if err != nil {
		_ = os.Remove(partPath)
		return fmt.Errorf("打开上传文件 %s: %w", file.Filename, err)
	}
	defer func() { _ = src.Close() }()

	if _, err := io.Copy(tmpFile, src); err != nil {
		_ = os.Remove(partPath)
		return fmt.Errorf("写入临时分片文件 %s: %w", partPath, err)
	}

	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(partPath)
		return fmt.Errorf("关闭临时分片文件 %s: %w", partPath, err)
	}

	if err := os.Rename(partPath, finalPath); err != nil {
		if err := CopyFile(partPath, finalPath); err != nil {
			_ = os.Remove(partPath)
			return fmt.Errorf("分片 %s 落盘到 %s: %w", partPath, finalPath, err)
		}
		_ = os.Remove(partPath)
	}
	return nil
}

/* Build unique stored filename using base36(nanotime)+ext by:Leftyer dt:2025-11-01 */
func generateUploadFileName(ext string) string {
	return strconv.FormatInt(time.Now().UnixNano(), 36) + ext
}

/* Build date-prefixed filename (YYYY_MM_DD.ext) by:Leftyer dt:2025-11-01 */
func BuildFileName(ext string) string {
	dateStr := time.Now().Format("2006_01_02")
	return dateStr + ext
}

/* Sanitize illegal filename chars; fallback to "export" when empty by:Leftyer dt:2026-09-21 */
func SafeFileName(name string) string {
	name = strings.NewReplacer(
		"/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_",
	).Replace(name)
	if name == "" {
		return "export"
	}
	return name
}

/* Return an append-only logger closure; write failures fall back to stderr by:Leftyer dt:2026-10-13 */
func FileLogger(logPath string) func(format string, args ...any) {
	return func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		if err := WriteFile(logPath, msg+"\n", true); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "[more-kit] 写日志 %s 失败: %v；原始日志: %s\n", logPath, err, msg)
		}
	}
}

/*
 * kitFile.go File-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package kitFile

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

/* File-config-difine by:Leftyer dt:2025-11-01 */
type FileConfig struct {
	UploadRoot         string /* 最终存储根目录（必填）*/
	TempDir            string /* 临时目录：为空时默认用 ${UploadRoot}/temp */
	MaxSize            int64  /* 最大上传大小（字节，默认15GB）*/
	SmallFileThreshold int64  /* 小文件阈值（字节，默认10MB）*/
	UploadMode         int    /* 0:自动 1:强制小文件 2:强制大文件 */
}

/* Upload-result-difine by:Leftyer dt:2025-11-01 */
type UploadResult struct {
	OriginName string  `json:"originName"` /* 原始文件名 */
	SavedName  string  `json:"savedName"`  /* 服务器保存的文件名 */
	SavePath   string  `json:"savePath"`   /* 相对UploadRoot的存储路径（含文件名） */
	Size       int64   `json:"size"`       /* 文件大小（字节） */
	Duration   float64 `json:"duration"`   /* 上传耗时（毫秒） */
}

/* Folder-IsExist-difine by:Leftyer dt:2025-11-01 */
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
		entries, _ := os.ReadDir(path)
		for _, e := range entries {
			if os.RemoveAll(filepath.Join(path, e.Name())) != nil {
				return false
			}
		}
	}
	return true
}

/* Folder-Copy-difine by:Leftyer dt:2025-11-01 */
func CopyFolder(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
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

/* Folder-Clear-difine by:Leftyer dt:2025-11-01 */
func ClearFolder(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	if err := os.RemoveAll(path); err != nil {
		return err
	}
	return os.MkdirAll(path, 0755)
}

/* File-IsExist-difine by:Leftyer dt:2025-11-01 */
func IsFileExist(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

/* File-Copy-difine by:Leftyer dt:2025-11-01 */
func CopyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	s, err := os.Open(src)
	if err != nil {
		return err
	}
	defer s.Close()

	d, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	_, err = io.Copy(d, s)
	d.Close()
	return err
}

/* File-CopyBuffered-difine by:Leftyer dt:2026-10-13 1MB缓冲流式复制 */
func CopyFileBuffered(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer out.Close()

	buf := make([]byte, 1024*1024)
	_, err = io.CopyBuffer(out, in, buf)
	return err
}

/* File-Read-difine by:Leftyer dt:2025-11-01 */
func ReadFile(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	return string(data), err
}

/* File-ReadLarge-difine by:Leftyer dt:2026-08-07 */
func ReadLargeFile(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	return string(data), err
}

/* File-Write-difine by:Leftyer dt:2025-11-01 */
func WriteFile(filePath string, content string, isAppend bool) error {
	if isAppend {
		f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = f.WriteString(content)
		return err
	}
	return os.WriteFile(filePath, []byte(content), 0644)
}

/* File-Read-Json-difine by:Leftyer dt:2025-11-01 */
func ReadJSON[T any](path string) (*T, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var zero T
	err = json.Unmarshal(b, &zero)
	return &zero, err
}

/* File-Write-Json-difine by:Leftyer dt:2025-11-01 */
func WriteJSON[T any](path string, obj T) error {
	b, _ := json.MarshalIndent(obj, "", "  ")
	return os.WriteFile(path, []byte(b), 0644)
}

/* 读Gob 文件 by:Leftyer dt:2025-03-10 */
func ReadGob[T any](path string) (*T, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var t T
	if err := gob.NewDecoder(f).Decode(&t); err != nil {
		return nil, err
	}
	return &t, nil
}

/* 写Gob 文件 by:Leftyer dt:2025-03-10 */
func WriteGob[T any](path string, v T) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return gob.NewEncoder(f).Encode(v)
}

/* UploadFile-difine by:Leftyer dt:2025-11-01 */
func UploadFile(cfg FileConfig, subDir string, file *multipart.FileHeader) (*UploadResult, error) {
	start := time.Now()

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

	uploadPath := filepath.Join(cfg.UploadRoot, subDir)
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

/* uploadSmallFile-difine by:Leftyer dt:2025-11-01 */
func uploadSmallFile(file *multipart.FileHeader, dst string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	buf := new(bytes.Buffer)
	if _, err := io.Copy(buf, src); err != nil {
		return err
	}
	return os.WriteFile(dst, buf.Bytes(), 0600)
}

/* uploadLargeFile-difine by:Leftyer dt:2025-11-01 */
func uploadLargeFile(file *multipart.FileHeader, tempDir, finalPath, fileName string) error {
	partPath := filepath.Join(tempDir, fileName+".part")

	tmpFile, err := os.Create(partPath)
	if err != nil {
		return err
	}
	defer tmpFile.Close()

	src, err := file.Open()
	if err != nil {
		os.Remove(partPath)
		return err
	}
	defer src.Close()

	if _, err := io.Copy(tmpFile, src); err != nil {
		os.Remove(partPath)
		return err
	}

	tmpFile.Close()

	if err := os.Rename(partPath, finalPath); err != nil {
		if err := CopyFile(partPath, finalPath); err != nil {
			os.Remove(partPath)
			return err
		}
		os.Remove(partPath)
	}
	return nil
}

/* generateUploadFileName-difine by:Leftyer dt:2025-11-01 */
func generateUploadFileName(ext string) string {
	return strconv.FormatInt(time.Now().UnixNano(), 36) + ext
}

/* 文件名-difine by:Leftyer dt:2025-11-01 */
func BuildFileName(ext string) string {
	dateStr := time.Now().Format("2006_01_02")
	return dateStr + ext
}

/* File-SafeName-difine by:Leftyer dt:2026-09-21 替换文件名非法字符，空名回退 export */
func SafeFileName(name string) string {
	name = strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_").Replace(name)
	if name == "" {
		return "export"
	}
	return name
}

/* File-Logger-difine by:Leftyer dt:2026-10-13 创建追加写日志函数（每次自动换行，写入失败 panic） */
func FileLogger(logPath string) func(format string, args ...any) {
	return func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		if err := WriteFile(logPath, msg+"\n", true); err != nil {
			panic(err)
		}
	}
}

/** kitfile.go 文件与上传处理 by:Leftyer dt:2024-08-06 */

package kitfile

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

/** 目录与文件的默认权限位，避免 0755/0644 在写入路径中重复出现 by:Leftyer dt:2024-08-06 */
const (
	dirPerm  = 0755
	filePerm = 0644
)

/** 上传行为配置 by:Leftyer dt:2024-08-06 */
type FileConfig struct {
	UploadRoot         string /** 最终存储根目录（必填） by:Leftyer dt:2026-12-23 */
	TempDir            string /** 临时目录，空则取 ${UploadRoot}/temp by:Leftyer dt:2026-12-23 */
	MaxSize            int64  /** 上传大小上限（字节），默认 15GB by:Leftyer dt:2026-12-23 */
	SmallFileThreshold int64  /** 小文件阈值（字节），默认 10MB by:Leftyer dt:2026-12-23 */
	UploadMode         int    /** 0 自动 1 强制小文件 2 强制大文件 by:Leftyer dt:2026-12-23 */
}

/** 上传成功后的元信息 by:Leftyer dt:2024-08-06 */
type UploadResult struct {
	OriginName string  `json:"originName"` /** 客户端原始文件名 by:Leftyer dt:2026-12-23 */
	SavedName  string  `json:"savedName"`  /** 服务端存储文件名 by:Leftyer dt:2026-12-23 */
	SavePath   string  `json:"savePath"`   /** 相对 UploadRoot 的路径（含文件名） by:Leftyer dt:2026-12-23 */
	Size       int64   `json:"size"`       /** 文件大小（字节） by:Leftyer dt:2026-12-23 */
	Duration   float64 `json:"duration"`   /** 上传耗时（毫秒） by:Leftyer dt:2026-12-23 */
}

/** 确保目录存在，缺失则创建；isClear=1 时先清空原有内容 by:Leftyer dt:2024-08-06 */
func IsFolderExist(path string, isClear int) bool {
	st, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return os.MkdirAll(path, dirPerm) == nil
		}
		return false
	}
	if !st.IsDir() {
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

/** 递归复制整棵目录树 by:Leftyer dt:2024-08-06 */
func CopyFolder(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return fmt.Errorf(`遍历目录 %s 的 %s: %w`, src, path, err)
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return fmt.Errorf(`计算 %s 相对 %s 的路径: %w`, path, src, err)
		}
		target := filepath.Join(dst, rel)

		switch {
		case info.IsDir():
			return os.MkdirAll(target, info.Mode())
		case info.Mode()&os.ModeSymlink != 0:
			return nil
		default:
			return CopyFileBuffered(path, target)
		}
	})
}

/** 清空目录的护栏：拒绝根目录与一级目录，避免调用方传入空串或盘符时清空整盘 by:Leftyer dt:2026-12-20 */
func guardWipePath(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf(`解析待清空目录 %s: %w`, path, err)
	}
	clean := filepath.Clean(abs)
	rest := strings.Trim(clean[len(filepath.VolumeName(clean)):], `/\`)
	if rest == `` || !strings.ContainsRune(rest, filepath.Separator) {
		return fmt.Errorf(`拒绝清空根目录或一级目录 %s`, abs)
	}
	return nil
}

/** 清空目录内全部内容后重建空目录，目录不存在时直接创建 by:Leftyer dt:2024-08-06 */
func ClearFolder(path string) error {
	if err := guardWipePath(path); err != nil {
		return err
	}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return os.MkdirAll(path, dirPerm)
	}
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf(`清空目录 %s: %w`, path, err)
	}
	return os.MkdirAll(path, dirPerm)
}

/** 判断路径是否存在 by:Leftyer dt:2024-08-06 */
func PathExists(path string) bool {
	if strings.TrimSpace(path) == `` {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

/** 判断路径是否为已存在目录 by:Leftyer dt:2024-08-06 */
func DirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

/** %VAR% 展开轮数，覆盖 PATH 这类嵌套写法 by:Leftyer dt:2024-08-06 */
const envExpandPass = 6

/** 同时展开 %VAR% 与 $VAR 两种写法，未定义的变量保持原样而不是被吞成空串 by:Leftyer dt:2024-08-06 */
func ExpandEnvPath(raw string) string {
	value := raw
	for range envExpandPass {
		head, rest, ok := strings.Cut(value, `%`)
		if !ok {
			break
		}
		name, tail, ok := strings.Cut(rest, `%`)
		if !ok {
			break
		}
		if replacement, found := os.LookupEnv(name); found {
			value = head + replacement + tail
			continue
		}
		value = head + "\x00" + name + "\x00" + tail
	}
	return strings.ReplaceAll(os.ExpandEnv(value), "\x00", `%`)
}

/** 复制单个文件 by:Leftyer dt:2024-08-06 */
func CopyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), dirPerm); err != nil {
		return fmt.Errorf(`创建目标目录 %s: %w`, filepath.Dir(dst), err)
	}
	s, err := os.Open(src)
	if err != nil {
		return fmt.Errorf(`打开源文件 %s: %w`, src, err)
	}
	defer func() { _ = s.Close() }()

	d, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, filePerm)
	if err != nil {
		return fmt.Errorf(`创建目标文件 %s: %w`, dst, err)
	}
	_, err = io.Copy(d, s)
	if err != nil {
		_ = d.Close()
		return fmt.Errorf(`复制 %s 到 %s: %w`, src, dst, err)
	}
	/** Close 才是刷盘点，忽略它会让磁盘满时"复制成功"变成半截文件 by:Leftyer dt:2026-12-20 */
	if err := d.Close(); err != nil {
		return fmt.Errorf(`关闭目标文件 %s: %w`, dst, err)
	}
	return nil
}

/** 带 1MB 缓冲区流式复制单个文件 by:Leftyer dt:2024-08-06 */
func CopyFileBuffered(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), dirPerm); err != nil {
		return fmt.Errorf(`创建目标目录 %s: %w`, filepath.Dir(dst), err)
	}
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf(`打开源文件 %s: %w`, src, err)
	}
	defer func() { _ = in.Close() }()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, filePerm)
	if err != nil {
		return fmt.Errorf(`创建目标文件 %s: %w`, dst, err)
	}
	buf := make([]byte, 1024*1024)
	if _, err := io.CopyBuffer(out, in, buf); err != nil {
		_ = out.Close()
		return fmt.Errorf(`流式复制 %s 到 %s: %w`, src, dst, err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf(`关闭目标文件 %s: %w`, dst, err)
	}
	return nil
}

/** 读整个小文件返回字符串 by:Leftyer dt:2024-08-06 */
func ReadFile(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	return string(data), err
}

/** 读大文件，经 io.ReadAll 显式打开句柄 by:Leftyer dt:2024-08-06 */
func ReadLargeFile(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return ``, fmt.Errorf(`打开待读文件 %s: %w`, filePath, err)
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(file)
	return string(data), err
}

/** 写内容：isAppend 为真追加，否则覆盖 by:Leftyer dt:2024-08-06 */
func WriteFile(filePath string, content string, isAppend bool) error {
	if isAppend {
		f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, filePerm)
		if err != nil {
			return fmt.Errorf(`打开追加写入文件 %s: %w`, filePath, err)
		}
		defer func() { _ = f.Close() }()
		_, err = f.WriteString(content)
		if err != nil {
			return fmt.Errorf(`追加写入 %s: %w`, filePath, err)
		}
		return nil
	}
	return WriteAtomic(filePath, []byte(content), filePerm)
}

/** 把 JSON 文件解到指定结构体 by:Leftyer dt:2024-08-06 */
func ReadJSON[T any](path string) (*T, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var zero T
	err = json.Unmarshal(b, &zero)
	return &zero, err
}

/** 把结构体序列化成带缩进的 JSON 落盘 by:Leftyer dt:2024-08-06 */
func WriteJSON[T any](path string, obj T) error {
	b, err := json.MarshalIndent(obj, ``, `  `)
	if err != nil {
		return fmt.Errorf(`序列化 JSON 文件 %s: %w`, path, err)
	}
	return WriteAtomic(path, b, filePerm)
}

/** 把 gob 编码文件解到指定结构体 by:Leftyer dt:2024-08-06 */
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

/** 把结构体以 gob 编码落盘 by:Leftyer dt:2024-08-06 */
func WriteGob[T any](path string, v T) error {
	buf := new(bytes.Buffer)
	if err := gob.NewEncoder(buf).Encode(v); err != nil {
		return fmt.Errorf(`编码 gob 文件 %s: %w`, path, err)
	}
	return WriteAtomic(path, buf.Bytes(), filePerm)
}

/** 上传总入口 by:Leftyer dt:2024-08-06 */
func UploadFile(cfg FileConfig, subDir string, file *multipart.FileHeader) (*UploadResult, error) {
	start := time.Now()

	if file == nil {
		return nil, fmt.Errorf(`上传文件为空`)
	}
	if cfg.UploadRoot == `` {
		return nil, fmt.Errorf(`UploadRoot不能为空`)
	}
	if cfg.MaxSize == 0 {
		cfg.MaxSize = 15 << 30
	}
	if cfg.SmallFileThreshold == 0 {
		cfg.SmallFileThreshold = 10 << 20
	}
	if cfg.TempDir == `` {
		cfg.TempDir = filepath.Join(cfg.UploadRoot, `temp`)
	}

	if file.Size > cfg.MaxSize {
		return nil, fmt.Errorf(`文件大小超过限制（最大%d字节）`, cfg.MaxSize)
	}

	uploadPath := filepath.Join(cfg.UploadRoot, filepath.Clean(subDir))
	rel, err := filepath.Rel(cfg.UploadRoot, uploadPath)
	if filepath.IsAbs(subDir) || err != nil || rel == `..` || strings.HasPrefix(rel, `..`+string(filepath.Separator)) {
		return nil, fmt.Errorf(`上传子目录不合法`)
	}
	if !IsFolderExist(uploadPath, 0) {
		return nil, fmt.Errorf(`上传目录创建失败`)
	}
	if !IsFolderExist(cfg.TempDir, 0) {
		return nil, fmt.Errorf(`临时目录创建失败`)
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

	/** UploadResult 的 SavePath 用 Clean 后的相对路径回填 by:Leftyer dt:2024-08-06 */
	return &UploadResult{OriginName: file.Filename, SavedName: savedName, SavePath: filepath.Join(rel, savedName), Size: file.Size, Duration: float64(time.Since(start).Milliseconds())}, nil
}

/** 小文件直接流式落盘 by:Leftyer dt:2024-08-06 */
func uploadSmallFile(file *multipart.FileHeader, dst string) error {
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf(`打开上传文件 %s: %w`, file.Filename, err)
	}
	defer func() { _ = src.Close() }()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf(`创建目标文件 %s: %w`, dst, err)
	}
	if _, err := io.Copy(out, src); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return fmt.Errorf(`写入上传文件 %s: %w`, dst, err)
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(dst)
		return fmt.Errorf(`关闭上传文件 %s: %w`, dst, err)
	}
	return nil
}

/** 流式写 .part 再原子改名，跨盘时回退整文件复制 by:Leftyer dt:2024-08-06 */
func uploadLargeFile(file *multipart.FileHeader, tempDir, finalPath, fileName string) error {
	partPath := filepath.Join(tempDir, fileName+`.part`)

	tmpFile, err := os.OpenFile(partPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf(`创建临时分片文件 %s: %w`, partPath, err)
	}
	defer func() { _ = tmpFile.Close() }()

	src, err := file.Open()
	if err != nil {
		_ = os.Remove(partPath)
		return fmt.Errorf(`打开上传文件 %s: %w`, file.Filename, err)
	}
	defer func() { _ = src.Close() }()

	if _, err := io.Copy(tmpFile, src); err != nil {
		_ = os.Remove(partPath)
		return fmt.Errorf(`写入临时分片文件 %s: %w`, partPath, err)
	}

	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(partPath)
		return fmt.Errorf(`关闭临时分片文件 %s: %w`, partPath, err)
	}

	if err := os.Rename(partPath, finalPath); err != nil {
		if err := CopyFile(partPath, finalPath); err != nil {
			_ = os.Remove(partPath)
			return fmt.Errorf(`分片 %s 落盘到 %s: %w`, partPath, finalPath, err)
		}
		_ = os.Remove(partPath)
	}
	return nil
}

/** 纳秒时间戳 base36 加 4 位随机码与扩展名 by:Leftyer dt:2024-08-06 */
func generateUploadFileName(ext string) string {
	return strconv.FormatInt(time.Now().UnixNano(), 36) + `-` + strconv.FormatUint(uint64(rand.Uint32()%0x10000), 16) + ext
}

/** 生成日期前缀文件名（YYYY_MM_DD.ext） by:Leftyer dt:2024-08-06 */
func BuildFileName(ext string) string {
	dateStr := time.Now().Format(`2006_01_02`)
	return dateStr + ext
}

/** Windows 设备名，落到磁盘上会变成对设备的访问而不是文件 by:Leftyer dt:2024-08-06 */
var winReservedNames = map[string]bool{
	`CON`: true, `PRN`: true, `AUX`: true, `NUL`: true,
	`COM1`: true, `COM2`: true, `COM3`: true, `COM4`: true, `COM5`: true, `COM6`: true, `COM7`: true, `COM8`: true, `COM9`: true,
	`LPT1`: true, `LPT2`: true, `LPT3`: true, `LPT4`: true, `LPT5`: true, `LPT6`: true, `LPT7`: true, `LPT8`: true, `LPT9`: true,
}

/** 单段文件名长度上限：Windows 单段 255，留出 ".part" 与临时前缀的余量 by:Leftyer dt:2024-08-06 */
const safeNameMaxRunes = 100

/** 清理非法文件名字符 by:Leftyer dt:2024-08-06 */
func SafeFileName(name string) string {
	name = strings.NewReplacer(`/`, `_`, `\`, `_`, `:`, `_`, `*`, `_`, `?`, `_`, `"`, `_`, `<`, `_`, `>`, `_`, `|`, `_`).Replace(name)
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	name = strings.TrimRight(name, `. `)
	if name == `` || strings.Trim(name, `.`) == `` {
		return `export`
	}
	if base, _, _ := strings.Cut(name, `.`); winReservedNames[strings.ToUpper(base)] {
		return `export`
	}
	return clipFileName(name)
}

/** 超长名按扩展名保留后缀 by:Leftyer dt:2024-08-06 */
func clipFileName(name string) string {
	runes := []rune(name)
	if len(runes) <= safeNameMaxRunes {
		return name
	}
	ext := []rune(filepath.Ext(name))
	if len(ext) > safeNameMaxRunes/4 {
		ext = nil
	}
	keep := safeNameMaxRunes - len(ext)
	return string(runes[:keep]) + string(ext)
}

/** 返回追加写日志的闭包，写失败回退标准错误 by:Leftyer dt:2024-08-06 */
func FileLogger(logPath string) func(format string, args ...any) {
	return func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		if err := WriteFile(logPath, msg+"\n", true); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, `[more-kit] 写日志`, logPath, `失败:`, err, `；原始日志:`, msg)
		}
	}
}

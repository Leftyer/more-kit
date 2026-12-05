/* morekit_File_test.go 文件目录、JSON/Gob 读写、上传与文本修改用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitfile"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* 文件用例的工作目录名与 bench 标记 */
const (
	fileBenchDir = "bench"
	fileNewDir   = "new"
)

/* init 创建用例共用的临时目录 by:Leftyer dt:2024-08-06 */
func init() {
	_ = os.MkdirAll(tmp, 0o755)
}

/* TestUnit-FolderIsExist by:Leftyer dt:2024-08-06 */
func TestFolderIsExist(t *testing.T) {
	fmt.Println(`========== TestFolderIsExist Begin ==========`)
	fmt.Printf(`FolderPath:=>%s`+"\n", tmp)
	fmt.Printf(`IsExist:=>%t`+"\n", morekit.FolderIsExist(tmp, 0))
	fmt.Println(`========== TestFolderIsExist End ==========`)
}

/* TestBenchmark-FolderIsExist by:Leftyer dt:2024-08-06 */
func BenchmarkFolderIsExist(b *testing.B) {
	fmt.Println(`========== BenchmarkFolderIsExist Begin ==========`)
	_ = os.MkdirAll(tmp, 0o755)
	defer func() { _ = os.RemoveAll(tmp) }()
	for b.Loop() {
		_ = morekit.FolderIsExist(tmp, 0)
	}
	fmt.Println(`========== BenchmarkFolderIsExist End ==========`)
}

/* TestUnit-FolderCopy by:Leftyer dt:2024-08-06 */
func TestFolderCopy(t *testing.T) {
	fmt.Println(`========== TestFolderCopy Begin ==========`)
	src := filepath.Join(tmp, "input")
	dst := filepath.Join(tmp, "output")
	_ = os.MkdirAll(filepath.Join(src, "sub"), 0o755)
	_ = os.WriteFile(filepath.Join(src, "f.txt"), []byte("test"), 0o644)

	fmt.Printf(`SourcePath:=>%s`+"\n", src)
	fmt.Printf(`TargetPath:=>%s`+"\n", dst)
	if err := morekit.FolderCopy(src, dst); err != nil {
		t.Fatal(err)
	}
	fmt.Println(`Copied:=>Success`)
	fmt.Println(`========== TestFolderCopy End ==========`)
}

/* TestBenchmark-FolderCopy by:Leftyer dt:2024-08-06 */
func BenchmarkFolderCopy(b *testing.B) {
	fmt.Println(`========== BenchmarkFolderCopy Begin ==========`)
	src := filepath.Join(tmp, "benchSrc")
	dst := filepath.Join(tmp, "benchDst")
	_ = os.MkdirAll(filepath.Join(src, "sub"), 0o755)
	_ = os.WriteFile(filepath.Join(src, "f.txt"), []byte(fileBenchDir), 0o644)

	for i := 0; b.Loop(); i++ {
		_ = morekit.FolderCopy(src, fmt.Sprintf("%s%d", dst, i))
	}
	fmt.Println(`========== BenchmarkFolderCopy End ==========`)
}

/* TestUnit-FolderClear by:Leftyer dt:2024-08-06 */
func TestFolderClear(t *testing.T) {
	fmt.Println(`========== TestFolderClear Begin ==========`)
	target := filepath.Join(tmp, "output")
	_ = os.MkdirAll(filepath.Join(target, "sub"), 0o755)
	_ = os.WriteFile(filepath.Join(target, "f.txt"), []byte("clear"), 0o644)

	fmt.Printf(`TargetPath:=>%s`+"\n", target)
	if err := morekit.FolderClear(target); err != nil {
		t.Fatal(err)
	}
	fmt.Println(`Cleared:=>Success`)
	fmt.Println(`========== TestFolderClear End ==========`)
}

/* TestBenchmark-FolderClear by:Leftyer dt:2024-08-06 */
func BenchmarkFolderClear(b *testing.B) {
	fmt.Println(`========== BenchmarkFolderClear Begin ==========`)
	src := filepath.Join(tmp, "benchClear")
	dst := filepath.Join(tmp, "benchClearOut")
	_ = os.MkdirAll(filepath.Join(src, "sub"), 0o755)
	_ = os.WriteFile(filepath.Join(src, "f.txt"), []byte(fileBenchDir), 0o644)

	for b.Loop() {
		_ = morekit.FolderCopy(src, dst)
		_ = morekit.FolderClear(dst)
	}
	fmt.Println(`========== BenchmarkFolderClear End ==========`)
}

/* TestUnit-FileIsExist by:Leftyer dt:2024-08-06 */
func TestFileIsExist(t *testing.T) {
	fmt.Println(`========== TestFileIsExist Begin ==========`)
	f := filepath.Join(tmp, "test.txt")
	_ = os.WriteFile(f, []byte("x"), 0o644)

	fmt.Printf(`FilePath:=>%s`+"\n", f)
	fmt.Printf(`IsExist:=>%t`+"\n", morekit.FileIsExist(f))
	fmt.Println(`========== TestFileIsExist End ==========`)
}

/* TestBenchmark-FileIsExist by:Leftyer dt:2024-08-06 */
func BenchmarkFileIsExist(b *testing.B) {
	fmt.Println(`========== BenchmarkFileIsExist Begin ==========`)
	f := filepath.Join(tmp, "benchExist.txt")
	_ = os.WriteFile(f, []byte("x"), 0o644)
	defer func() { _ = os.Remove(f) }()

	for b.Loop() {
		_ = morekit.FileIsExist(f)
	}
	fmt.Println(`========== BenchmarkFileIsExist End ==========`)
}

/* TestUnit-FileCopy by:Leftyer dt:2024-08-06 */
func TestFileCopy(t *testing.T) {
	fmt.Println(`========== TestFileCopy Begin ==========`)
	src := filepath.Join(tmp, "test.txt")
	dst := filepath.Join(tmp, "test-copy.txt")
	_ = os.WriteFile(src, []byte("copy"), 0o644)

	fmt.Printf(`SourcePath:=>%s`+"\n", src)
	fmt.Printf(`TargetPath:=>%s`+"\n", dst)
	if err := morekit.FileCopy(src, dst); err != nil {
		t.Fatal(err)
	}
	fmt.Println(`Copied:=>Success`)
	fmt.Println(`========== TestFileCopy End ==========`)
}

/* TestBenchmark-FileCopy by:Leftyer dt:2024-08-06 */
func BenchmarkFileCopy(b *testing.B) {
	fmt.Println(`========== BenchmarkFileCopy Begin ==========`)
	src := filepath.Join(tmp, "benchSrc.txt")
	dst := filepath.Join(tmp, "benchDst.txt")
	_ = os.WriteFile(src, []byte(fileBenchDir), 0o644)
	defer func() { _ = os.Remove(src) }()

	for i := 0; b.Loop(); i++ {
		_ = morekit.FileCopy(src, fmt.Sprintf("%s%d", dst, i))
	}
	fmt.Println(`========== BenchmarkFileCopy End ==========`)
}

/* TestUnit-FileRead by:Leftyer dt:2024-08-06 */
func TestFileRead(t *testing.T) {
	fmt.Println(`========== TestFileRead Begin ==========`)
	f := filepath.Join(tmp, "test.txt")
	_ = os.WriteFile(f, []byte("line1\nline2"), 0o644)

	fmt.Printf(`ReadPath:=>%s`+"\n", f)
	s, err := morekit.FileRead(f)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.SplitSeq(s, "\n") {
		if line != "" {
			fmt.Printf(`=> %s`+"\n", line)
		}
	}
	fmt.Println(`========== TestFileRead End ==========`)
}

/* TestBenchmark-FileRead by:Leftyer dt:2024-08-06 */
func BenchmarkFileRead(b *testing.B) {
	fmt.Println(`========== BenchmarkFileRead Begin ==========`)
	f := filepath.Join(tmp, "benchRead.txt")
	_ = os.WriteFile(f, []byte("benchmark"), 0o644)
	defer func() { _ = os.Remove(f) }()

	for b.Loop() {
		_, _ = morekit.FileRead(f)
	}
	fmt.Println(`========== BenchmarkFileRead End ==========`)
}

/* TestUnit-FileReadLarge by:Leftyer dt:2024-08-06 */
func TestFileReadLarge(t *testing.T) {
	fmt.Println(`========== TestFileReadLarge Begin ==========`)
	f := filepath.Join(tmp, "large_test.txt")
	/* 写入测试长文本 */
	_ = os.WriteFile(f, []byte(`测试大文件分块读取内容
第一行文本内容
第二行测试数据
第三行示例文字
第四行末尾内容`), 0o644)
	fmt.Printf(`ReadLarge Path:=>%s`+"\n", f)
	s, err := morekit.FileReadLarge(f)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf(`LargeFile Content:\n%s`+"\n", s)
	fmt.Println(`========== TestFileReadLarge End ==========`)
}

/* TestBenchmark-FileReadLarge by:Leftyer dt:2024-08-06 */
func BenchmarkFileReadLarge(b *testing.B) {
	fmt.Println(`========== BenchmarkFileReadLarge Begin ==========`)
	f := filepath.Join(tmp, "bench_large.txt")
	/* 构造测试文本 */
	buf := make([]byte, 1024*1024)
	_ = os.WriteFile(f, buf, 0o644)
	defer func() { _ = os.Remove(f) }()
	for b.Loop() {
		_, _ = morekit.FileReadLarge(f)
	}
	fmt.Println(`========== BenchmarkFileReadLarge End ==========`)
}

/* TestUnit-FileWrite by:Leftyer dt:2024-08-06 */
func TestFileWrite(t *testing.T) {
	fmt.Println(`========== TestFileWrite Begin ==========`)
	f := filepath.Join(tmp, "test.txt")
	_ = os.WriteFile(f, []byte("old"), 0o644)

	fmt.Printf(`WritePath:=>%s`+"\n", f)
	if err := morekit.FileWrite(f, "Less can be more.", false); err != nil {
		t.Fatal(err)
	}
	s, _ := morekit.FileRead(f)
	fmt.Printf(`Content:=>%s`+"\n", s)
	fmt.Println(`========== TestFileWrite End ==========`)
}

/* TestBenchmark-FileWrite by:Leftyer dt:2024-08-06 */
func BenchmarkFileWrite(b *testing.B) {
	fmt.Println(`========== BenchmarkFileWrite Begin ==========`)
	f := filepath.Join(tmp, "benchWrite.txt")
	defer func() { _ = os.Remove(f) }()

	for b.Loop() {
		_ = morekit.FileWrite(f, "benchmark", false)
	}
	fmt.Println(`========== BenchmarkFileWrite End ==========`)
}

/* TestUnit-BuildFileName by:Leftyer dt:2024-08-06 */
func TestBuildFileName(t *testing.T) {
	fmt.Println(`========== TestBuildFileName Begin ==========`)

	f1 := morekit.BuildFileName(".log")
	fmt.Printf(`FileName:=>%s`+"\n", f1)

	f2 := morekit.BuildFileName(`_debug.log`)
	fmt.Printf(`FileName:=>%s`+"\n", f2)

	fmt.Println(`========== TestBuildFileName End ==========`)
}

/* TestBenchmark-BuildFileName by:Leftyer dt:2024-08-06 */
func BenchmarkBuildFileName(b *testing.B) {
	fmt.Println(`========== BenchmarkBuildFileName Begin ==========`)
	for b.Loop() {
		_ = morekit.BuildFileName(`_debug.log`)
	}
	fmt.Println(`========== BenchmarkBuildFileName End ==========`)
}

/* TestUnit-JsonRead by:Leftyer dt:2024-08-06 */
func TestJsonRead(t *testing.T) {
	fmt.Println(`========== TestJsonRead Begin ==========`)
	f := filepath.Join(tmp, "test.json")
	_ = os.WriteFile(f, []byte(`{"Name":"Leftyer","Age":18}`), 0o644)

	fmt.Printf(`JsonReadPath:=>%s`+"\n", f)
	type U struct {
		Name string
		Age  int
	}
	v, err := morekit.JsonRead[U](f)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf(`JsonContent:=>%+v`+"\n", v)
	fmt.Println(`========== TestJsonRead End ==========`)
}

/* TestBenchmark-JsonRead by:Leftyer dt:2024-08-06 */
func BenchmarkJsonRead(b *testing.B) {
	fmt.Println(`========== BenchmarkJsonRead Begin ==========`)
	f := filepath.Join(tmp, "benchRead.json")
	_ = os.WriteFile(f, []byte(`{"Name":"Leftyer","Age":99}`), 0o644)
	defer func() { _ = os.Remove(f) }()

	type U struct {
		Name string
		Age  int
	}
	for b.Loop() {
		_, _ = morekit.JsonRead[U](f)
	}
	fmt.Println(`========== BenchmarkJsonRead End ==========`)
}

/* TestUnit-JsonWrite by:Leftyer dt:2024-08-06 */
func TestJsonWrite(t *testing.T) {
	fmt.Println(`========== TestJsonWrite Begin ==========`)
	f := filepath.Join(tmp, "test.json")

	type U struct {
		Name string
		Age  int
	}
	if err := morekit.JsonWrite(f, U{Name: "Leftyer", Age: 18}); err != nil {
		t.Fatal(err)
	}
	fmt.Printf(`JsonWritePath:=>%s`+"\n", f)
	fmt.Println(`========== TestJsonWrite End ==========`)
}

/* TestBenchmark-JsonWrite by:Leftyer dt:2024-08-06 */
func BenchmarkJsonWrite(b *testing.B) {
	fmt.Println(`========== BenchmarkJsonWrite Begin ==========`)
	f := filepath.Join(tmp, "benchWrite.json")
	defer func() { _ = os.Remove(f) }()

	type U struct {
		Name string
		Age  int
	}
	v := U{Name: fileBenchDir, Age: 99}
	for b.Loop() {
		_ = morekit.JsonWrite(f, v)
	}
	fmt.Println(`========== BenchmarkJsonWrite End ==========`)
}

/* TestUnit-GobWrite by:Leftyer dt:2024-08-06 */
func TestGobWrite(t *testing.T) {
	fmt.Println(`========== TestGobWrite Begin ==========`)
	f := filepath.Join(tmp, "test.gob")

	if err := morekit.GobWrite(f, CfgRe{Init: 0}); err != nil {
		t.Fatal(err)
	}
	fmt.Printf(`GobWritePath:=>%s`+"\n", f)
	fmt.Println(`========== TestGobWrite End ==========`)
}

/* TestUnit-GobRead by:Leftyer dt:2024-08-06 */
func TestGobRead(t *testing.T) {
	fmt.Println(`========== TestGobRead Begin ==========`)
	f := filepath.Join(tmp, "test.gob")
	_ = morekit.GobWrite(f, CfgRe{Init: 1})

	v, err := morekit.GobRead[CfgRe](f)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf(`GobContent:=>%+v`+"\n", *v)
	fmt.Println(`========== TestGobRead End ==========`)
}

/* TestBenchmark-GobWrite by:Leftyer dt:2024-08-06 */
func BenchmarkGobWrite(b *testing.B) {
	fmt.Println(`========== BenchmarkGobWrite Begin ==========`)
	f := filepath.Join(tmp, "benchWrite.gob")
	defer func() { _ = os.Remove(f) }()

	v := CfgRe{Init: 1}
	for b.Loop() {
		_ = morekit.GobWrite(f, v)
	}
	fmt.Println(`========== BenchmarkGobWrite End ==========`)
}

/* TestBenchmark-GobRead by:Leftyer dt:2024-08-06 */
func BenchmarkGobRead(b *testing.B) {
	fmt.Println(`========== BenchmarkGobRead Begin ==========`)
	f := filepath.Join(tmp, "benchRead.gob")
	_ = morekit.GobWrite(f, CfgRe{Init: 1})
	defer func() { _ = os.Remove(f) }()

	for b.Loop() {
		_, _ = morekit.GobRead[CfgRe](f)
	}
	fmt.Println(`========== BenchmarkGobRead End ==========`)
}

/* newFormFile 构造真实 multipart 表单，返回可用的 FileHeader（手工构造的 FileHeader 没有底层数据无法 Open） by:Leftyer dt:2024-08-06 */
func newFormFile(t testing.TB, field, filename string, content []byte) *multipart.FileHeader {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile(field, filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := fw.Write(content); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	form, err := multipart.NewReader(&buf, w.Boundary()).ReadForm(10 << 20)
	if err != nil {
		t.Fatalf("read form: %v", err)
	}
	t.Cleanup(func() { _ = form.RemoveAll() })
	fhs := form.File[field]
	if len(fhs) == 0 {
		t.Fatal("form 中未找到文件字段")
	}
	return fhs[0]
}

/* TestUnit-FileUpload by:Leftyer dt:2024-08-06 */
func TestFileUpload(t *testing.T) {
	fmt.Println(`========== TestFileUpload Begin ==========`)
	uploadRoot := filepath.Join(tmp, "Uploads")
	cfg := kitfile.FileConfig{UploadRoot: uploadRoot}

	fake := newFormFile(t, "file", "upload.txt", []byte("hello-upload"))

	res, err := morekit.FileUploadWithConfig(cfg, "unit", fake)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf(`SavedAs:=>%s`+"\n", res.SavedName)
	fmt.Printf(`Size:=>%d`+"\n", res.Size)
	fmt.Println(`========== TestFileUpload End ==========`)
}

/* TestBenchmark-FileUpload by:Leftyer dt:2024-08-06 */
func BenchmarkFileUpload(b *testing.B) {
	fmt.Println(`========== BenchmarkFileUpload Begin ==========`)
	uploadRoot := filepath.Join(tmp, "Uploads")
	cfg := kitfile.FileConfig{UploadRoot: uploadRoot}

	fake := newFormFile(b, "file", "bench.txt", []byte("hello-upload"))

	for b.Loop() {
		_, _ = morekit.FileUploadWithConfig(cfg, fileBenchDir, fake)
	}
	fmt.Println(`========== BenchmarkFileUpload End ==========`)
}

/* TestUnit-SafeFileName by:Leftyer dt:2024-08-06 */
func TestSafeFileName(t *testing.T) {
	fmt.Println(`========== TestSafeFileName Begin ==========`)
	cases := map[string]string{
		`a/b:c*d?e"f<g>h|i`: `a_b_c_d_e_f_g_h_i`,
		"":                  "export",
		"正常名字.dfd":          "正常名字.dfd",
		/* 纯点与折叠后为空的名字必须回退，否则拼进路径会跑到父目录 */
		"..":     "export",
		"...":    "export",
		" .. ":   "export",
		"a.":     "a",
		"report": "report",
	}
	for in, want := range cases {
		if got := morekit.FileSafeName(in); got != want {
			t.Fatalf("FileSafeName(%q)=%q want %q", in, got, want)
		}
	}
	fmt.Println(`========== TestSafeFileName End ==========`)
}

/* TestFileAtomicAndProbe 验证原子写入、普通文件存在性和文本类型特判 by:Leftyer dt:2024-08-06 */
func TestFileAtomicAndProbe(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "main.go")
	if err := os.WriteFile(path, []byte("old"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := morekit.FileWriteAtomic(path, []byte(fileNewDir), 0o640); err != nil {
		t.Fatalf("原子写入失败：%v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != fileNewDir || !morekit.FileExists(path) || morekit.FileExists(root) {
		t.Fatalf("原子写入或存在性校验错误：data=%q err=%v", data, err)
	}
	for _, name := range []string{"Dockerfile", "Makefile", ".env.local", "main.GO"} {
		if !morekit.FileIsTextFile(name) {
			t.Fatalf("应识别为项目文本文件：%s", name)
		}
	}
	if morekit.FileIsTextFile("image.png") {
		t.Fatal("二进制扩展名不应识别为项目文本文件")
	}
}

/* TestFileReadProjectTextFile 验证正常读取、路径越界、类型、大小与二进制限制 by:Leftyer dt:2024-08-06 */
func TestFileReadProjectTextFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "main.go")
	if err := os.WriteFile(path, []byte("package sample\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	info, statErr := os.Stat(path)
	if statErr != nil {
		t.Fatal(statErr)
	}
	data, mode, realPath, err := morekit.FileReadProjectTextFile(root, "main.go", 1024)
	if err != nil || string(data) != "package sample\n" || mode != info.Mode().Perm() || realPath == "" {
		t.Fatalf("项目文本读取错误：data=%q mode=%v path=%q err=%v", data, mode, realPath, err)
	}
	if _, _, _, err := morekit.FileReadProjectTextFile(root, "../outside.go", 1024); err == nil {
		t.Fatal("项目越界路径应被拒绝")
	}
	if _, _, _, err := morekit.FileReadProjectTextFile(root, "main.go", 2); err == nil {
		t.Fatal("超过 maxBytes 的文件应被拒绝")
	}
	binaryPath := filepath.Join(root, "binary.go")
	if err := os.WriteFile(binaryPath, []byte{'a', 0, 'b'}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := morekit.FileReadProjectTextFile(root, "binary.go", 1024); err == nil {
		t.Fatal("包含 NUL 的二进制内容应被拒绝")
	}
}

/*
 * morekit_File_test.go Test-define
 * by:Leftyer
 * dt:2025-11-01
 */
package morekit

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/* TestUnit-FolderIsExist by:Leftyer dt:2025-11-01 */
func TestFolderIsExist(t *testing.T) {
	fmt.Println(`========== TestFolderIsExist Begin ==========`)
	fmt.Printf(`FolderPath:=>%s`+"\n", tmp)
	fmt.Printf(`IsExist:=>%t`+"\n", FolderIsExist(tmp, 0))
	fmt.Println(`========== TestFolderIsExist End ==========`)
}

/* TestBenchmark-FolderIsExist by:Leftyer dt:2025-11-01 */
func BenchmarkFolderIsExist(b *testing.B) {
	fmt.Println(`========== BenchmarkFolderIsExist Begin ==========`)
	_ = os.MkdirAll(tmp, 0755)
	defer os.RemoveAll(tmp)
	for b.Loop() {
		_ = FolderIsExist(tmp, 0)
	}
	fmt.Println(`========== BenchmarkFolderIsExist End ==========`)
}

/* TestUnit-FolderCopy by:Leftyer dt:2025-11-01 */
func TestFolderCopy(t *testing.T) {
	fmt.Println(`========== TestFolderCopy Begin ==========`)
	src := filepath.Join(tmp, "input")
	dst := filepath.Join(tmp, "output")
	fmt.Printf(`SourcePath:=>%s`+"\n", src)
	fmt.Printf(`TargetPath:=>%s`+"\n", dst)
	if err := FolderCopy(src, dst); err != nil {
		t.Fatal(err)
	}
	fmt.Println(`Copied:=>Success`)
	fmt.Println(`========== TestFolderCopy End ==========`)
}

/* TestBenchmark-FolderCopy by:Leftyer dt:2025-11-01 */
func BenchmarkFolderCopy(b *testing.B) {
	fmt.Println(`========== BenchmarkFolderCopy Begin ==========`)
	src := filepath.Join(tmp, "benchSrc")
	dst := filepath.Join(tmp, "benchDst")
	_ = os.RemoveAll(src)
	_ = os.MkdirAll(filepath.Join(src, "sub"), 0755)
	_ = os.WriteFile(filepath.Join(src, "f.txt"), []byte("bench"), 0644)
	for i := 0; b.Loop(); i++ {
		_ = FolderCopy(src, dst+string(rune(i)))
	}
	fmt.Println(`========== BenchmarkFolderCopy End ==========`)
}

/* TestUnit-FolderClear by:Leftyer dt:2025-11-01 */
func TestFolderClear(t *testing.T) {
	fmt.Println(`========== TestFolderClear Begin ==========`)
	target := filepath.Join(tmp, "output")
	fmt.Printf(`TargetPath:=>%s`+"\n", target)
	if err := FolderClear(target); err != nil {
		t.Fatal(err)
	}
	fmt.Println(`Cleared:=>Success`)
	fmt.Println(`========== TestFolderClear End ==========`)
}

/* TestBenchmark-FolderClear by:Leftyer dt:2025-11-01 */
func BenchmarkFolderClear(b *testing.B) {
	fmt.Println(`========== BenchmarkFolderClear Begin ==========`)
	target := filepath.Join(tmp, "benchClear")
	_ = os.RemoveAll(target)
	_ = os.MkdirAll(filepath.Join(target, "sub"), 0755)
	_ = os.WriteFile(filepath.Join(target, "f.txt"), []byte("bench"), 0644)

	for i := 0; b.Loop(); i++ {
		src := filepath.Join(tmp, "benchClear")
		dst := filepath.Join(tmp, "benchClear"+string(rune(i)))
		_ = FolderCopy(src, dst)
		_ = FolderClear(dst)
	}
	fmt.Println(`========== BenchmarkFolderClear End ==========`)
}

/* TestUnit-FileIsExist by:Leftyer dt:2025-11-01 */
func TestFileIsExist(t *testing.T) {
	fmt.Println(`========== TestFileIsExist Begin ==========`)
	f := filepath.Join(tmp, "test.txt")
	fmt.Printf(`FilePath:=>%s`+"\n", f)
	fmt.Printf(`IsExist:=>%t`+"\n", FileIsExist(f))
	fmt.Println(`========== TestFileIsExist End ==========`)
}

/* TestBenchmark-FileIsExist by:Leftyer dt:2025-11-01 */
func BenchmarkFileIsExist(b *testing.B) {
	fmt.Println(`========== BenchmarkFileIsExist Begin ==========`)
	f := filepath.Join(tmp, "benchExist.txt")
	_ = os.WriteFile(f, []byte("x"), 0644)
	defer os.Remove(f)
	for b.Loop() {
		_ = FileIsExist(f)
	}
	fmt.Println(`========== BenchmarkFileIsExist End ==========`)
}

/* TestUnit-FileCopy by:Leftyer dt:2025-11-01 */
func TestFileCopy(t *testing.T) {
	fmt.Println(`========== TestFileCopy Begin ==========`)
	src := filepath.Join(tmp, "test.txt")
	dst := filepath.Join(tmp, "test-copy.txt")
	fmt.Printf(`SourcePath:=>%s`+"\n", src)
	fmt.Printf(`TargetPath:=>%s`+"\n", dst)
	if err := FileCopy(src, dst); err != nil {
		t.Fatal(err)
	}
	if !FileIsExist(dst) {
		t.Fatal("dst file not copied")
	}
	fmt.Println(`Copied:=>Success`)
	fmt.Println(`========== TestFileCopy End ==========`)
}

/* TestBenchmark-FileCopy by:Leftyer dt:2025-11-01 */
func BenchmarkFileCopy(b *testing.B) {
	fmt.Println(`========== BenchmarkFileCopy Begin ==========`)
	src := filepath.Join(tmp, "benchSrc.txt")
	dst := filepath.Join(tmp, "benchDst.txt")
	_ = os.WriteFile(src, []byte("bench"), 0644)
	defer os.Remove(src)
	for i := 0; b.Loop(); i++ {
		_ = FileCopy(src, dst+string(rune(i)))
	}
	fmt.Println(`========== BenchmarkFileCopy End ==========`)
}

/* TestUnit-FileRead by:Leftyer dt:2025-11-01 */
func TestFileRead(t *testing.T) {
	fmt.Println(`========== TestFileRead Begin ==========`)
	f := filepath.Join(tmp, "test.txt")
	fmt.Printf(`ReadPath:=>%s`+"\n", f)
	s, err := FileRead(f)
	if err != nil {
		fmt.Printf("FileRead fail: %v\n", err)
	}
	for line := range strings.SplitSeq(s, "\n") {
		if line != "" {
			fmt.Printf(`=> %s`+"\n", line)
		}
	}
	fmt.Println(`========== TestFileRead End ==========`)
}

/* TestBenchmark-FileRead by:Leftyer dt:2025-11-01 */
func BenchmarkFileRead(b *testing.B) {
	fmt.Println(`========== BenchmarkFileRead Begin ==========`)
	f := filepath.Join(tmp, "benchRead.txt")
	_ = os.WriteFile(f, []byte("benchmark"), 0644)
	defer os.Remove(f)
	for b.Loop() {
		_, _ = FileRead(f)
	}
	fmt.Println(`========== BenchmarkFileRead End ==========`)
}

/* TestUnit-FileWrite by:Leftyer dt:2025-11-01 */
func TestFileWrite(t *testing.T) {
	fmt.Println(`========== TestFileWrite Begin ==========`)
	f := filepath.Join(tmp, "test.txt")
	fmt.Printf(`WritePath:=>%s`+"\n", f)
	old, _ := FileRead(f)
	content := strings.TrimRight(old, "\n") + "\n" + "Less can be more." + "\n"
	if err := FileWrite(f, content); err != nil {
		t.Fatalf("FileWrite fail: %v", err)
	}
	s, _ := FileRead(f)
	for line := range strings.SplitSeq(s, "\n") {
		if line != "" {
			fmt.Printf(`=> %s`+"\n", line)
		}
	}
	fmt.Println(`========== TestFileWrite End ==========`)
}

/* TestBenchmark-FileWrite by:Leftyer dt:2025-11-01 */
func BenchmarkFileWrite(b *testing.B) {
	fmt.Println(`========== BenchmarkFileWrite Begin ==========`)
	f := filepath.Join(tmp, "benchWrite.txt")
	defer os.Remove(f)
	for b.Loop() {
		_ = FileWrite(f, "benchmark")
	}
	fmt.Println(`========== BenchmarkFileWrite End ==========`)
}

/* TestUnit-JsonRead by:Leftyer dt:2025-11-01 */
func TestJsonRead(t *testing.T) {
	fmt.Println(`========== TestJsonRead Begin ==========`)
	f := filepath.Join(tmp, "test.json")
	fmt.Printf(`JsonReadPath:=>%s`+"\n", f)
	type U struct {
		Name string
		Age  int
	}
	v, err := JsonRead[U](f)
	if err != nil {
		t.Fatalf("JsonRead fail: %v", err)
	}
	fmt.Printf(`JsonContent:=>%+v`+"\n", v)
	fmt.Println(`========== TestJsonRead End ==========`)
}

/* TestBenchmark-JsonRead by:Leftyer dt:2025-11-01 */
func BenchmarkJsonRead(b *testing.B) {
	fmt.Println(`========== BenchmarkJsonRead Begin ==========`)
	f := filepath.Join(tmp, "benchRead.json")
	_ = os.WriteFile(f, []byte(`{"Name":"bench","Age":99}`), 0644)
	defer os.Remove(f)
	type U struct {
		Name string
		Age  int
	}
	for b.Loop() {
		_, _ = JsonRead[U](f)
	}
	fmt.Println(`========== BenchmarkJsonRead End ==========`)
}

/* TestUnit-JsonWrite by:Leftyer dt:2025-11-01 */
func TestJsonWrite(t *testing.T) {
	fmt.Println(`========== TestJsonWrite Begin ==========`)
	f := filepath.Join(tmp, "test.json")
	fmt.Printf(`JsonWritePath:=>%s`+"\n", f)
	type U struct {
		Name string
		Age  int
	}
	if err := JsonWrite(f, U{Name: "Leftyer", Age: 18}); err != nil {
		t.Fatalf("JsonWrite fail: %v", err)
	}
	v, err := JsonRead[U](f)
	if err != nil {
		t.Fatalf("JsonRead fail: %v", err)
	}
	fmt.Printf(`JsonContent:=>%+v`+"\n", v)
	fmt.Println(`========== TestJsonWrite End ==========`)
}

/* TestBenchmark-JsonWrite by:Leftyer dt:2025-11-01 */
func BenchmarkJsonWrite(b *testing.B) {
	fmt.Println(`========== BenchmarkJsonWrite Begin ==========`)
	f := filepath.Join(tmp, "benchWrite.json")
	defer os.Remove(f)
	type U struct {
		Name string
		Age  int
	}
	v := U{Name: "bench", Age: 99}
	for b.Loop() {
		_ = JsonWrite(f, v)
	}
	fmt.Println(`========== BenchmarkJsonWrite End ==========`)
}

/* TestUnit-GobWrite by:Leftyer dt:2025-11-01 */
func TestGobWrite(t *testing.T) {
	fmt.Println(`========== TestGobWrite Begin ==========`)
	f := `C:\Users\35863\Downloads\moreConfig.more`
	fmt.Printf(`GobWritePath:=>%s`+"\n", f)

	if err := GobWrite(f, CfgRe{Init: 0}); err != nil {
		t.Fatalf("GobWrite fail: %v", err)
	}
	v, err := GobRead[CfgRe](f)
	if err != nil {
		t.Fatalf("GobRead fail: %v", err)
	}
	fmt.Printf(`GobContent:=>%+v`+"\n", *v)
	fmt.Println(`========== TestGobWrite End ==========`)
}

/* TestBenchmark-GobWrite by:Leftyer dt:2025-11-01 */
func BenchmarkGobWrite(b *testing.B) {
	fmt.Println(`========== BenchmarkGobWrite Begin ==========`)
	f := `C:\Users\35863\Downloads\benchWrite.gob`
	defer os.Remove(f)

	v := CfgRe{Init: 1}
	for b.Loop() {
		_ = GobWrite(f, v)
	}
	fmt.Println(`========== BenchmarkGobWrite End ==========`)
}

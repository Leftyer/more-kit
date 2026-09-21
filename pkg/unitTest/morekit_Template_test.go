/*
 * morekit_Template_test.go Test-define
 * by:Leftyer
 * dt:2025-11-01
 */
package unitTest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* TestUnit-TplLoad by:Leftyer dt:2025-11-19 */
func TestTplLoad(t *testing.T) {
	fmt.Println(`========== TestTplLoad Begin ==========`)
	tplFile := filepath.Join(tmp, "test.tpl")
	outFile := filepath.Join(tmp, "out.txt")

	tplContent := `Hello {{.Name}}!`
	if err := os.WriteFile(tplFile, []byte(tplContent), 0644); err != nil {
		t.Fatalf("write tpl: %v", err)
	}

	cfg := morekit.TmplConfig{
		TplPath: tplFile,
		GenPath: outFile,
		Meta:    map[string]any{"Name": "World"},
	}

	if err := morekit.TplLoad(cfg); err != nil {
		t.Fatalf("TplLoad: %v", err)
	}

	got, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read out: %v", err)
	}
	want := "Hello World!"
	if string(got) != want {
		t.Fatalf("want %q, got %q", want, string(got))
	}

	fmt.Println(`========== TestTplLoad End ==========`)
}

/* TestBenchmark-TplLoad by:Leftyer dt:2025-11-19 */
func BenchmarkTplLoad(b *testing.B) {
	fmt.Println(`========== BenchmarkTplLoad Begin ==========`)

	tmpDir := b.TempDir()
	tplFile := filepath.Join(tmpDir, "bench.tpl")
	outFile := filepath.Join(tmpDir, "bench.out")

	tplContent := `Benchmark {{.ID}}`
	if err := os.WriteFile(tplFile, []byte(tplContent), 0644); err != nil {
		b.Fatalf("write tpl: %v", err)
	}

	cfg := morekit.TmplConfig{
		TplPath: tplFile,
		GenPath: outFile,
		Meta:    map[string]any{"ID": 1},
	}

	b.ResetTimer()
	for b.Loop() {
		_ = morekit.TplLoad(cfg)
	}
	fmt.Println(`========== BenchmarkTplLoad End ==========`)
}

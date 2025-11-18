/*
 * morekit_Utility_test.go Test-define
 * by:Leftyer
 * dt:2025-11-01
 */
package morekit

import (
	"fmt"
	"testing"
)

/* TestUnit-EncMd5 by:Leftyer dt:2025-11-01 */
func TestEncMd5(t *testing.T) {
	fmt.Println(`========== TestEncMd5 Begin ==========`)
	in := "hello,kit"
	out := EncMd5(in)
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`Output:=>%s`+"\n", out)
	if out == "" {
		t.Fatal("md5 empty")
	}
	if len(out) != 32 {
		t.Fatal("md5 length err")
	}
	fmt.Println(`========== TestEncMd5 End ==========`)
}

/* TestBenchmark-EncMd5 by:Leftyer dt:2025-11-01 */
func BenchmarkEncMd5(b *testing.B) {
	fmt.Println(`========== BenchmarkEncMd5 Begin ==========`)
	in := "bench-kit"
	for b.Loop() {
		_ = EncMd5(in)
	}
	fmt.Println(`========== BenchmarkEncMd5 End ==========`)
}

/* TestUnit-AppDataPath by:Leftyer dt:2025-11-01 */
func TestAppDataPath(t *testing.T) {
	fmt.Println(`========== TestAppDataPath Begin ==========`)
	app := "Test"
	path, err := AppDataPath(app)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf(`AppName:=>%s`+"\n", app)
	fmt.Printf(`AppDataPath:=>%s`+"\n", path)
	fmt.Println(`========== TestAppDataPath End ==========`)
}

/* TestBenchmark-AppDataPath by:Leftyer dt:2025-11-01 */
func BenchmarkAppDataPath(b *testing.B) {
	fmt.Println(`========== BenchmarkAppDataPath Begin ==========`)
	app := "benchApp"
	for b.Loop() {
		_, _ = AppDataPath(app)
	}
	fmt.Println(`========== BenchmarkAppDataPath End ==========`)
}

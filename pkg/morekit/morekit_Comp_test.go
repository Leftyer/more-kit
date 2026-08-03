/*
 * morekit_Comp_test.go Test-define
 * by:Leftyer
 * dt:2025-11-01
 */
package morekit

import (
	"fmt"
	"os"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitComp"
)

/* TestUnit-CompImg by:Leftyer dt:2025-11-01 */
func TestCompImg(t *testing.T) {
	fmt.Println(`========== TestCompImg Begin ==========`)
	fmt.Printf(`InputPath:=>%s`+"\n", testPNG)
	fmt.Printf(`OutputPath:=>%s`+"\n", testOut)
	if err := kitComp.CompImg(kitComp.CompConfig{InputPath: testPNG, OutPutPath: testOut, FileType: fileType}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(testOut); os.IsNotExist(err) {
		t.Fatal("output missing")
	}
	fmt.Println(`========== TestCompImg End ==========`)
}

/* TestBenchmark-CompImg by:Leftyer dt:2025-11-01 */
func BenchmarkCompImg(b *testing.B) {
	fmt.Println(`========== BenchmarkCompImg Begin ==========`)
	for b.Loop() {
		_ = kitComp.CompImg(kitComp.CompConfig{InputPath: testPNG, OutPutPath: testOut, FileType: fileType})
		os.Remove(testOut)
	}
	fmt.Println(`========== BenchmarkCompImg End ==========`)
}

/* TestUnit-CompWebpBr by:Leftyer dt:2025-11-01 */
func TestCompWebpBr(t *testing.T) {
	fmt.Println(`========== TestCompWebpBr Begin ==========`)
	fmt.Printf(`InputPath:=>%s`+"\n", testPDF)
	fmt.Printf(`OutputPath:=>%s`+"\n", testOut)
	if err := kitComp.CompWebpBr(kitComp.CompConfig{InputPath: testPDF, OutPutPath: testOut, DPI: 144, Lossless: true, Quality: 95}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(testOut); os.IsNotExist(err) {
		t.Fatal("output missing")
	}
	fmt.Println(`========== TestCompWebpBr End ==========`)
}

/* TestBenchmark-CompWebpBr by:Leftyer dt:2025-11-01 */
func BenchmarkCompWebpBr(b *testing.B) {
	fmt.Println(`========== BenchmarkCompWebpBr Begin ==========`)
	for b.Loop() {
		_ = kitComp.CompWebpBr(kitComp.CompConfig{InputPath: testPDF, OutPutPath: testOut, DPI: 144, Lossless: true, Quality: 95})
		os.Remove(testOut)
	}
	fmt.Println(`========== BenchmarkCompWebpBr End ==========`)
}

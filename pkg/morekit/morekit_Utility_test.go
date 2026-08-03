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

/*
 * morekit_Date_test.go Test-define
 * by:Leftyer
 * dt:2025-11-01
 */
package morekit

import (
	"encoding/gob"
	"path/filepath"
)

var (
	tmp     = filepath.Join(`F:\`, `Test`)
	testPNG = filepath.Join(`F:\`, `Test`, `input`, `1.png`)
	testOut = filepath.Join(`F:\`, `Test`, `output`, `1.png`)

	testPDF  = filepath.Join(`F:\`, `Test`, `input`, `1.pdf`)
	fileType = 1
)

/* 初始化配置 by:Leftyer dt:2025-03-10 */
type CfgRe struct {
	Init float64 `json:"init"`
}

func init() {
	gob.Register(CfgRe{})
}

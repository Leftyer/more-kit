/*
 * kitUtility.go Utility-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package kitUtility

import (
	"crypto/md5"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
)

/* ENC-MD5 by:Leftyer dt:2025-11-01 */
func Md5Str(str string) string {
	if str == "" {
		return ""
	}
	hasher := md5.New()
	if _, err := hasher.Write([]byte(str)); err != nil {
		panic(err)
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

/* AppData-Path by:Leftyer dt:2025-03-10 */
func AppDataPath(appName string) (string, error) {
	var base string
	switch runtime.GOOS {
	case "windows":
		base = os.Getenv("AppData")
	case "darwin":
		base = filepath.Join(os.Getenv("HOME"), "Library", "Application Support")
	default:
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			base = xdg
		} else {
			base = filepath.Join(os.Getenv("HOME"), ".config")
		}
	}
	full := filepath.Join(base, appName)
	return full, os.MkdirAll(full, 0755)
}

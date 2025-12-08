/*
 * morekit.go Kit-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitComp"
	"gitee.com/Leftyer/more-kit/internal/kitDB"
	"gitee.com/Leftyer/more-kit/internal/kitDate"
	"gitee.com/Leftyer/more-kit/internal/kitDevice"
	"gitee.com/Leftyer/more-kit/internal/kitFile"
	"gitee.com/Leftyer/more-kit/internal/kitNetwork"
	"gitee.com/Leftyer/more-kit/internal/kitTemplate"
	"gitee.com/Leftyer/more-kit/internal/kitUtility"
	"github.com/shirou/gopsutil/host"
)

/*---------------  Comp Area ---------------*/

/* Comp-Image by:Leftyer dt:2025-11-01 */
func CompImage(input, output string, fileType int) error {
	return kitComp.CompImg(kitComp.CompConfig{InputPath: input, OutPutPath: output, FileType: fileType})
}

/*---------------  Device Area ---------------*/

/* Device-GetInfo by:Leftyer dt:2025-11-01 */
func DeviceGetInfo() *host.InfoStat {
	return kitDevice.GetDeviceInfo()
}

/* Device-GetId by:Leftyer dt:2025-11-01 */
func DeviceGetId() string {
	return kitDevice.GetDeviceId()
}

/* Device-GetName by:Leftyer dt:2025-11-01 */
func DeviceGetName() string {
	return kitDevice.GetDeviceName()
}

/* Device-GetBootTime by:Leftyer dt:2025-11-01 */
func DeviceGetBootTime() string {
	return kitDevice.GetBootTime().Format("2006-01-02 15:04:05")
}

/* Device-GetBIOSUUID by:Leftyer dt:2025-11-01 */
func DeviceGetBIOSUUID() string {
	return kitDevice.GetBIOSUUID()
}

/* Device-GetCPUName by:Leftyer dt:2025-11-01 */
func DeviceGetCPUName() string {
	return kitDevice.GetCPUName()
}

/* Device-GetCPUCores by:Leftyer dt:2025-11-01 */
func DeviceGetCPUCores() int {
	return kitDevice.GetCPUCores()
}

/* Device-GetMemoryGB by:Leftyer dt:2025-11-01 */
func DeviceGetMemoryGB() float64 {
	return kitDevice.GetMemoryGB()
}

/* Device-GetDiskTotalGB by:Leftyer dt:2025-11-01 */
func DeviceGetDiskTotalGB() float64 {
	return kitDevice.GetDiskTotalGB()
}

/* Device-GetIPList by:Leftyer dt:2025-11-01 */
func DeviceGetIPList() []string {
	return kitDevice.GetIPList()
}

/* Device-GetMACList by:Leftyer dt:2025-11-01 */
func DeviceGetMACList() []string {
	return kitDevice.GetMACList()
}

/* Device-GetDefaultIP by:Leftyer dt:2025-11-01 */
func DeviceGetDefaultIP() string {
	return kitDevice.GetDefaultIP()
}

/*---------------  Folder Area ---------------*/

/* Folder-IsExist by:Leftyer dt:2025-11-01 */
func FolderIsExist(path string, isClear int) bool {
	return kitFile.IsFolderExist(path, isClear)
}

/* Folder-Copy by:Leftyer dt:2025-11-01 */
func FolderCopy(src, dst string) error {
	return kitFile.CopyFolder(src, dst)
}

/* Folder-Clear by:Leftyer dt:2025-11-01 */
func FolderClear(path string) error {
	return kitFile.ClearFolder(path)
}

/*---------------  File Area ---------------*/

/* File-IsExist by:Leftyer dt:2025-11-01 */
func FileIsExist(path string) bool {
	return kitFile.IsFileExist(path)
}

/* File-Copy by:Leftyer dt:2025-11-01 */
func FileCopy(src, dst string) error {
	return kitFile.CopyFile(src, dst)
}

/* File-Read by:Leftyer dt:2025-11-01 */
func FileRead(filePath string) (string, error) {
	return kitFile.ReadFile(filePath)
}

/* File-Write by:Leftyer dt:2025-11-01 */
func FileWrite(filePath string, content string) error {
	return kitFile.WriteFile(filePath, content)
}

/*---------------  Json Area ---------------*/

/* Json-Read by:Leftyer dt:2025-11-01 */
func JsonRead[T any](path string) (*T, error) {
	return kitFile.ReadJSON[T](path)
}

/* Json-Write by:Leftyer dt:2025-11-01 */
func JsonWrite[T any](path string, obj T) error {
	return kitFile.WriteJSON(path, obj)
}

/*---------------  Gob Area ---------------*/

/* Gob-Read by:Leftyer dt:2025-11-01 */
func GobRead[T any](path string) (*T, error) {
	return kitFile.ReadGob[T](path)
}

/* Gob-Write by:Leftyer dt:2025-11-01 */
func GobWrite[T any](path string, obj T) error {
	return kitFile.WriteGob(path, obj)
}

/*---------------  Date Area ---------------*/

/* Date-FormatDay by:Leftyer dt:2025-11-01 */
func DateFormatDay(d string) string {
	return kitDate.DateFormatDay(d)
}

/*---------------  Utility Area ---------------*/

/* Enc-Md5 by:Leftyer dt:2025-11-01 */
func EncMd5(str string) string {
	return kitUtility.Md5Str(str)
}

/* AppData-Path by:Leftyer dt:2025-11-01 */
func AppDataPath(appName string) (string, error) {
	return kitUtility.AppDataPath(appName)
}

/*---------------  Database Area ---------------*/

/* DataBase-type-difine by:Leftyer dt:2025-11-01 */
const (
	DBTypePostgreSQL = kitDB.DBTypePostgreSQL
	DBTypeSQLite     = kitDB.DBTypeSQLite
)

type (
	/* Database-DBConfig by:Leftyer dt:2025-11-19 */
	DBConfig = kitDB.DBConfig
	/* Database-DBer by:Leftyer dt:2025-11-19 */
	DBer = kitDB.DBer
)

/* Database-Core by:Leftyer dt:2025-11-01 */
func DBCore(acfg DBConfig) (DBer, error) {
	return kitDB.DBCore(acfg)
}

/*---------------  Template Area ---------------*/

/* Template-TmplConfig by:Leftyer dt:2025-11-19 */
type TmplConfig = kitTemplate.TmplConfig

/* Template-TplLoad by:Leftyer dt:2025-11-01 */
func TplLoad(cfg TmplConfig) error {
	return kitTemplate.LoadTpl(cfg)
}

/*---------------  Network Area ---------------*/

/* Network-IsPortActivate by:Leftyer dt:2025-11-21 */
func NetworkIsPortActivate(port int) bool {
	return kitNetwork.IsPortActivate(port)
}

/* Network-GetFreePort by:Leftyer dt:2025-11-21 */
func NetworkGetFreePort() int {
	return kitNetwork.GetFreePort()
}

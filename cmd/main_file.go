/** main_file.go 文件子命令 by:Leftyer dt:2024-08-06 */

package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** fileUploadUsage 文件上传的调用示例文案 by:Leftyer dt:2024-08-06 */
var fileUploadUsage = `Example usage in code:
result, err := morekit.FileUploadWithConfig(cfg, subDir, fileHeader)
if err != nil { log.Fatal(err) }
fmt.Printf("Saved: %s\n", result.SavedName)`

/** 文件夹 by:Leftyer dt:2024-08-06 */
func runFolder(fs *flag.FlagSet) {
	var (
		cmd = fs.String(`c`, ``, `sub-command: copy|exist|clear`)
		src = fs.String(`s`, ``, `source folder path`)
		dst = fs.String(`d`, ``, `destination folder path (copy only)`)
		clr = fs.Int(`clear`, 0, `auto clear if exist (exist only, 0/1)`)
	)
	_ = fs.Parse(os.Args[2:])

	switch *cmd {
	case `copy`:
		if *src == `` || *dst == `` {
			fmt.Println(`folder copy: need -s src -d dst`)
			os.Exit(1)
		}
		if err := morekit.FolderCopy(*src, *dst); err != nil {
			fmt.Println(`folder copy err:`, err)
			os.Exit(1)
		}
		fmt.Println(`folder copied →`, *dst)

	case `exist`:
		if *src == `` {
			fmt.Println(`folder exist: need -s path`)
			os.Exit(1)
		}
		if *clr == 1 {
			if err := morekit.FolderClear(*src); err != nil {
				fmt.Println(`folder exist -clr err:`, err)
				os.Exit(1)
			}
		}
		fmt.Println(`folder exist:`, morekit.DirExists(*src))

	case `clear`:
		if *src == `` {
			fmt.Println(`folder clear: need -s path`)
			os.Exit(1)
		}
		if err := morekit.FolderClear(*src); err != nil {
			fmt.Println(`folder clear err:`, err)
			os.Exit(1)
		}
		fmt.Println(`folder cleared →`, *src)

	default:
		fmt.Println(`folder: need -c copy|exist|clear`)
		os.Exit(1)
	}
}

/** 文件 by:Leftyer dt:2024-08-06 */
const (
	fileOpRead  = `read`
	fileOpWrite = `write`
)

/** runFile 分发文件与目录子命令并输出结果 by:Leftyer dt:2024-08-06 */
func runFile(fs *flag.FlagSet) {
	var (
		cmd      = fs.String(`c`, ``, `sub-command: copy|exist|read|readlarge|write|upload|buildname`)
		src      = fs.String(`s`, ``, `source file path`)
		dst      = fs.String(`d`, ``, `destination file path (copy/write only)`)
		text     = fs.String(`t`, ``, `text content (write only)`)
		sub      = fs.String(`sub`, `default`, `sub directory name (upload only)`)
		root     = fs.String(`root`, `./wwwroot/Uploads`, `upload root directory (upload only)`)
		mode     = fs.Int(`mode`, 0, `upload mode: 0=auto 1=small 2=large (upload only)`)
		max      = fs.Int64(`max`, 15<<30, `max upload size in bytes (default 15GB, upload only)`)
		thr      = fs.Int64(`thr`, 10<<20, `small file threshold in bytes (default 10MB, upload only)`)
		isAppend = fs.Bool(`a`, false, `append content if file exists (write only)`)
		ext      = fs.String(`ext`, ``, `file extension (buildname only)`)
	)
	_ = fs.Parse(os.Args[2:])
	switch *cmd {
	case `copy`:
		if *src == `` {
			fmt.Println(`file copy: need -s src -d dst`)
			os.Exit(1)
		}
		if err := morekit.FileCopy(*src, *dst); err != nil {
			fmt.Println(`file copy err:`, err)
			os.Exit(1)
		}
		fmt.Println(`file copied →`, *dst)
	case `exist`:
		if *src == `` {
			fmt.Println(`file exist: need -s path`)
			os.Exit(1)
		}
		fmt.Println(`file exist:`, morekit.PathExists(*src))
	case fileOpRead:
		if *src == `` {
			fmt.Println(`file read: need -s path`)
			os.Exit(1)
		}
		s, err := morekit.FileRead(*src)
		if err != nil {
			fmt.Println(`file read err:`, err)
			os.Exit(1)
		}
		fmt.Print(s)
	case `readlarge`:
		if *src == `` {
			fmt.Println(`file readlarge: need -s path`)
			os.Exit(1)
		}
		s, err := morekit.FileReadLarge(*src)
		if err != nil {
			fmt.Println(`file readlarge err:`, err)
			os.Exit(1)
		}
		fmt.Print(s)
	case fileOpWrite:
		if *dst == `` || *text == `` {
			fmt.Println(`file write: need -d path -t content -a isAppend`)
			os.Exit(1)
		}
		if err := morekit.FileWrite(*dst, *text, *isAppend); err != nil {
			fmt.Println(`file write err:`, err)
			os.Exit(1)
		}
		fmt.Println(`file written →`, *dst)
	case `upload`:
		cfg := morekit.FileConfig{UploadRoot: *root, MaxSize: *max, SmallFileThreshold: *thr, UploadMode: *mode}
		fmt.Println(`========== File Upload Config ==========`)
		fmt.Println(`UploadRoot:`, cfg.UploadRoot)
		fmt.Println(`SubDir:`, *sub)
		fmt.Println(`Mode:`, strconv.Itoa(int(cfg.UploadMode)), `(0=auto 1=small 2=large)`)
		fmt.Println(`MaxSize:`, strconv.Itoa(int(cfg.MaxSize)), `bytes`)
		fmt.Println(`Threshold:`, strconv.Itoa(int(cfg.SmallFileThreshold)), `bytes`)
		fmt.Println(`=======================================`)
		fmt.Println(`Note: This is a library function demo.`)
		fmt.Println(`Actual upload requires multipart.FileHeader from HTTP request.`)
		fmt.Println(fileUploadUsage)
	case `buildname`:
		if *ext == `` {
			fmt.Println(`file buildname: need -ext extension`)
			os.Exit(1)
		}
		filename := morekit.BuildFileName(*ext)
		fmt.Println(`generated filename:`, filename)
	default:
		fmt.Println(`file: need -c copy|exist|read|readlarge|write|upload|buildname`)
		os.Exit(1)
	}
}

/** Json by:Leftyer dt:2024-08-06 */
func runJson(fs *flag.FlagSet) {
	type sample struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	var (
		cmd  = fs.String(`c`, ``, `sub-command: read|write`)
		path = fs.String(`p`, ``, `json file path`)
	)
	_ = fs.Parse(os.Args[2:])

	switch *cmd {
	case fileOpRead:
		if *path == `` {
			fmt.Println(`json read: need -p path`)
			os.Exit(1)
		}
		v, err := morekit.JsonRead[sample](*path)
		if err != nil {
			fmt.Println(`json read err:`, err)
			os.Exit(1)
		}
		fmt.Println(`name=`+v.Name, `age=`+strconv.Itoa(int(v.Age)))

	case fileOpWrite:
		if *path == `` {
			fmt.Println(`json write: need -p path`)
			os.Exit(1)
		}
		if err := morekit.JsonWrite(*path, sample{Name: `Leftyer`, Age: 18}); err != nil {
			fmt.Println(`json write err:`, err)
			os.Exit(1)
		}
		fmt.Println(`json written →`, *path)

	default:
		fmt.Println(`json: need -c read|write`)
		os.Exit(1)
	}
}

/** Gob by:Leftyer dt:2024-08-06 */
func runGob(fs *flag.FlagSet) {
	type sample struct {
		Name string
		Age  int
	}
	var (
		cmd  = fs.String(`c`, ``, `sub-command: read|write`)
		path = fs.String(`p`, ``, `gob file path`)
	)
	_ = fs.Parse(os.Args[2:])

	switch *cmd {
	case fileOpRead:
		if *path == `` {
			fmt.Println(`gob read: need -p path`)
			os.Exit(1)
		}
		v, err := morekit.GobRead[sample](*path)
		if err != nil {
			fmt.Println(`gob read err:`, err)
			os.Exit(1)
		}
		fmt.Println(`name=`+v.Name, `age=`+strconv.Itoa(int(v.Age)))

	case fileOpWrite:
		if *path == `` {
			fmt.Println(`gob write: need -p path`)
			os.Exit(1)
		}
		if err := morekit.GobWrite(*path, sample{Name: `Leftyer`, Age: 18}); err != nil {
			fmt.Println(`gob write err:`, err)
			os.Exit(1)
		}
		fmt.Println(`gob written →`, *path)

	default:
		fmt.Println(`gob: need -c read|write`)
		os.Exit(1)
	}
}

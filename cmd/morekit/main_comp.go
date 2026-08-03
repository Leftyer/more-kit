/*
 * main_comp.go main-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package main

import (
	"flag"
	"fmt"
	"os"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* Comp by:Leftyer dt:2025-11-01 */
func runComp(fs *flag.FlagSet) {
	var (
		cmd   = fs.String("c", "image", "sub-command: image|webp")
		in    = fs.String("i", "", "input file path")
		out   = fs.String("o", "", "output file path")
		ft    = fs.Int("t", 3, "output file type (1:PNG 2:JPEG 3:WebP, image only)")
		lossy = fs.Bool("l", false, "disable lossless (use lossy mode)")
		qual  = fs.Int("q", 95, "quality 0-100")
		dpi   = fs.Int("d", 144, "pdf render dpi (webp only)")
		maxw  = fs.Int("w", 0, "max output width (0:unlimited)")
		maxh  = fs.Int("h", 0, "max output height (0:unlimited)")
	)
	fs.Parse(os.Args[3:])

	switch *cmd {
	case "image":
		if *in == "" || *out == "" {
			fmt.Println("comp image: need -i input -o output")
			os.Exit(1)
		}
		/* 对应 morekit.CompImageWith */
		if err := morekit.CompImageWith(*in, *out, *ft, !*lossy, float32(*qual), *dpi, *maxw, *maxh); err != nil {
			fmt.Println("comp image err:", err)
			os.Exit(1)
		}
		fmt.Println("compressed →", *out)

	case "webp":
		if *in == "" || *out == "" {
			fmt.Println("comp webp: need -i input -o output")
			os.Exit(1)
		}
		/* 对应 morekit.CompWebpBrWith */
		if err := morekit.CompWebpBrWith(*in, *out, !*lossy, float32(*qual), *dpi, *maxw, *maxh); err != nil {
			fmt.Println("comp webp err:", err)
			os.Exit(1)
		}
		fmt.Println("compressed →", *out)

	default:
		fmt.Println("comp: need -c image|webp")
		os.Exit(1)
	}
}

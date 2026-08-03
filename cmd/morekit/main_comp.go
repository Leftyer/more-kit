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
		cmd  = fs.String("c", "image", "sub-command: image")
		in   = fs.String("i", "", "input file path")
		out  = fs.String("o", "", "output file path")
		ft   = fs.Int("t", 3, "output file type (1:webp 2:jpeg 3:png)")
	)
	fs.Parse(os.Args[3:])

	switch *cmd {
	case "image":
		if *in == "" || *out == "" {
			fmt.Println("comp image: need -i input -o output")
			os.Exit(1)
		}
		if err := morekit.CompImage(*in, *out, *ft); err != nil {
			fmt.Println("comp image err:", err)
			os.Exit(1)
		}
		fmt.Println("compressed →", *out)

	default:
		fmt.Println("comp: need -c image")
		os.Exit(1)
	}
}

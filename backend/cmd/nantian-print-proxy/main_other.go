//go:build !windows

package main

import "fmt"

func main() {
	fmt.Println("南天RAW打印代理仅支持Windows系统")
}

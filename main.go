// go-bytes 是一个零依赖的字节/进制工具。
// 子命令：
//   bytes <数值>[单位]   把带单位的容量换算成各标准单位（B/KB/MB/GB/TB）
//   base  <数值> <from> <to>   进制转换，from/to 取 bin/dec/hex
// 例：
//   go run . bytes 1.5MB
//   go run . base 255 dec hex
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	switch os.Args[1] {
	case "bytes":
		if len(os.Args) < 3 {
			usage()
			os.Exit(1)
		}
		cmdBytes(os.Args[2])
	case "base":
		if len(os.Args) < 5 {
			usage()
			os.Exit(1)
		}
		cmdBase(os.Args[2], os.Args[3], os.Args[4])
	default:
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Println("用法:")
	fmt.Println("  bytes <数值>[B|KB|MB|GB|TB]   容量单位换算")
	fmt.Println("  base  <数值> <bin|dec|hex> <bin|dec|hex>   进制转换")
}

// 单位 -> 字节数（以 1024 为进制，计算机常用）。
var unitBytes = map[string]float64{
	"B":  1,
	"KB": 1024,
	"MB": 1024 * 1024,
	"GB": 1024 * 1024 * 1024,
	"TB": 1024 * 1024 * 1024 * 1024,
}

func cmdBytes(arg string) {
	// 拆出数值与单位。
	numStr := arg
	unit := "B"
	for u := range unitBytes {
		if strings.HasSuffix(strings.ToUpper(arg), u) {
			unit = u
			numStr = arg[:len(arg)-len(u)]
			break
		}
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(numStr), 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "无法解析数值: %v\n", err)
		os.Exit(1)
	}
	total := v * unitBytes[strings.ToUpper(unit)]
	units := []string{"B", "KB", "MB", "GB", "TB"}
	for _, u := range units {
		fmt.Printf("%-3s = %.4g\n", u, total/unitBytes[u])
	}
}

func cmdBase(val, from, to string) {
	from = strings.ToLower(from)
	to = strings.ToLower(to)
	baseFrom := baseOf(from)
	baseTo := baseOf(to)
	if baseFrom == 0 || baseTo == 0 {
		fmt.Fprintf(os.Stderr, "不支持的进制（仅 bin/dec/hex）\n")
		os.Exit(1)
	}
	// 统一先转成整数（用大整数会更好，这里用 uint64 足够日常）。
	n, err := strconv.ParseUint(strings.TrimSpace(val), baseFrom, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "无法解析数值: %v\n", err)
		os.Exit(1)
	}
	out := strconv.FormatUint(n, baseTo)
	if to == "hex" {
		out = strings.ToLower(out)
	}
	fmt.Printf("%s(%s) = %s(%s)\n", val, from, out, to)
}

func baseOf(name string) int {
	switch name {
	case "bin":
		return 2
	case "dec":
		return 10
	case "hex":
		return 16
	}
	return 0
}

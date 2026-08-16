// go-bytes 是字节/进制工具。
// 子命令：
//
//	bytes <数值>[单位]   把带单位的容量换算成各标准单位（B/KB/MB/GB/TB）
//	base  <数值> <from> <to>   进制转换，from/to 取 bin/dec/hex
//
// 例：
//
//	go run . bytes 1.5MB
//	go run . base 255 dec hex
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
	// 拆出数值与单位。按从长到短的固定顺序匹配末尾单位，
	// 避免 map 随机遍历导致 "1.5MB" 被误判成单位 "B"（numStr="1.5M" 解析失败）。
	numStr := arg
	unit := "B"
	upper := strings.ToUpper(arg)
	// 长单位优先，确保 "MB" 先于 "B" 被命中
	for _, u := range []string{"TB", "GB", "MB", "KB", "B"} {
		if strings.HasSuffix(upper, u) {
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
	total := v * unitBytes[unit]
	units := []string{"B", "KB", "MB", "GB", "TB"}
	for _, u := range units {
		fmt.Printf("%-3s = %.4g\n", u, total/unitBytes[u])
	}
}

func cmdBase(val, from, to string) {
	out, err := convertBase(val, from, to)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	fmt.Printf("%s(%s) = %s(%s)\n", val, strings.ToLower(from), out, strings.ToLower(to))
}

// convertBase 在 bin/dec/hex 间转换数值字符串。
// 支持 0x / 0b 前缀；返回的小写 hex 输出。错误会通过 error 返回，便于测试。
func convertBase(val, from, to string) (string, error) {
	from = strings.ToLower(from)
	to = strings.ToLower(to)
	baseFrom := baseOf(from)
	baseTo := baseOf(to)
	if baseFrom == 0 || baseTo == 0 {
		return "", fmt.Errorf("不支持的进制（仅 bin/dec/hex）")
	}
	// 支持 0x / 0b 前缀（ParseUint 本身不认前缀，这里先剥掉）。
	raw := strings.TrimSpace(val)
	upper := strings.ToUpper(raw)
	if baseFrom == 16 && strings.HasPrefix(upper, "0X") {
		raw = raw[2:]
	} else if baseFrom == 2 && strings.HasPrefix(upper, "0B") {
		raw = raw[2:]
	}
	n, err := strconv.ParseUint(raw, baseFrom, 64)
	if err != nil {
		return "", fmt.Errorf("无法解析数值: %v", err)
	}
	out := strconv.FormatUint(n, baseTo)
	if to == "hex" {
		out = strings.ToLower(out)
	}
	return out, nil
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
